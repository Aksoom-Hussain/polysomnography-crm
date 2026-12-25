package feature_test

import (
	"encoding/json"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/process"
	"go.laravel.com/processtest"
	"go.laravel.com/queuetest"

	"app/jobs"
	"app/models"
	"app/tests"
)

func ev(kind string, typ string, start float64) models.ScoringEdit {
	e := db.NewJSON(models.ScoringEvent{Type: typ, Start: start, Duration: 10})
	return models.ScoringEdit{Kind: kind, Event: &e}
}

func TestFoldEditsReplaysInOrder(t *testing.T) {
	epoch := func(i int, s string) models.ScoringEdit {
		return models.ScoringEdit{Kind: models.EditEpoch, Epoch: new(i), Stage: new(s)}
	}

	set := models.FoldEdits([]models.ScoringEdit{
		epoch(3, "N1"),
		ev(models.EditAdd, "hypopnea", 100),
		ev(models.EditAdd, "arousal", 200),
		ev(models.EditDelete, "hypopnea", 100), // removes the scorer's own addition
		ev(models.EditDelete, "obstructive_apnea", 300),
		epoch(3, "N2"), // the last stage for an epoch wins
	})
	if set.Epochs["3"] != "N2" || len(set.Epochs) != 1 {
		t.Fatalf("epochs %v", set.Epochs)
	}
	if len(set.Added) != 1 || set.Added[0].Type != "arousal" {
		t.Fatalf("added %v", set.Added)
	}
	if len(set.Deleted) != 1 || set.Deleted[0].Type != "obstructive_apnea" {
		t.Fatalf("deleted %v", set.Deleted)
	}

	set = models.FoldEdits([]models.ScoringEdit{epoch(1, "N3"), {Kind: models.EditReset}, ev(models.EditAdd, "plm", 5)})
	if len(set.Epochs) != 0 || len(set.Added) != 1 {
		t.Fatalf("reset should discard earlier edits: %+v", set)
	}
}

func TestCliniciansSaveScoringEdits(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	clinician := userWithRole(t, client, models.Clinician)
	s := study(t, client, false, false)
	if err := model.Update(client.Context(), &s, db.Values{"analysis": db.NewJSON(json.RawMessage(scored))}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&clinician).PostJSON("/studies/"+itoa(s.ID)+"/scoring-edits", map[string]any{
		"epochs": []map[string]any{{"epoch": 1, "stage": "N3"}},
		"add":    []map[string]any{{"type": "hypopnea", "start": 40, "duration": 12, "drop": 4}},
		"delete": []map[string]any{{"type": "arousal", "start": 10, "duration": 5}},
	}).AssertRedirect("/")

	client.AssertDatabaseCount("scoring_edits", 3)
	client.AssertDatabaseHas("scoring_edits", db.Values{"study_id": s.ID, "user_id": clinician.ID, "kind": "epoch", "epoch": 1, "stage": "N3"})
	client.AssertDatabaseHas("scoring_edits", db.Values{"study_id": s.ID, "kind": "add"})
	client.AssertDatabaseHas("studies", db.Values{"id": s.ID, "analysis_status": "queued"})
	client.AssertDatabaseHas("audit_logs", db.Values{"study_id": s.ID, "action": "study.scoring.edited"})
	queued.AssertPushed(func(job queuetest.Job[jobs.AnalyzeStudy]) bool { return job.Job.StudyID == s.ID && !job.Job.Restage })

	client.ActingAs(&clinician).Get("/studies/"+itoa(s.ID)).
		AssertProp("scoring.edits", 3).
		AssertProp("scoring.editors.0", clinician.Name).
		AssertProp("scoringHistory.0.user_name", clinician.Name).
		AssertProp("canEditScoring", true)
}

func TestScoringEditsAreValidatedAndRestricted(t *testing.T) {
	client := tests.New(t)
	clinician := userWithRole(t, client, models.Clinician)
	researcher := userWithRole(t, client, models.Researcher)
	s := study(t, client, true, true) // one hour: epochs 0-119
	url := "/studies/" + itoa(s.ID) + "/scoring-edits"
	edit := map[string]any{"epochs": []map[string]any{{"epoch": 0, "stage": "N2"}}}

	client.ActingAs(&clinician).PostJSON(url, edit).AssertForbidden() // nothing to edit before an analysis

	if err := model.Update(client.Context(), &s, db.Values{"analysis": db.NewJSON(json.RawMessage(scored))}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&researcher).PostJSON(url, edit).AssertForbidden()
	client.ActingAs(&clinician).PostJSON(url, map[string]any{"epochs": []map[string]any{{"epoch": 0, "stage": "S4"}}}).AssertStatus(422)
	client.ActingAs(&clinician).PostJSON(url, map[string]any{"epochs": []map[string]any{{"epoch": 120, "stage": "N2"}}}).AssertStatus(422)
	client.ActingAs(&clinician).PostJSON(url, map[string]any{"add": []map[string]any{{"type": "tachycardia", "start": 1, "duration": 40}}}).AssertStatus(422)
	client.ActingAs(&clinician).PostJSON(url, map[string]any{"add": []map[string]any{{"type": "arousal", "start": 3595, "duration": 10}}}).AssertStatus(422)
	client.ActingAs(&clinician).PostJSON(url, map[string]any{}).AssertStatus(422)
	client.AssertDatabaseCount("scoring_edits", 0)
}

func TestRescoreSendsEditsAndTheAutomaticHypnogram(t *testing.T) {
	client := tests.New(t)
	var args []string
	var input string
	processtest.New(client).Respond("*analyze.py *", processtest.AnswerFunc(func(cmd *process.Command) processtest.Answer {
		args, input = cmd.Args, cmd.Input
		return processtest.Result{Output: scored}
	}))
	clinician := userWithRole(t, client, models.Clinician)
	s := study(t, client, false, false)
	previous := `{"hypnogram":["N1","N2"],"auto_hypnogram":["WAKE","N2"],"confidence":[0.9,0.8]}`
	if err := model.Update(client.Context(), &s, db.Values{"analysis": db.NewJSON(json.RawMessage(previous))}); err != nil {
		t.Fatal(err)
	}
	e := db.NewJSON(models.ScoringEvent{Type: "arousal", Start: 12, Duration: 4})
	if err := model.Create(client.Context(), &models.ScoringEdit{StudyID: s.ID, UserID: &clinician.ID, Kind: models.EditDelete, Event: &e}); err != nil {
		t.Fatal(err)
	}

	if err := (jobs.AnalyzeStudy{StudyID: s.ID}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(strings.Join(args, " "), "--edits -") {
		t.Fatalf("args %v", args)
	}
	var sent struct {
		Auto    struct{ Hypnogram []string } `json:"auto"`
		Deleted []models.ScoringEvent        `json:"deleted"`
	}
	if err := json.Unmarshal([]byte(input), &sent); err != nil {
		t.Fatal(err, input)
	}
	if strings.Join(sent.Auto.Hypnogram, ",") != "WAKE,N2" || len(sent.Deleted) != 1 {
		t.Fatalf("stdin %s", input)
	}

	if err := (jobs.AnalyzeStudy{StudyID: s.ID, Restage: true}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(input, `"auto":{`) {
		t.Fatalf("a full re-run must re-stage, got %s", input)
	}
}
