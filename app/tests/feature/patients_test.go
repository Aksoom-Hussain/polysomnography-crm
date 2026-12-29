package feature_test

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/jobs"
	"app/models"
	"app/tests"
)

// edfFile is a one-signal, 60 s recording with the given EDF+ patient field and start.
func edfFile(patient, date, clock string) []byte {
	var b strings.Builder
	put := func(width int, v any) { fmt.Fprintf(&b, "%-*v", width, v) }
	put(8, "0")
	put(80, patient)
	put(80, "Startdate X X X X")
	put(8, date)
	put(8, clock)
	put(8, 512)
	put(44, "EDF+C")
	put(8, 60)
	put(8, 1)
	put(4, 1)
	put(16, "EEG C3-M2")
	put(80, "")
	put(8, "uV")
	put(8, -100)
	put(8, 100)
	put(8, -2048)
	put(8, 2047)
	put(80, "")
	put(8, 1)
	put(32, "")

	return append([]byte(b.String()), make([]byte, 120)...)
}

func upload(client *laraveltest.Client, user *models.User, name string, content []byte) *webtest.Response {
	return client.ActingAs(user).Upload("/studies", nil, webtest.File{Field: "files[]", Name: name, Content: content})
}

func allStudies(t *testing.T, client *laraveltest.Client) []models.Study {
	t.Helper()

	found, err := model.Query[models.Study]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range found {
		t.Cleanup(func() { _ = os.Remove(actions.StoragePath(client.Context(), s.RawPath)) })
		if s.RawPath != "edf/raw/"+s.SubjectCode+".edf" {
			t.Errorf("raw path %q does not work on every system", s.RawPath)
		}
	}

	return found
}

// Invented people.
const (
	jane = "T001 F 02-MAY-1951 Jane_Doe"
	john = "T002 M 01-JAN-1980 John_Roe"
)

func TestUploadedRecordingsAreFiledUnderTheirPatient(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	clinician := userWithRole(t, client, models.Clinician)

	// The daytime test arrives first; the link must not depend on file order.
	upload(client, &clinician, "day.edf", edfFile(jane, "03.03.26", "08.55.00")).AssertValid()
	upload(client, &clinician, "night.edf", edfFile(jane, "02.03.26", "22.15.00")).AssertValid()
	upload(client, &clinician, "other.edf", edfFile(john, "04.03.26", "22.00.00")).AssertValid()

	studies := allStudies(t, client)
	if len(studies) != 3 {
		t.Fatalf("%d studies, want 3", len(studies))
	}
	day, night, other := studies[0], studies[1], studies[2]
	if *day.PatientID != *night.PatientID || *other.PatientID == *night.PatientID {
		t.Fatal("recordings are not grouped by patient")
	}
	if day.StudyType != "mslt" || day.OvernightStudyID == nil || *day.OvernightStudyID != night.ID {
		t.Fatalf("daytime recording is %q linked to %v, want mslt linked to the night before", day.StudyType, day.OvernightStudyID)
	}
	if night.StudyType != "diagnostic" {
		t.Fatalf("overnight recording became %q", night.StudyType)
	}
	queued.AssertPushed(func(job queuetest.Job[jobs.AnalyzeStudy]) bool { return job.Job.StudyID == night.ID })
	client.AssertDatabaseHas("audit_logs", db.Values{"study_id": night.ID, "user_id": clinician.ID, "action": "study.import"})

	client.ActingAs(&clinician).Get("/patients/"+itoa(*night.PatientID)).
		AssertProp("identity.hospital_code", "T001").
		AssertProp("recordings.0.id", night.ID).
		AssertProp("recordings.1.id", day.ID).
		AssertPropMissing("recordings.2").
		AssertProp("nights.0.study_id", night.ID).
		AssertPropMissing("nights.1")
}

