package feature_test

import (
	"testing"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/support/edf"
	"app/tests"
)

func userWithRole(t *testing.T, client *laraveltest.Client, role models.Role) models.User {
	t.Helper()

	user, err := factories.User.Create(client.Context(), func(u *models.User) { u.Role = role })
	if err != nil {
		t.Fatal(err)
	}

	return user
}

func study(t *testing.T, client *laraveltest.Client, consent, deidentified bool) models.Study {
	t.Helper()

	s := models.Study{
		SubjectCode:      "PSG-" + map[bool]string{true: "a", false: "b"}[consent] + map[bool]string{true: "1", false: "2"}[deidentified],
		PatientName:      crypt.NewEncrypted("Jane Doe"),
		PatientCode:      crypt.NewEncrypted("MRN-1"),
		Birthdate:        crypt.NewEncrypted("02-MAY-1951"),
		Sex:              crypt.NewEncrypted("F"),
		RecordedOn:       crypt.NewEncrypted("02.03.02 22.15.00"),
		OriginalFilename: crypt.NewEncrypted("Jane_Doe.edf"),
		RawPath:          "edf/raw/x.edf",
		ResearchConsent:  consent,
		DurationSeconds:  3600,
		Signals:          db.JSON[[]edf.Signal]{V: []edf.Signal{{Label: "EEG C3-M2", SampleRate: 256}}},
	}
	if deidentified {
		s.DeidentifiedPath = new("edf/deidentified/x.edf")
	}
	if err := model.Create(client.Context(), &s); err != nil {
		t.Fatal(err)
	}
	if err := actions.AssignPatient(client.Context(), &s); err != nil {
		t.Fatal(err)
	}

	return s
}

func TestGuestsAreSentToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/studies").AssertRedirectToRoute("login")
}

func TestResearchersOnlySeeConsentedDeidentifiedStudies(t *testing.T) {
	client := tests.New(t)
	researcher := userWithRole(t, client, models.Researcher)
	ready := study(t, client, true, true)
	noConsent := study(t, client, false, true)
	notDeidentified := study(t, client, true, false)

	client.ActingAs(&researcher).Get("/studies").
		AssertOK().
		AssertProp("studies.0.subject_code", ready.SubjectCode).
		AssertPropMissing("studies.1").
		AssertPropMissing("studies.0.patient_name")

	client.ActingAs(&researcher).Get("/studies/"+itoa(ready.ID)).
		AssertOK().
		AssertPropMissing("identity").
		AssertProp("viewingSource", false)

	client.ActingAs(&researcher).Get("/studies/" + itoa(noConsent.ID)).AssertNotFound()
	client.ActingAs(&researcher).Get("/studies/" + itoa(notDeidentified.ID)).AssertNotFound()
	client.ActingAs(&researcher).Get("/studies/" + itoa(noConsent.ID) + "/signal?channel=0").AssertNotFound()
	client.ActingAs(&researcher).Get("/studies/" + itoa(noConsent.ID) + "/export").AssertNotFound()
}

func TestClinicianSeesIdentityAndTheViewIsAudited(t *testing.T) {
	client := tests.New(t)
	clinician := userWithRole(t, client, models.Clinician)
	s := study(t, client, false, false)

	client.ActingAs(&clinician).Get("/studies").AssertProp("studies.0.patient_name", "Jane Doe")
	client.ActingAs(&clinician).Get("/studies/"+itoa(s.ID)).
		AssertOK().
		AssertProp("identity.name", "Jane Doe").
		AssertProp("canDeidentify", false)

	client.AssertDatabaseHas("audit_logs", db.Values{"user_id": clinician.ID, "study_id": s.ID, "action": "study.view.identified"})
}

func TestPatientNameIsEncryptedAtRest(t *testing.T) {
	client := tests.New(t)
	study(t, client, false, false)

	client.AssertDatabaseMissing("studies", db.Values{"patient_name": "Jane Doe"})
}

func TestOnlyAdminsManageUsersAndReadTheAuditLog(t *testing.T) {
	client := tests.New(t)
	clinician := userWithRole(t, client, models.Clinician)
	admin := userWithRole(t, client, models.Admin)

	client.ActingAs(&clinician).Get("/users").AssertForbidden()
	client.ActingAs(&clinician).Get("/audit").AssertForbidden()
	client.ActingAs(&admin).Get("/users").AssertOK()
	client.ActingAs(&admin).Get("/audit").AssertOK()
}

func TestOnlyAdminsDeidentify(t *testing.T) {
	client := tests.New(t)
	clinician := userWithRole(t, client, models.Clinician)
	s := study(t, client, false, false)

	client.ActingAs(&clinician).Post("/studies/"+itoa(s.ID)+"/deidentification", nil).AssertForbidden()
}
