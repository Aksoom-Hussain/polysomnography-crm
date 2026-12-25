package feature_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

const localModels = `{"models":[{"name":"medgemma2:latest","size":6640000000}]}`

// fakeOllama answers every question with the overview.
func fakeOllama(client *laraveltest.Client, tags string, overviews ...string) *httpclienttest.Fake {
	answers := make([]httpclienttest.Answer, len(overviews))
	for i, o := range overviews {
		content, _ := json.Marshal(map[string]any{"overview": o, "key_measures": []string{"AHI", "Invented"}})
		answers[i] = httpclienttest.JSON(map[string]any{"message": map[string]string{"content": string(content)}})
	}

	return httpclienttest.New(client).
		Respond("127.0.0.1:11434/api/tags", httpclienttest.Text(tags)).
		Respond("127.0.0.1:11434/api/chat", httpclienttest.NewSequence(answers...))
}

func analysedNight(t *testing.T, client *laraveltest.Client, consent, deidentified bool, code string, ahi, n3 float64) models.Study {
	t.Helper()

	s := study(t, client, consent, deidentified)
	err := model.Update(client.Context(), &s, db.Values{
		"subject_code": "PSG-" + code, "patient_code": crypt.NewEncrypted(code), "height_cm": 170.0, "weight_kg": 95.0,
		"analysis": db.NewJSON(json.RawMessage(fmt.Sprintf(
			`{"respiratory":{"ahi":%v,"severity":"severe"},"stats":{"TST":340,"%%N3":%v}}`, ahi, n3))),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.AssignPatient(client.Context(), &s); err != nil {
		t.Fatal(err)
	}

	return s
}

func TestAPatientSummaryIsWrittenFromDeidentifiedFacts(t *testing.T) {
	client := tests.New(t)
	clinician := userWithRole(t, client, models.Clinician)
	s := analysedNight(t, client, false, false, "A", 42.3, 9)
	ollama := fakeOllama(client, localModels,
		"The AHI puts the OSA severity at severe. The patient has a low N3 of 9 %. The BMI is above the thesis limit of 30.",
		"The AHI puts the OSA severity at severe. The BMI is above the thesis limit.")
	page := "/patients/" + itoa(*s.PatientID)

	client.ActingAs(&clinician).Get(page).AssertProp("canSummarize", true).AssertProp("summary", nil)
	client.ActingAs(&clinician).Post(page+"/summary", nil).AssertValid()

	client.ActingAs(&clinician).Get(page).
		AssertProp("summary.status", "done").
		AssertProp("summary.overview", "The AHI puts the OSA severity at severe. The BMI is above the thesis limit.").
		AssertProp("summary.removed", 0).
		AssertProp("summary.key_measures.0", "AHI").
		AssertPropMissing("summary.key_measures.1").
		AssertProp("summary.outdated", false)
	client.AssertDatabaseHas("audit_logs", db.Values{"user_id": clinician.ID, "study_id": s.ID, "action": "patient.summary.requested"})
	ollama.AssertNotSent(func(req *httpclienttest.Request) bool {
		body := string(req.Body)
		return strings.Contains(body, "Jane") || strings.Contains(body, "Doe") || strings.Contains(body, "1951") ||
			strings.Contains(body, "02.03.02") || strings.Contains(body, "PSG-") || strings.Contains(body, "PT-")
	})
	ollama.AssertSent(func(req *httpclienttest.Request) bool { return strings.Contains(string(req.Body), "AHI 42.3 /h") })

	if err := model.Update(client.Context(), &s, db.Values{"weight_kg": 60.0}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&clinician).Get(page).AssertProp("summary.outdated", true)
}

func TestSummariesFailWithoutALocalModel(t *testing.T) {
	for name, tags := range map[string]string{
		"runs in the cloud": `{"models":[{"name":"medgemma2:latest","size":384,"remote_host":"https://ollama.com:443","remote_model":"medgemma2"}]}`,
		"not installed":     `{"models":[]}`,
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			clinician := userWithRole(t, client, models.Clinician)
			s := analysedNight(t, client, false, false, "A", 42.3, 9)
			ollama := fakeOllama(client, tags, "The AHI puts the OSA severity at severe.")
			page := "/patients/" + itoa(*s.PatientID)

			client.ActingAs(&clinician).Post(page+"/summary", nil)
			res := client.ActingAs(&clinician).Get(page).AssertProp("summary.status", "failed")
			if !strings.Contains(res.Body, name) {
				t.Errorf("the page does not say %q", name)
			}
			ollama.AssertNotSent(func(req *httpclienttest.Request) bool { return strings.Contains(req.URL, "/api/chat") })
		})
	}
}