func TestUploadRejectsDuplicatesAndFilesThatAreNotEDF(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	clinician := userWithRole(t, client, models.Clinician)
	researcher := userWithRole(t, client, models.Researcher)
	night := edfFile(jane, "02.03.26", "22.15.00")

	upload(client, &researcher, "night.edf", night).AssertForbidden()
	upload(client, &clinician, "night.edf", night).AssertValid()
	upload(client, &clinician, "again.edf", night).AssertInvalid("files")
	upload(client, &clinician, "notes.edf", []byte("not a recording")).AssertInvalid("files")

	if n := len(allStudies(t, client)); n != 1 {
		t.Fatalf("%d studies, want 1", n)
	}
}

func TestPatientMatching(t *testing.T) {
	enc := crypt.NewEncrypted[string]
	patient := models.Patient{Name: enc("Jane Doe"), HospitalCode: enc("T001"), Birthdate: enc("02-MAY-1951")}
	for name, c := range map[string]struct {
		code, name, born string
		want             bool
	}{
		"same code, name spelled differently": {"t001", "Jayne Doe", "02-MAY-1951", true},
		"no code, same name":                  {"", "jane doe", "", true},
		"other code, same name":               {"T009", "Jane Doe", "02-MAY-1951", false},
		"namesake with another birthdate":     {"", "Jane Doe", "01-JAN-1990", false},
		"reused code, another birthdate":      {"T001", "John Roe", "01-JAN-1990", false},
		"blank header":                        {"", "", "", false},
	} {
		s := models.Study{PatientCode: enc(c.code), PatientName: enc(c.name), Birthdate: enc(c.born)}
		if got := patient.Matches(&s); got != c.want {
			t.Errorf("%s: matches = %v, want %v", name, got, c.want)
		}
	}
}

func TestResearchersSeeOnlyResearchReadyRecordingsOfAPatient(t *testing.T) {
	client := tests.New(t)
	researcher := userWithRole(t, client, models.Researcher)
	ready := study(t, client, true)
	study(t, client, false)
	hidden := study(t, client, false)
	if err := actions.CreatePatient(client.Context(), &hidden); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&researcher).Get("/patients").
		AssertProp("patients.0.recordings", 1).
		AssertPropMissing("patients.0.name").
		AssertPropMissing("patients.1")
	res := client.ActingAs(&researcher).Get("/patients/"+itoa(*ready.PatientID)).
		AssertProp("recordings.0.id", ready.ID).
		AssertPropMissing("recordings.1").
		AssertPropMissing("recordings.0.recorded_on").
		AssertPropMissing("identity").
		AssertPropMissing("otherPatients")
	if strings.Contains(res.Body, "Jane") || strings.Contains(res.Body, "MRN-1") {
		t.Fatal("profile carries patient identifiers")
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"study_id": ready.ID, "action": "patient.view"})
	client.ActingAs(&researcher).Get("/patients/" + itoa(*hidden.PatientID)).AssertNotFound()
}

func TestMovingARecordingToAnotherPatient(t *testing.T) {
	client := tests.New(t)
	clinician := userWithRole(t, client, models.Clinician)
	researcher := userWithRole(t, client, models.Researcher)
	night := study(t, client, true)
	day := study(t, client, false)
	if err := model.Update(client.Context(), &day, db.Values{"study_type": "mslt", "overnight_study_id": night.ID}); err != nil {
		t.Fatal(err)
	}
	from := *night.PatientID
	url := "/studies/" + itoa(day.ID) + "/patient"

	client.ActingAs(&researcher).PutJSON(url, map[string]any{"patient_id": nil}).AssertForbidden()
	client.ActingAs(&clinician).PutJSON(url, map[string]any{"patient_id": 999999}).AssertInvalid("patient_id")

	client.ActingAs(&clinician).PutJSON(url, map[string]any{"patient_id": nil}).AssertValid()
	client.AssertDatabaseHas("studies", db.Values{"id": day.ID, "overnight_study_id": nil})
	client.AssertDatabaseMissing("studies", db.Values{"id": day.ID, "patient_id": from})
	client.AssertDatabaseHas("audit_logs", db.Values{"study_id": day.ID, "action": "study.patient.changed"})

	moved, err := model.Find[models.Study](client.Context(), day.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&clinician).PutJSON("/studies/"+itoa(night.ID)+"/patient", map[string]any{"patient_id": *moved.PatientID}).AssertValid()
	client.AssertDatabaseMissing("patients", db.Values{"id": from})
}

