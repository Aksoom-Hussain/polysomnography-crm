package actions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/process"

	"app/models"
)

// AnalyzeStudy scores the source recording with analysis/analyze.py (YASA
// staging plus respiratory, oximetry and leg movement scoring), applies the
// study's manual scoring edits, and stores the result on the study. With
// restage false the stored automatic hypnogram is reused instead of re-staging.
func AnalyzeStudy(ctx context.Context, study *models.Study, restage bool) error {
	if err := setAnalysisStatus(ctx, study, "running", nil); err != nil {
		return err
	}

	edits, err := editInput(ctx, study, restage)
	if err != nil {
		return err
	}
	args := analysisArgs(study)
	if edits != "" {
		args = append(args, "--edits", "-")
	}

	result, err := runPython(ctx, time.Hour, "analyze.py", edits, append([]string{StoragePath(ctx, study.RawPath)}, args...)...)
	if err != nil {
		msg := err.Error()
		if updateErr := setAnalysisStatus(ctx, study, "failed", &msg); updateErr != nil {
			return errors.Join(err, updateErr)
		}
		return err
	}

	return model.Update(ctx, study, db.Values{
		"analysis":        db.NewJSON(result),
		"analysis_status": "done",
		"analysis_error":  nil,
		"analyzed_at":     date.Now(ctx),
	})
}

func setAnalysisStatus(ctx context.Context, study *models.Study, status string, failure *string) error {
	return model.Update(ctx, study, db.Values{"analysis_status": status, "analysis_error": failure})
}

func analysisArgs(study *models.Study) []string {
	var args []string
	num := func(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }
	if age, ok := study.AgeAtStudy(); ok {
		args = append(args, "--age", num(age))
	}
	if study.LightsOutSeconds != nil {
		args = append(args, "--lights-out", num(*study.LightsOutSeconds))
	}
	if study.LightsOnSeconds != nil {
		args = append(args, "--lights-on", num(*study.LightsOnSeconds))
	}
	if study.StudyType != "" {
		args = append(args, "--study-type", study.StudyType)
	}
	if study.SupplementalO2 {
		args = append(args, "--supplemental-o2")
	}

	return args
}

func editInput(ctx context.Context, study *models.Study, restage bool) (string, error) {
	edits, err := model.Query[models.ScoringEdit]().WhereEq("study_id", study.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return "", err
	}

	set := models.FoldEdits(edits)
	input := map[string]any{"imported": set.Imported, "lists": set.Lists, "epochs": set.Epochs, "added": set.Added, "deleted": set.Deleted}
	var auto map[string]json.RawMessage
	if !restage {
		auto = study.AutoScore()
		input["auto"] = auto
	}
	if len(edits) == 0 && auto == nil {
		return "", nil
	}

	out, err := json.Marshal(input)
	return string(out), err
}

// runPython runs a script of the analysis folder and returns the JSON it prints.
func runPython(ctx context.Context, timeout time.Duration, script, stdin string, args ...string) (json.RawMessage, error) {
	base := config.From(ctx).App.BasePath
	python := os.Getenv("ANALYSIS_PYTHON")
	if python == "" {
		python = filepath.Join(base, "analysis", ".venv", "bin", "python")
		if runtime.GOOS == "windows" {
			python = filepath.Join(base, "analysis", ".venv", "Scripts", "python.exe")
		}
	}

	// UTF-8 mode: a Windows console code page would mangle units such as µV and %·min/h.
	argv := append([]string{"-X", "utf8", filepath.Join(base, "analysis", script)}, args...)
	res, err := process.Timeout(timeout).Input(stdin).Run(ctx, python, argv...)
	if err != nil {
		return nil, fmt.Errorf("analysis: %w", err)
	}
	if res.Failed() {
		return nil, fmt.Errorf("analysis exited with code %d: %s", res.ExitCode, lastLine(res.ErrorOutput))
	}

	out := json.RawMessage(res.Output)
	if !json.Valid(out) {
		return nil, errors.New("analysis produced invalid JSON")
	}

	return out, nil
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return lines[len(lines)-1]
}
