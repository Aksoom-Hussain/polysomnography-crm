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
// subject code, so no file name or path carries the patient's identity, and
// files it under the patient its header names. name is the file's original name.
func ImportStudy(ctx context.Context, src, name string) (*models.Study, error) {
	header, err := edf.ReadFile(src)
	if err != nil {
		return nil, fmt.Errorf("import %s: %w", name, err)
	}

	code, err := randomCode("PSG-")
	if err != nil {
		return nil, err
	}

	// Stored with forward slashes, so a database from Windows also works on Linux.
	rawPath := "edf/raw/" + code + ".edf"
	if err := copyPrivate(src, StoragePath(ctx, rawPath)); err != nil {
		return nil, fmt.Errorf("import %s: %w", name, err)
	}

	id := header.Identity()
	study := models.Study{
		SubjectCode:      code,
		PatientName:      crypt.NewEncrypted(id.Name),
		PatientCode:      crypt.NewEncrypted(id.Code),
		Birthdate:        crypt.NewEncrypted(id.Birthdate),
		Sex:              crypt.NewEncrypted(id.Sex),
		RecordedOn:       crypt.NewEncrypted(header.StartDate + " " + header.StartTime),
		OriginalFilename: crypt.NewEncrypted(name),
		RawPath:          rawPath,
		DurationSeconds:  header.Duration(),
		Signals:          db.JSON[[]edf.Signal]{V: header.Signals},
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &study); err != nil {
			return err
		}
		if err := AssignPatient(ctx, &study); err != nil {
			return err
		}
		if err := rejectDuplicate(ctx, &study); err != nil {
			return err
		}
		return linkDaytimeTest(ctx, &study)
	})
	if err != nil {
		_ = os.Remove(StoragePath(ctx, rawPath))
		return nil, fmt.Errorf("import %s: %w", name, err)
	}

	return &study, nil
}

// rejectDuplicate refuses a recording the patient already has, which would otherwise count twice in comparisons.
func rejectDuplicate(ctx context.Context, study *models.Study) error {
	others, err := model.Query[models.Study]().
		WhereEq("patient_id", study.PatientID).
		WhereEq("duration_seconds", study.DurationSeconds).
		WhereNe("id", study.ID).
		Get(ctx)
	if err != nil {
		return err
	}
	for _, o := range others {
		if o.RecordedOn.Value == study.RecordedOn.Value {
			return fmt.Errorf("already imported as %s", o.SubjectCode)
		}
	}

	return nil
}

func DeidentifyStudy(ctx context.Context, study *models.Study) error {
	path := "edf/deidentified/" + study.SubjectCode + ".edf"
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

func randomCode(prefix string) (string, error) {
	b := make([]byte, 5)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return prefix + hex.EncodeToString(b), nil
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
