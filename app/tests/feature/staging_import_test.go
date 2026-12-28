package feature_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/process"
	"go.laravel.com/processtest"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/jobs"
	"app/models"
	"app/tests"
)

// The test study lasts one hour: 120 epochs.
func importStaging(client *laraveltest.Client, user *models.User, s models.Study, text string) *webtest.Response {
	return client.ActingAs(user).Upload("/studies/"+itoa(s.ID)+"/staging", nil,
		webtest.File{Field: "file", Name: "Jane_Doe.txt", Content: []byte(text)})
}

func TestCliniciansImportManualStaging(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	clinician := userWithRole(t, client, models.Clinician)
	s := study(t, client, false, false)
	if err := model.Update(client.Context(), &s, db.Values{"analysis": db.NewJSON(json.RawMessage(scored))}); err != nil {
		t.Fatal(err)
	}

	importStaging(client, &clinician, s, strings.Repeat("W\n", 20)+strings.Repeat("N2\n", 99)+"R\n").AssertValid()

	client.AssertDatabaseHas("scoring_edits", db.Values{"study_id": s.ID, "user_id": clinician.ID, "kind": "import"})
	client.AssertDatabaseHas("studies", db.Values{"id": s.ID, "analysis_status": "queued"})
	client.AssertDatabaseHas("audit_logs", db.Values{"study_id": s.ID, "action": "study.staging.imported"})
	queued.AssertPushed(func(job queuetest.Job[jobs.AnalyzeStudy]) bool { return job.Job.StudyID == s.ID && !job.Job.Restage })

	client.ActingAs(&clinician).Get("/studies/"+itoa(s.ID)).
		AssertProp("scoringHistory.0.kind", "import").
		AssertProp("scoringHistory.0.imported.epochs", 120).
		AssertPropMissing("scoringHistory.0.staging")

	var input string
	processtest.New(client).Respond("*analyze.py*", processtest.AnswerFunc(func(cmd *process.Command) processtest.Answer {
		input = cmd.Input
		return processtest.Result{Output: scored}
	}))
	if err := (jobs.AnalyzeStudy{StudyID: s.ID}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	var sent struct {
		Imported models.ImportedStaging `json:"imported"`
	}
	if err := json.Unmarshal([]byte(input), &sent); err != nil {
		t.Fatal(err, input)
	}
	if st := sent.Imported.Stages; len(st) != 120 || st[0] != "WAKE" || st[20] != "N2" || st[119] != "REM" {
		t.Fatalf("stdin %s", input)
	}
}

func TestStagingImportIsValidatedAndRestricted(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	clinician := userWithRole(t, client, models.Clinician)
	researcher := userWithRole(t, client, models.Researcher)
	s := study(t, client, true, true)
	night := strings.Repeat("N2\n", 120)

	importStaging(client, &clinician, s, night).AssertForbidden() // nothing to stage before an analysis
	if err := model.Update(client.Context(), &s, db.Values{"analysis": db.NewJSON(json.RawMessage(scored))}); err != nil {
		t.Fatal(err)
	}
	importStaging(client, &researcher, s, night).AssertForbidden()
	importStaging(client, &clinician, s, strings.Repeat("N2\n", 60)).AssertInvalid("file") // another recording's length
	importStaging(client, &clinician, s, "not a hypnogram").AssertInvalid("file")
	client.AssertDatabaseCount("scoring_edits", 0)
}

func TestImportedStagingReplacesEarlierEpochEditsOnly(t *testing.T) {
	staging := db.NewJSON(models.ImportedStaging{Format: "stage list", Stages: []string{"WAKE", "N1"}})
	epoch := func(i int, s string) models.ScoringEdit {
		return models.ScoringEdit{Kind: models.EditEpoch, Epoch: new(i), Stage: new(s)}
	}
	edits := []models.ScoringEdit{
		epoch(0, "N3"), ev(models.EditAdd, "arousal", 5), {Kind: models.EditImport, Staging: &staging}, epoch(1, "N2"),
	}

	set := models.FoldEdits(edits)
	if set.Imported == nil || !slices.Equal(set.Imported.Stages, []string{"WAKE", "N1"}) || len(set.Added) != 1 {
		t.Fatalf("%+v", set)
	}
	if len(set.Epochs) != 1 || set.Epochs["1"] != "N2" {
		t.Fatalf("only stages set after the import apply: %v", set.Epochs)
	}
	if set = models.FoldEdits(append(edits, models.ScoringEdit{Kind: models.EditReset})); set.Imported != nil {
		t.Fatal("a reset goes back to the automatic staging")
	}
}