func TestComparisonHasOneRowPerPatientAndGroupsThem(t *testing.T) {
	client := tests.New(t)
	clinician := userWithRole(t, client, models.Clinician)
	researcher := userWithRole(t, client, models.Researcher)

	analysis := func(ahi float64, severity string) db.JSON[json.RawMessage] {
		return db.NewJSON(json.RawMessage(fmt.Sprintf(`{"respiratory":{"ahi":%v,"severity":%q}}`, ahi, severity)))
	}
	add := func(code, recordedOn string, values db.Values) models.Study {
		s := study(t, client, true)
		values["subject_code"] = "PSG-" + code + recordedOn
		values["patient_code"] = crypt.NewEncrypted(code)
		values["recorded_on"] = crypt.NewEncrypted(recordedOn)
		if err := model.Update(client.Context(), &s, values); err != nil {
			t.Fatal(err)
		}
		if err := actions.AssignPatient(client.Context(), &s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	add("A", "09.03.26 22.00.00", db.Values{"analysis": analysis(99, "severe")})
	first := add("A", "02.03.26 22.00.00", db.Values{"analysis": analysis(10, "mild")})
	add("A", "01.03.26 22.00.00", db.Values{"analysis": analysis(1, "normal"), "study_type": "titration"})
	add("B", "02.03.26 22.00.00", db.Values{"analysis": analysis(14, "mild")})
	add("C", "02.03.26 22.00.00", db.Values{"analysis": analysis(40, "severe"), "deidentified_path": nil})
	add("D", "02.03.26 22.00.00", db.Values{"analysis": analysis(50, "severe"), "study_type": "titration"})
	add("E", "02.03.26 22.00.00", db.Values{})

	// Groups are normal, mild, moderate, severe.
	client.ActingAs(&clinician).Get("/comparison?group_by=severity").
		AssertProp("comparison.patients.0.study_id", first.ID).
		AssertProp("comparison.groups.1.n", 2).
		AssertProp("comparison.stats.ahi.1.mean", 12.0).
		AssertProp("comparison.stats.ahi.1.median", 12.0).
		AssertProp("comparison.groups.3.n", 1).
		AssertPropMissing("comparison.patients.3").
		AssertProp("comparison.left_out.0.reason", "no diagnostic overnight study").
		AssertProp("comparison.left_out.1.reason", "not analysed yet")

	client.ActingAs(&researcher).Get("/comparison").
		AssertProp("groupBy", "phenotype").
		AssertProp("comparison.groups.2.label", "Not recorded").
		AssertProp("comparison.groups.2.n", 2).
		AssertPropMissing("comparison.patients.2").
		AssertPropMissing("comparison.left_out.0")
	client.AssertDatabaseHas("audit_logs", db.Values{"user_id": researcher.ID, "action": "comparison.view"})
}

func TestSummarizeMatchesNumPy(t *testing.T) {
	got := actions.Summarize([]float64{7, 1, 3, 10})
	// np.mean, np.std(ddof=1), np.percentile 25/50/75
	for name, pair := range map[string][2]float64{
		"mean": {*got.Mean, 5.25}, "sd": {*got.SD, 4.031128874149275},
		"q1": {*got.Q1, 2.5}, "median": {*got.Median, 5}, "q3": {*got.Q3, 7.75},
	} {
		if d := pair[0] - pair[1]; d > 1e-9 || d < -1e-9 {
			t.Errorf("%s = %v, want %v", name, pair[0], pair[1])
		}
	}
	if one := actions.Summarize([]float64{4}); one.SD != nil || *one.Median != 4 {
		t.Errorf("a single value has no SD: %+v", one)
	}
}
