package feature_test

import (
	"encoding/json"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestDashboardCountsStudiesAndListsOpenWork(t *testing.T) {
	client := tests.New(t)
	clinician := userWithRole(t, client, models.Clinician)
	update := func(s models.Study, values db.Values) {
		t.Helper()
		if err := model.Update(client.Context(), &s, values); err != nil {
			t.Fatal(err)
		}
	}

	// All three are the same person, so they are one patient and one row in the completeness list.
	night := study(t, client, true, false)
	update(night, db.Values{
		"analysis":        db.NewJSON(json.RawMessage(`{"respiratory":{"ahi":20,"severity":"moderate"}}`)),
		"analysis_status": "done", "height_cm": 170.0, "weight_kg": 70.0,
	})
	failed := study(t, client, false, false)
	update(failed, db.Values{"analysis_status": "failed", "study_type": "titration"})
	nap := study(t, client, false, true)
	update(nap, db.Values{"analysis_status": "queued", "study_type": "mslt"})

	res := client.ActingAs(&clinician).Get("/dashboard").AssertOK().
		AssertProp("dashboard.patients", 1).
		AssertProp("dashboard.recordings", 3).
		AssertProp("dashboard.overnight", 2).
		AssertProp("dashboard.analysed", 1).
		AssertProp("dashboard.pending", 1).
		AssertProp("dashboard.released", 0).
		AssertProp("dashboard.study_types.mslt", 1).
		AssertProp("dashboard.cohort", 1).
		AssertProp("dashboard.severity.2.n", 1).
		AssertProp("dashboard.phenotypes.2.key", "unknown").
		AssertProp("dashboard.completeness_of", 1).
		AssertProp("dashboard.completeness.0.n", 1).
		AssertProp("dashboard.completeness.1.n", 0).
		AssertProp("dashboard.completeness.2.n", 1).
		AssertProp("dashboard.completeness.7.n", 1).
		AssertProp("dashboard.completeness.8.n", 0).
		AssertProp("dashboard.attention_total", 3).
		AssertProp("dashboard.attention.0.study_id", failed.ID).
		AssertProp("dashboard.attention.0.reasons.0", "Analysis failed").
		AssertProp("dashboard.attention.1.reasons.0", "Not linked to an overnight study").
		AssertProp("dashboard.attention.2.reasons.0", "Waiting for de-identification").
		AssertPropMissing("activity")
	if strings.Contains(res.Body, "Jane") || strings.Contains(res.Body, "MRN-1") {
		t.Fatal("dashboard carries patient identifiers")
	}
}

func TestDashboardShowsEachRoleOnlyItsOwn(t *testing.T) {
	client := tests.New(t)
	researcher := userWithRole(t, client, models.Researcher)
	admin := userWithRole(t, client, models.Admin)
	ready := study(t, client, true, true)
	study(t, client, false, true)
	study(t, client, true, false)

	client.ActingAs(&researcher).Get("/dashboard").
		AssertProp("dashboard.recordings", 1).
		AssertProp("dashboard.recent.0.id", ready.ID).
		AssertPropMissing("dashboard.recent.1").
		AssertPropMissing("dashboard.attention.0").
		AssertPropMissing("dashboard.completeness.7").
		AssertPropMissing("activity")

	client.ActingAs(&admin).Get("/audit").AssertOK()
	client.ActingAs(&admin).Get("/dashboard").AssertProp("dashboard.recordings", 3)
	client.NewBrowser().Get("/dashboard").AssertRedirectToRoute("login")
}
