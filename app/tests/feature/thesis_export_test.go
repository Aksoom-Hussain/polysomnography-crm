package feature_test

import (
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

const microScored = `{"engine":"yasa 0.8.1","stats":{"TST":412.5,"SE":88.1,"%N2":51.2},` +
	`"respiratory":{"ahi":23.4,"ahi_4":15.4},"arousals":{"index":12.1},"rules":{"staging":"IV.1 (automatic, YASA)"},` +
	`"scoring":{"edited_epochs":[3,4]},"bandpower":{"N3":{"Delta":0.71}},` +
	`"microstructure":{"spindles":{"channel":"C4:M1","stages":{"N2":{"density":2.41,"frequency_hz":13.15}}},` +
	`"slow_waves":{"channel":"F4:M1","stages":{"N3":{"density":6.31,"slope_uv_s":213.47}}}}}`

func exportRows(t *testing.T, body string) map[string]map[string]string {
	t.Helper()

	records, err := csv.NewReader(strings.NewReader(body)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string]map[string]string{}
	for _, record := range records[1:] {
		row := map[string]string{}
		for i, name := range records[0] {
			row[name] = record[i]
		}
		rows[row["subject_code"]] = row
	}

	return rows
}

func TestThesisExportHasOneRowPerConsentedSubject(t *testing.T) {
	client := tests.New(t)
	clinician := userWithRole(t, client, models.Clinician)
	researcher := userWithRole(t, client, models.Researcher)
	ready := study(t, client, true, true)
	notDeidentified := study(t, client, true, false)
	noConsent := study(t, client, false, false)
	for _, s := range []*models.Study{&ready, &notDeidentified, &noConsent} {
		if err := model.Update(client.Context(), s, db.Values{"analysis": db.NewJSON(json.RawMessage(microScored))}); err != nil {
			t.Fatal(err)
		}
	}
	il6 := 4.2
	if err := model.Update(client.Context(), &ready, db.Values{
		"height_cm": 170, "weight_kg": 80, "biomarkers": db.JSON[models.Biomarkers]{V: models.Biomarkers{IL6: &il6}},
	}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&clinician).PostJSON("/studies/"+itoa(ready.ID)+"/questionnaires", map[string]any{
		"instrument": "ess", "language": "en", "administered_on": "2026-06-10", "items": []int{2, 2, 2, 2, 2, 1, 1, 1},
	})

	res := client.ActingAs(&researcher).Get("/exports/thesis").AssertOK()
	rows := exportRows(t, res.Body)
	if len(rows) != 1 {
		t.Fatalf("researcher export has %d rows, want only the consented de-identified study", len(rows))
	}
	row := rows[ready.SubjectCode]
	for column, want := range map[string]string{
		"age_years": "50", "sex": "F", "bmi": "27.7", "height_cm": "170", "neck_cm": "",
		"ess_total": "13", "fss_total": "", "tst_min": "412.5", "n2_pct": "51.2", "ahi_4": "15.4",
		"spindle_density_N2": "2.41", "spindle_frequency_hz_N2": "13.15", "spindle_density_N3": "",
		"sw_density_N3": "6.31", "sw_slope_uv_s_N3": "213.47", "delta_power_rel_N3": "0.71",
		"spindle_channel": "C4:M1", "blood_il6": "4.2", "blood_ldl": "", "edited_epochs": "2", "group": "", "mslt_naps": "0", "mslt_msl_min": "", "soremp_count": "",
	} {
		if row[column] != want {
			t.Errorf("%s = %q, want %q", column, row[column], want)
		}
	}
	if strings.Contains(res.Body, "Jane") || strings.Contains(res.Body, "MRN-1") {
		t.Fatal("export carries patient identifiers")
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"study_id": ready.ID, "action": "study.thesis.exported"})

	rows = exportRows(t, client.ActingAs(&clinician).Get("/exports/thesis").AssertOK().Body)
	if _, ok := rows[notDeidentified.SubjectCode]; !ok || len(rows) != 2 {
		t.Fatalf("clinician export has %v, want both consented studies", rows)
	}
}
