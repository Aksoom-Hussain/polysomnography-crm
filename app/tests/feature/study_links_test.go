package feature_test

import (
	"encoding/json"
	"testing"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestMSLTStudyLinksToTheSamePatientsOvernightStudy(t *testing.T) {
	client := tests.New(t)
	clinician := userWithRole(t, client, models.Clinician)
	researcher := userWithRole(t, client, models.Researcher)
	overnight := study(t, client, true, true)
	mslt := study(t, client, true, false)
	other := study(t, client, false, false)
	analysis := db.NewJSON(json.RawMessage(microScored))
	for s, values := range map[*models.Study]db.Values{
		&overnight: {"analysis": analysis},
		&mslt:      {"analysis": analysis, "study_type": "mslt"},
		&other:     {"patient_code": crypt.NewEncrypted("MRN-2")},
	} {
		if err := model.Update(client.Context(), s, values); err != nil {
			t.Fatal(err)
		}
	}
	if err := actions.AssignPatient(client.Context(), &other); err != nil {
		t.Fatal(err)
	}
	url := "/studies/" + itoa(mslt.ID) + "/overnight-study"

	client.ActingAs(&clinician).Get("/studies/"+itoa(mslt.ID)).
		AssertProp("overnightCandidates.0.id", overnight.ID).
		AssertPropMissing("overnightCandidates.1").
		AssertProp("overnightStudy", nil)

	client.ActingAs(&clinician).PutJSON(url, map[string]any{"overnight_study_id": other.ID}).AssertInvalid("overnight_study_id")
	client.ActingAs(&clinician).PutJSON(url, map[string]any{"overnight_study_id": mslt.ID}).AssertInvalid("overnight_study_id")
	client.ActingAs(&clinician).PutJSON("/studies/"+itoa(overnight.ID)+"/overnight-study", map[string]any{
		"overnight_study_id": mslt.ID,
	}).AssertInvalid("overnight_study_id")
	client.ActingAs(&researcher).PutJSON(url, map[string]any{"overnight_study_id": overnight.ID}).AssertForbidden()

	client.ActingAs(&clinician).PutJSON(url, map[string]any{"overnight_study_id": overnight.ID}).AssertValid()
	client.AssertDatabaseHas("studies", db.Values{"id": mslt.ID, "overnight_study_id": overnight.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"study_id": mslt.ID, "action": "study.overnight.linked"})
	client.ActingAs(&clinician).Get("/studies/"+itoa(mslt.ID)).AssertProp("overnightStudy.id", overnight.ID)
	client.ActingAs(&clinician).Get("/studies/"+itoa(overnight.ID)+"/report").AssertProp("napStudies.0.id", mslt.ID)

	rows := exportRows(t, client.ActingAs(&clinician).Get("/exports/thesis").Body)
	if _, ok := rows[mslt.SubjectCode]; ok || len(rows) != 1 {
		t.Fatalf("export rows %v: the MSLT recording is not a subject of its own", rows)
	}

	client.ActingAs(&clinician).PutJSON(url, map[string]any{"overnight_study_id": nil}).AssertValid()
	client.AssertDatabaseHas("studies", db.Values{"id": mslt.ID, "overnight_study_id": nil})

	client.ActingAs(&clinician).PutJSON(url, map[string]any{"overnight_study_id": overnight.ID}).AssertValid()
	client.ActingAs(&clinician).PutJSON("/studies/"+itoa(mslt.ID), map[string]any{"study_type": "diagnostic"}).AssertValid()
	client.AssertDatabaseHas("studies", db.Values{"id": mslt.ID, "overnight_study_id": nil})
}