func TestATextThatDoesNotMatchTheDataIsDiscarded(t *testing.T) {
	client := tests.New(t)
	clinician := userWithRole(t, client, models.Clinician)
	s := analysedNight(t, client, false, false, "A", 42.3, 9)
	wrong := "The AHI puts the OSA severity at mild. The patient should start CPAP."
	fakeOllama(client, localModels, wrong, wrong, wrong)
	page := "/patients/" + itoa(*s.PatientID)

	client.ActingAs(&clinician).Post(page+"/summary", nil)
	client.ActingAs(&clinician).Get(page).AssertProp("summary.status", "failed").AssertProp("summary.overview", nil)
}

func TestResearchersGetTheirOwnSummary(t *testing.T) {
	client := tests.New(t)
	clinician := userWithRole(t, client, models.Clinician)
	researcher := userWithRole(t, client, models.Researcher)
	s := analysedNight(t, client, true, true, "A", 42.3, 9)
	hidden := analysedNight(t, client, false, true, "B", 42.3, 9)
	text := "The AHI puts the OSA severity at severe."
	fakeOllama(client, localModels, text, text)
	page := "/patients/" + itoa(*s.PatientID)

	client.ActingAs(&clinician).Post(page+"/summary", nil)
	client.ActingAs(&researcher).Get(page).AssertProp("summary", nil)
	client.ActingAs(&researcher).Post(page+"/summary", nil)
	client.ActingAs(&researcher).Get(page).AssertProp("summary.overview", text)
	client.ActingAs(&researcher).Post("/patients/"+itoa(*hidden.PatientID)+"/summary", nil).AssertNotFound()

	// Data behind a researcher's summary may have been withdrawn, so a changed one is hidden, not marked.
	if err := model.Update(client.Context(), &s, db.Values{"weight_kg": 60.0}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&researcher).Get(page).AssertProp("summary", nil)
}

func TestAComparisonSummaryNeedsTwoGroupsOfTwo(t *testing.T) {
	client := tests.New(t)
	clinician := userWithRole(t, client, models.Clinician)
	add := func(code, sex string, ahi, n3 float64) {
		s := analysedNight(t, client, true, false, code, ahi, n3)
		if err := model.Update(client.Context(), &s, db.Values{"sex": crypt.NewEncrypted(sex)}); err != nil {
			t.Fatal(err)
		}
	}
	add("A", "F", 10, 20)
	add("B", "F", 12, 24)
	add("C", "M", 40, 22)
	text := "The Male group has a higher median AHI. The Female group has a higher median N3."
	fakeOllama(client, localModels, text, text, text)

	client.ActingAs(&clinician).Get("/comparison?group_by=sex").AssertProp("canSummarize", false)
	client.ActingAs(&clinician).PostJSON("/comparison/summary", map[string]any{"group_by": "sex"}).AssertInvalid("summary")
	client.ActingAs(&clinician).PostJSON("/comparison/summary", map[string]any{"group_by": "name"}).AssertInvalid("group_by")

	add("D", "M", 44, 26)
	client.ActingAs(&clinician).PostJSON("/comparison/summary", map[string]any{"group_by": "sex"}).AssertValid()
	client.ActingAs(&clinician).Get("/comparison?group_by=sex").
		AssertProp("summary.status", "done").
		// N3 is really higher in men, so that sentence is gone.
		AssertProp("summary.overview", "The Male group has a higher median AHI.").
		AssertProp("summary.removed", 1).
		AssertProp("summary.facts.measures.0.label", "AHI").
		AssertProp("summary.facts.measures.0.values.0", "11 (10.5 to 11.5)")
	client.ActingAs(&clinician).Get("/comparison?group_by=severity").AssertProp("summary", nil)
	client.AssertDatabaseHas("audit_logs", db.Values{"user_id": clinician.ID, "action": "comparison.summary.requested"})
}

