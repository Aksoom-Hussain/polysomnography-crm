package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/tests"
)

func TestMSLTNapsGiveMeanLatencySorempsAndGroup(t *testing.T) {
	client := tests.New(t)
	clinician := userWithRole(t, client, models.Clinician)
	researcher := userWithRole(t, client, models.Researcher)
	s := scoredStudy(t, client)
	url := "/studies/" + itoa(s.ID) + "/mslt-naps"
	report := "/studies/" + itoa(s.ID) + "/report"
	nap := func(n int, fields map[string]any) map[string]any {
		fields["nap"] = n
		return fields
	}

	client.ActingAs(&clinician).PostJSON(url, nap(1, map[string]any{"sleep_latency_min": 4, "lights_out": "09:02"})).
		AssertRedirect("/")
	client.ActingAs(&clinician).Get(report).
		AssertProp("mslt.naps", 1).
		AssertProp("mslt.mean_sleep_latency", 4).
		AssertProp("mslt.group", nil)

	client.ActingAs(&clinician).PostJSON(url, nap(2, map[string]any{"no_sleep": true})).AssertValid()
	client.ActingAs(&clinician).PostJSON(url, nap(3, map[string]any{"sleep_latency_min": 3.5, "rem_latency_min": 9})).AssertValid()
	client.ActingAs(&clinician).PostJSON(url, nap(4, map[string]any{"sleep_latency_min": 6, "tst_min": 14, "n2_min": 9})).AssertValid()
	client.ActingAs(&clinician).PostJSON(url, nap(5, map[string]any{"sleep_latency_min": 1})).AssertValid()

	// (4 + 20 + 3.5 + 6 + 1) / 5 = 6.9
	client.ActingAs(&researcher).Get(report).
		AssertProp("mslt.naps", 5).
		AssertProp("mslt.mean_sleep_latency", 6.9).
		AssertProp("mslt.soremps", 1).
		AssertProp("mslt.group", "sleepy_osa").
		AssertProp("msltNaps.1.sleep_latency_min", nil)

	client.ActingAs(&clinician).PostJSON(url, nap(5, map[string]any{"sleep_latency_min": 20})).AssertValid()
	client.AssertDatabaseCount("mslt_naps", 5)
	client.ActingAs(&clinician).Get(report).
		AssertProp("mslt.mean_sleep_latency", 10.7).
		AssertProp("mslt.group", "non_sleepy_osa")

	client.ActingAs(&clinician).Delete(url + "/5").AssertRedirect(report)
	client.ActingAs(&clinician).Get(report).AssertProp("mslt.naps", 4).AssertProp("mslt.group", nil)
	client.AssertDatabaseHas("audit_logs", db.Values{"study_id": s.ID, "action": "study.mslt.nap.deleted"})

	client.ActingAs(&clinician).PostJSON(url, nap(6, map[string]any{"sleep_latency_min": 4})).AssertInvalid("nap")
	client.ActingAs(&clinician).PostJSON(url, nap(1, map[string]any{})).AssertInvalid("sleep_latency_min")
	client.ActingAs(&clinician).PostJSON(url, nap(1, map[string]any{"sleep_latency_min": 25})).AssertInvalid("sleep_latency_min")
	client.ActingAs(&clinician).PostJSON(url, nap(1, map[string]any{"no_sleep": true, "sleep_latency_min": 4})).
		AssertInvalid("sleep_latency_min")
	client.ActingAs(&clinician).PostJSON(url, nap(1, map[string]any{"no_sleep": true, "rem_latency_min": 4})).
		AssertInvalid("rem_latency_min")
	client.ActingAs(&clinician).PostJSON(url, nap(1, map[string]any{"sleep_latency_min": 4, "rem_latency_min": 16})).
		AssertInvalid("rem_latency_min")
	client.ActingAs(&researcher).PostJSON(url, nap(1, map[string]any{"sleep_latency_min": 4})).AssertForbidden()
	client.ActingAs(&researcher).Delete(url + "/1").AssertForbidden()
}

func TestThesisExportCarriesTheMSLTGroup(t *testing.T) {
	client := tests.New(t)
	clinician := userWithRole(t, client, models.Clinician)
	s := scoredStudy(t, client)
	for n, latency := range []float64{9, 12, 10, 14, 11} {
		client.ActingAs(&clinician).PostJSON("/studies/"+itoa(s.ID)+"/mslt-naps", map[string]any{
			"nap": n + 1, "sleep_latency_min": latency,
		})
	}

	row := exportRows(t, client.ActingAs(&clinician).Get("/exports/thesis").Body)[s.SubjectCode]
	for column, want := range map[string]string{
		"group": "non_sleepy_osa", "mslt_naps": "5", "mslt_msl_min": "11.2", "soremp_count": "0",
	} {
		if row[column] != want {
			t.Errorf("%s = %q, want %q", column, row[column], want)
		}
	}
}
