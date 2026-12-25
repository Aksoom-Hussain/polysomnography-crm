package feature_test

import (
	"encoding/json"
	"testing"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func scoredStudy(t *testing.T, client *laraveltest.Client) models.Study {
	t.Helper()

	s := study(t, client, true, true)
	if err := model.Update(client.Context(), &s, db.Values{"analysis": db.NewJSON(json.RawMessage(scored))}); err != nil {
		t.Fatal(err)
	}

	return s
}

func TestCliniciansRecordBloodResultsOnTheReport(t *testing.T) {
	client := tests.New(t)
	clinician := userWithRole(t, client, models.Clinician)
	researcher := userWithRole(t, client, models.Researcher)
	s := scoredStudy(t, client)
	url := "/studies/" + itoa(s.ID) + "/biomarkers"

	client.ActingAs(&clinician).PutJSON(url, map[string]any{"collected_on": "2026-06-09", "il6": 4.2, "ldl": 131}).
		AssertRedirect("/")

	client.AssertDatabaseHas("audit_logs", db.Values{"study_id": s.ID, "action": "study.biomarkers.updated"})
	client.ActingAs(&researcher).Get("/studies/"+itoa(s.ID)+"/report").
		AssertProp("study.biomarkers.il6", 4.2).
		AssertProp("study.biomarkers.ldl", 131).
		AssertProp("study.biomarkers.collected_on", "2026-06-09").
		AssertPropMissing("attachments")

	client.ActingAs(&clinician).PutJSON(url, map[string]any{"hdl": -1}).AssertInvalid("hdl")
	client.ActingAs(&clinician).PutJSON(url, map[string]any{"collected_on": "9 June"}).AssertInvalid("collected_on")
	client.ActingAs(&researcher).PutJSON(url, map[string]any{"il6": 1}).AssertForbidden()
}

func TestScannedFormsAreKeptPrivately(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	clinician := userWithRole(t, client, models.Clinician)
	researcher := userWithRole(t, client, models.Researcher)
	s := scoredStudy(t, client)
	url := "/studies/" + itoa(s.ID) + "/attachments"
	form := map[string][]string{"kind": {"ess"}}

	client.ActingAs(&clinician).Upload(url, form, webtest.FakeImage("file", "jane doe ess.png", 800, 1100)).
		AssertRedirect("/")

	attachment, err := model.Query[models.StudyAttachment]().WhereEq("study_id", s.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if attachment.Kind != "ess" || attachment.ContentType != "image/png" || attachment.OriginalName.Value != "jane doe ess.png" {
		t.Fatalf("stored %+v", attachment)
	}
	client.Disk("local").AssertExists(attachment.Path)

	file := url + "/" + itoa(attachment.ID)
	client.ActingAs(&clinician).Get(file).AssertOK().AssertHeader("Content-Type", "image/png")
	client.ActingAs(&clinician).Get("/studies/"+itoa(s.ID)+"/report").AssertProp("attachments.0.kind", "ess")

	client.ActingAs(&researcher).Get(file).AssertForbidden()
	client.ActingAs(&researcher).Upload(url, form, webtest.FakeImage("file", "x.png", 10, 10)).AssertForbidden()

	other := study(t, client, false, false)
	client.ActingAs(&clinician).Get("/studies/" + itoa(other.ID) + "/attachments/" + itoa(attachment.ID)).AssertNotFound()

	client.ActingAs(&clinician).Upload(url, form, webtest.File{Field: "file", Name: "form.html", Content: []byte("<script>alert(1)</script>")}).
		AssertInvalid("file")
	client.ActingAs(&clinician).Upload(url, map[string][]string{"kind": {"diary"}}, webtest.FakeImage("file", "x.png", 10, 10)).
		AssertInvalid("kind")

	client.ActingAs(&clinician).Get("/studies/" + itoa(s.ID) + "/report")
	client.ActingAs(&clinician).Delete(file).AssertRedirect("/studies/" + itoa(s.ID) + "/report")
	client.Disk("local").AssertMissing(attachment.Path)
	client.AssertDatabaseMissing("study_attachments", db.Values{"id": attachment.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"study_id": s.ID, "action": "study.attachment.deleted"})
}

func TestCliniciansEnterQuestionnaireScoresFromPaperForms(t *testing.T) {
	client := tests.New(t)
	clinician := userWithRole(t, client, models.Clinician)
	researcher := userWithRole(t, client, models.Researcher)
	s := scoredStudy(t, client)
	url := "/studies/" + itoa(s.ID) + "/questionnaires"
	ess := func(items ...any) map[string]any {
		return map[string]any{"instrument": "ess", "language": "hi", "administered_on": "2026-06-10", "items": items}
	}

	client.ActingAs(&clinician).PostJSON(url, ess(1, 2, 3, 0, 2, 1, 1, 2)).AssertRedirect("/")
	client.ActingAs(&clinician).PostJSON(url, ess(3, 2, 3, 0, 2, 1, 1, 2)).AssertValid()

	client.AssertDatabaseCount("questionnaires", 1)
	client.AssertDatabaseHas("questionnaires", db.Values{
		"study_id": s.ID, "instrument": "ess", "language": "hi", "total": 14, "entered_by": clinician.ID,
	})
	client.AssertDatabaseHas("audit_logs", db.Values{"study_id": s.ID, "action": "study.questionnaire.ess"})
	client.ActingAs(&researcher).Get("/studies/"+itoa(s.ID)+"/report").
		AssertProp("questionnaires.0.total", 14).
		AssertProp("questionnaires.0.instrument", "ess")

	client.ActingAs(&clinician).PostJSON(url, ess(1, 2, 3, 0, 2, 1, 1)).AssertInvalid("items")
	client.ActingAs(&clinician).PostJSON(url, ess(1, 2, 3, 0, 2, 1, 1, 4)).AssertInvalid("items.7")
	client.ActingAs(&clinician).PostJSON(url, ess(1, nil, 3, 0, 2, 1, 1, 2)).AssertInvalid("items.1")
	client.ActingAs(&clinician).PostJSON(url, map[string]any{
		"instrument": "fss", "language": "en", "administered_on": "2026-06-10", "items": []int{0, 1, 1, 1, 1, 1, 1, 1, 1},
	}).AssertInvalid("items.0")
	client.ActingAs(&clinician).PostJSON(url, map[string]any{"instrument": "psqi"}).AssertInvalid("instrument")
	client.ActingAs(&researcher).PostJSON(url, ess(1, 2, 3, 0, 2, 1, 1, 2)).AssertForbidden()
}

func TestStopBangAgeAndSexComeFromTheRecording(t *testing.T) {
	client := tests.New(t)
	clinician := userWithRole(t, client, models.Clinician)
	researcher := userWithRole(t, client, models.Researcher)
	s := scoredStudy(t, client) // born 02-MAY-1951, recorded 02.03.02, sex F

	client.ActingAs(&clinician).Get("/studies/"+itoa(s.ID)+"/report").
		AssertProp("stopBangFacts.age_gt_50", 1).
		AssertProp("stopBangFacts.male", 0)
	client.ActingAs(&researcher).Get("/studies/" + itoa(s.ID) + "/report").AssertPropMissing("stopBangFacts")

	if err := model.Update(client.Context(), &s, db.Values{"sex": crypt.NewEncrypted(""), "birthdate": crypt.NewEncrypted("")}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&clinician).Get("/studies/" + itoa(s.ID) + "/report").
		AssertPropMissing("stopBangFacts.age_gt_50").
		AssertPropMissing("stopBangFacts.male")
}

func TestBodyMeasurementsAnswerStopBang(t *testing.T) {
	client := tests.New(t)
	clinician := userWithRole(t, client, models.Clinician)
	researcher := userWithRole(t, client, models.Researcher)
	s := scoredStudy(t, client)
	url := "/studies/" + itoa(s.ID) + "/measurements"
	report := "/studies/" + itoa(s.ID) + "/report"

	client.ActingAs(&clinician).Get(report).AssertPropMissing("stopBangFacts.bmi_gt_35")

	client.ActingAs(&clinician).PutJSON(url, map[string]any{"height_cm": 170, "weight_kg": 105}).AssertRedirect(report)
	client.AssertDatabaseHas("studies", db.Values{"id": s.ID, "height_cm": 170, "weight_kg": 105})
	client.AssertDatabaseHas("audit_logs", db.Values{"study_id": s.ID, "action": "study.measurements.updated"})
	client.ActingAs(&clinician).Get(report).AssertProp("stopBangFacts.bmi_gt_35", 1) // 36.3 kg/m²

	client.ActingAs(&clinician).PutJSON(url, map[string]any{"height_cm": 170, "weight_kg": 101}).AssertValid()
	client.ActingAs(&clinician).Get(report).AssertProp("stopBangFacts.bmi_gt_35", 0) // 34.9 kg/m²
	client.ActingAs(&researcher).Get(report).AssertProp("study.height_cm", 170).AssertPropMissing("stopBangFacts")

	client.ActingAs(&clinician).PutJSON(url, map[string]any{"neck_cm": 41}).AssertValid()
	client.ActingAs(&clinician).Get(report).
		AssertProp("stopBangFacts.neck_gte_40cm", 1).
		AssertPropMissing("stopBangFacts.bmi_gt_35") // each measurement is optional; saving clears the others
	client.ActingAs(&clinician).PutJSON(url, map[string]any{"neck_cm": 39.5}).AssertValid()
	client.ActingAs(&clinician).Get(report).AssertProp("stopBangFacts.neck_gte_40cm", 0)

	client.ActingAs(&clinician).PutJSON(url, map[string]any{"height_cm": 1.7}).AssertInvalid("height_cm")
	client.ActingAs(&clinician).PutJSON(url, map[string]any{"neck_cm": 400}).AssertInvalid("neck_cm")
	client.ActingAs(&researcher).PutJSON(url, map[string]any{"height_cm": 170}).AssertForbidden()
}
