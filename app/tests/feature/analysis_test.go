package feature_test

import (
	"encoding/json"
	"net/url"
	"path/filepath"
	"runtime"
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

const scored = `{"engine":"yasa 0.8.1","epoch_seconds":30,"hypnogram":["WAKE","N2"],"confidence":[0.9,0.8],` +
	`"stats":{"TST":0.5,"SE":50},"respiratory":{"ahi":12.5},"spo2":{"odi3":9.1},"events":[]}`

func TestResearchersCannotStartAnalysis(t *testing.T) {
	client := tests.New(t)
	researcher := userWithRole(t, client, models.Researcher)
	s := study(t, client, true, true)

	client.ActingAs(&researcher).Post("/studies/"+itoa(s.ID)+"/analysis", nil).AssertForbidden()
}

func TestCliniciansQueueAnalysis(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	clinician := userWithRole(t, client, models.Clinician)
	s := study(t, client, false, false)

	client.ActingAs(&clinician).Post("/studies/"+itoa(s.ID)+"/analysis", nil).AssertRedirect("/")

	queued.AssertPushed(func(job queuetest.Job[jobs.AnalyzeStudy]) bool { return job.Job.StudyID == s.ID })
	client.AssertDatabaseHas("studies", db.Values{"id": s.ID, "analysis_status": "queued"})
	client.AssertDatabaseHas("audit_logs", db.Values{"study_id": s.ID, "action": "study.analyze.requested"})
}

func TestAnalysisJobStoresResultShownOnStudyAndReport(t *testing.T) {
	client := tests.New(t)
	processtest.New(client).Respond("*analyze.py*", processtest.Result{Output: scored})
	researcher := userWithRole(t, client, models.Researcher)
	s := study(t, client, true, true)

	if err := (jobs.AnalyzeStudy{StudyID: s.ID}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("studies", db.Values{"id": s.ID, "analysis_status": "done"})
	client.ActingAs(&researcher).Get("/studies").
		AssertProp("studies.0.summary.ahi", 12.5).
		AssertProp("studies.0.summary.odi3", 9.1)
	client.ActingAs(&researcher).Get("/studies/"+itoa(s.ID)).
		AssertProp("analysis.stats.TST", 0.5).
		AssertProp("canAnalyze", false)
	client.ActingAs(&researcher).Get("/studies/"+itoa(s.ID)+"/report").
		AssertOK().
		AssertProp("analysis.respiratory.ahi", 12.5).
		AssertPropMissing("identity")
}

func TestFailedAnalysisKeepsTheError(t *testing.T) {
	client := tests.New(t)
	processtest.New(client).Respond("*analyze.py*", processtest.Result{ErrorOutput: "Traceback\nNo central EEG channel found\n", ExitCode: 1})
	s := study(t, client, false, false)

	if err := (jobs.AnalyzeStudy{StudyID: s.ID}).Handle(client.Context()); err == nil {
		t.Fatal("expected the job to fail")
	}

	found, err := model.Find[models.Study](client.Context(), s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if found.AnalysisStatus == nil || *found.AnalysisStatus != "failed" || found.AnalysisError == nil {
		t.Fatalf("status %v error %v", found.AnalysisStatus, found.AnalysisError)
	}
}

func TestSettingsPlaceLightsOnTheRecordingAndRescore(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	clinician := userWithRole(t, client, models.Clinician)
	s := study(t, client, false, false) // recorded 02.03.02 22.15.00, one hour long
	if err := model.Update(client.Context(), &s, db.Values{"analysis": db.NewJSON(json.RawMessage(scored))}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&clinician).Put("/studies/"+itoa(s.ID), url.Values{
		"lights_out":      {"22:30"},
		"lights_on":       {"23:40"}, // after the recorder stopped: clamps to the end
		"study_type":      {"titration"},
		"supplemental_o2": {"true"},
	}).AssertRedirect("/")

	client.AssertDatabaseHas("studies", db.Values{
		"id": s.ID, "lights_out_seconds": 900, "lights_on_seconds": 3600,
		"study_type": "titration", "supplemental_o2": true, "analysis_status": "queued",
	})
	queued.AssertPushed(func(job queuetest.Job[jobs.AnalyzeStudy]) bool { return job.Job.StudyID == s.ID })
	client.ActingAs(&clinician).Get("/studies/"+itoa(s.ID)).
		AssertProp("settings.lights_out", "22:30").
		AssertProp("settings.lights_on", "23:15").
		AssertProp("settings.age", 50)
}

func TestSettingsRejectLightsOutsideTheRecording(t *testing.T) {
	client := tests.New(t)
	clinician := userWithRole(t, client, models.Clinician)
	researcher := userWithRole(t, client, models.Researcher)
	s := study(t, client, true, true)

	client.ActingAs(&clinician).Put("/studies/"+itoa(s.ID), url.Values{"lights_out": {"05:00"}, "study_type": {"diagnostic"}}).
		AssertInvalid("lights_out")
	client.ActingAs(&clinician).Put("/studies/"+itoa(s.ID), url.Values{
		"lights_out": {"22:50"}, "lights_on": {"22:40"}, "study_type": {"diagnostic"},
	}).AssertInvalid("lights_on")
	client.ActingAs(&clinician).Put("/studies/"+itoa(s.ID), url.Values{"study_type": {"nap"}}).AssertInvalid("study_type")
	client.ActingAs(&researcher).Put("/studies/"+itoa(s.ID), url.Values{"study_type": {"diagnostic"}}).AssertForbidden()
}

func TestAnalysisReceivesAgeAndSettings(t *testing.T) {
	t.Setenv("ANALYSIS_PYTHON", "")
	client := tests.New(t)
	var program string
	var args []string
	processtest.New(client).Respond("*analyze.py*", processtest.AnswerFunc(func(cmd *process.Command) processtest.Answer {
		program, args = cmd.Program, cmd.Args
		return processtest.Result{Output: scored}
	}))
	s := study(t, client, false, false)
	if err := model.Update(client.Context(), &s, db.Values{"lights_out_seconds": 600, "supplemental_o2": true}); err != nil {
		t.Fatal(err)
	}

	if err := (jobs.AnalyzeStudy{StudyID: s.ID}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}

	got := strings.Join(args, " ")
	for _, want := range []string{"--age 50.8", "--lights-out 600", "--study-type diagnostic", "--supplemental-o2"} {
		if !strings.Contains(got, want) {
			t.Errorf("analysis args %q missing %q", got, want)
		}
	}
	python := filepath.Join(".venv", "bin", "python")
	if runtime.GOOS == "windows" {
		python = filepath.Join(".venv", "Scripts", "python.exe")
	}
	if !strings.HasSuffix(program, python) {
		t.Errorf("analysis runs %q, want %s", program, python)
	}
	if strings.Contains(got, "--lights-on") {
		t.Errorf("analysis args %q should leave lights on to the recording end", got)
	}
}