func TestPatientSentencesMustMatchTheirNight(t *testing.T) {
	flag := func(text string, topics ...string) models.SummaryFlag {
		return models.SummaryFlag{Text: text, Topics: topics}
	}
	severe := flag("The AHI puts the OSA severity at severe", "ahi", "severity", "osa", "apnea")
	mild := flag("The AHI puts the OSA severity at mild", "ahi", "severity", "osa", "apnea")
	sleepy := flag("The MSLT puts the patient in the sleepy OSA group", "mslt", "sleepy", "non-sleepy")
	bmi := flag("BMI is above 30, the thesis limit", "bmi")
	tst := flag("Total sleep time is under 360 min, the minimum before an MSLT", "total sleep time")
	one := &models.SummaryFacts{Person: "age 53 years, female", Columns: []models.SummaryColumn{{Label: "Night 1", Flags: []models.SummaryFlag{severe, sleepy, bmi, tst}}}}
	two := &models.SummaryFacts{Person: "age 53 years, female", Columns: []models.SummaryColumn{
		{Label: "Night 1", Flags: []models.SummaryFlag{severe}}, {Label: "Night 2", Flags: []models.SummaryFlag{mild}},
	}}

	for sentence, want := range map[string]bool{
		"The AHI indicates severe obstructive sleep apnea.":                                 true,
		"The patient is a 53-year-old female with severe OSA.":                              true,
		"The MSLT places the patient in the sleepy OSA group.":                              true,
		"The patient's BMI is above the thesis limit of 30.":                                true,
		"The total sleep time is under the minimum of 360 minutes required before an MSLT.": true,
		"The AHI indicates moderate obstructive sleep apnea.":                               false,
		"The MSLT places the patient in the non-sleepy OSA group.":                          false,
		"The patient's BMI is under the thesis limit of 30.":                                false,
		"The patient has a history of sleepiness.":                                          false,
		"The patient has severe OSA caused by obesity.":                                     false,
		"The AHI does not indicate severe OSA.":                                             false,
		"The AHI is 42.3 /h.":                                                               false,
		"The patient has a low sleep efficiency.":                                           false,
		"The patient is a 35-year-old female.":                                              false,
		"The patient should be treated for severe OSA.":                                     false,
	} {
		if kept, _ := actions.CheckOverview(one, sentence); (kept != "") != want {
			t.Errorf("one night: %q kept = %v, want %v", sentence, kept != "", want)
		}
	}
	for sentence, want := range map[string]bool{
		"On night 1, the AHI indicates severe obstructive sleep apnea.": true,
		"On night 2, the AHI indicates mild obstructive sleep apnea.":   true,
		"On night 2, the AHI indicates severe obstructive sleep apnea.": false,
		"The AHI indicates severe obstructive sleep apnea.":             false,
		"The OSA severity is mild on night 1 and severe on night 2.":    false,
		"On night 3, the AHI indicates severe obstructive sleep apnea.": false,
	} {
		if kept, _ := actions.CheckOverview(two, sentence); (kept != "") != want {
			t.Errorf("two nights: %q kept = %v, want %v", sentence, kept != "", want)
		}
	}
}

func TestComparisonSentencesMustMatchTheMedians(t *testing.T) {
	measure := func(label string, medians ...float64) models.SummaryMeasure {
		return models.SummaryMeasure{Label: label, Medians: medians}
	}
	groups := func(labels ...string) (out []models.SummaryColumn) {
		for _, l := range labels {
			out = append(out, models.SummaryColumn{Label: l})
		}
		return out
	}
	two := &models.SummaryFacts{Columns: groups("Sleepy OSA", "Non-sleepy OSA"), Measures: []models.SummaryMeasure{
		measure("ESS total", 14, 7), measure("N3", 12, 19), measure("SpO₂ nadir", 79, 83), measure("Spindle density, N2", 1.9, 2.6),
	}}
	three := &models.SummaryFacts{Columns: groups("Mild", "Moderate", "Severe"), Measures: []models.SummaryMeasure{
		measure("BMI", 26, 29, 28), measure("Arousal index", 20, 15, 40), measure("N3", 20, 12, 12),
	}}
	bmi := &models.SummaryFacts{Columns: groups("BMI 30 or less", "BMI above 30"), Measures: []models.SummaryMeasure{measure("REM", 25, 18)}}

	for _, c := range []struct {
		facts    *models.SummaryFacts
		sentence string
		want     bool
	}{
		{two, "The Sleepy OSA group has a higher median ESS total.", true},
		{two, "The Non-sleepy OSA group has a higher median N3 and a higher median Spindle density, N2.", true},
		{two, "The Sleepy OSA group has a higher median ESS total and a lower median SpO2 nadir compared to the Non-sleepy OSA group.", true},
		{two, "The Sleepy OSA group has a higher median N3.", false},
		{two, "The Non-sleepy OSA group has a higher median ESS total.", false},
		{two, "The Sleepy OSA group has a higher median ESS total and N3.", false},
		{two, "The Sleepy OSA group has a significantly higher median ESS total.", false},
		{two, "The Sleepy OSA group does not have a higher median ESS total.", false},
		{two, "The Sleepy OSA group has a higher median ESS total of 14.", false},
		{two, "The Sleepy OSA group has a higher median ESS total and the Non-sleepy OSA group N3.", false},
		{two, "The Sleepy OSA group has a higher median AHI.", false},
		{two, "ESS total is higher in the Sleepy OSA group.", false},
		{three, "The Moderate group has the highest median BMI and the lowest median Arousal index.", true},
		{three, "The Severe group has a higher median BMI than the Mild group.", true},
		{three, "The Severe group has the highest median BMI.", false},
		{three, "The Severe group has the lowest median N3.", false},
		{bmi, "The BMI 30 or less group has a higher median REM.", true},
		// medgemma2 wrote this one in a trial.
		{bmi, "The group with BMI above 30 had a higher REM compared to the group with BMI 30 or less.", false},
	} {
		if kept, _ := actions.CheckOverview(c.facts, c.sentence); (kept != "") != c.want {
			t.Errorf("%q kept = %v, want %v", c.sentence, kept != "", c.want)
		}
	}
}
