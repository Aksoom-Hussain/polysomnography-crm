package actions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/edf"
)

// ImportStudy copies a recording into private storage under a random
// subject code, so no file name or path carries the patient's identity.
func ImportStudy(ctx context.Context, src string) (*models.Study, error) {
	header, err := edf.ReadFile(src)
	if err != nil {
		return nil, fmt.Errorf("import %s: %w", filepath.Base(src), err)
	}

	code, err := subjectCode()
	if err != nil {
		return nil, err
	}

	rawPath := filepath.Join("edf", "raw", code+".edf")
	if err := copyPrivate(src, StoragePath(ctx, rawPath)); err != nil {
		return nil, fmt.Errorf("import %s: %w", filepath.Base(src), err)
	}

	id := header.Identity()
	study := models.Study{
		SubjectCode:      code,
		PatientName:      crypt.NewEncrypted(id.Name),
		PatientCode:      crypt.NewEncrypted(id.Code),
		Birthdate:        crypt.NewEncrypted(id.Birthdate),
		Sex:              crypt.NewEncrypted(id.Sex),
		RecordedOn:       crypt.NewEncrypted(header.StartDate + " " + header.StartTime),
		OriginalFilename: crypt.NewEncrypted(filepath.Base(src)),
		RawPath:          rawPath,
		DurationSeconds:  header.Duration(),
		Signals:          db.JSON[[]edf.Signal]{V: header.Signals},
	}
	if err := model.Create(ctx, &study); err != nil {
		_ = os.Remove(StoragePath(ctx, rawPath))
		return nil, err
	}

	return &study, nil
}

func DeidentifyStudy(ctx context.Context, study *models.Study) error {
	path := filepath.Join("edf", "deidentified", study.SubjectCode+".edf")
	if err := os.MkdirAll(filepath.Dir(StoragePath(ctx, path)), 0o700); err != nil {
		return err
	}

	sum, err := edf.Deidentify(StoragePath(ctx, study.RawPath), StoragePath(ctx, path), study.SubjectCode)
	if err != nil {
		return fmt.Errorf("deidentify %s: %w", study.SubjectCode, err)
	}

	return model.Update(ctx, study, db.Values{
		"deidentified_path":   path,
		"deidentified_sha256": sum,
		"deidentified_at":     date.Now(ctx),
	})
}

func StoragePath(ctx context.Context, path string) string {
	return config.From(ctx).App.StoragePath(path)
}

func subjectCode() (string, error) {
	b := make([]byte, 5)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return "PSG-" + hex.EncodeToString(b), nil
}

func copyPrivate(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}

	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(dst)
		return err
	}

	return out.Close()
}
