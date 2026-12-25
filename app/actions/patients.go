package actions

import (
	"context"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const patientLock = 7265001

// AssignPatient files a study under the patient its EDF header names, creating the profile on first sight.
// ponytail: decrypts every patient to match; add a keyed hash column if they reach the thousands.
func AssignPatient(ctx context.Context, study *models.Study) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		// Two imports of a new patient at once would otherwise each create a profile.
		if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(?)", patientLock); err != nil {
			return err
		}
		patients, err := model.Query[models.Patient]().OrderBy("id").Get(ctx)
		if err != nil {
			return err
		}
		for i := range patients {
			if patients[i].Matches(study) {
				if err := fillIdentity(ctx, &patients[i], study); err != nil {
					return err
				}
				return MoveStudy(ctx, study, patients[i].ID)
			}
		}

		return CreatePatient(ctx, study)
	})
}

// CreatePatient opens a new profile from the study's header and files the study under it.
func CreatePatient(ctx context.Context, study *models.Study) error {
	code, err := randomCode("PT-")
	if err != nil {
		return err
	}
	patient := models.Patient{
		Code:         code,
		Name:         study.PatientName,
		HospitalCode: study.PatientCode,
		Birthdate:    study.Birthdate,
		Sex:          study.Sex,
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &patient); err != nil {
			return err
		}
		return MoveStudy(ctx, study, patient.ID)
	})
}

// MoveStudy files a study under another patient, drops overnight links that would now cross patients, and removes
// the old profile once it has no recordings left.
func MoveStudy(ctx context.Context, study *models.Study, patientID int64) error {
	if study.PatientID != nil && *study.PatientID == patientID {
		return nil
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		previous := study.PatientID
		values := db.Values{"patient_id": patientID}
		if previous != nil {
			values["overnight_study_id"] = nil
			if _, err := db.Exec(ctx, "update studies set overnight_study_id = null where overnight_study_id = ?", study.ID); err != nil {
				return err
			}
		}
		if err := model.Update(ctx, study, values); err != nil {
			return err
		}
		if previous == nil {
			return nil
		}
		_, err := db.Exec(ctx, "delete from patients where id = ? and not exists (select 1 from studies where patient_id = ?)", *previous, *previous)

		return err
	})
}

// fillIdentity completes a profile whose first recording had blank header fields.
func fillIdentity(ctx context.Context, patient *models.Patient, study *models.Study) error {
	values := db.Values{}
	fill := func(column string, have, found crypt.Encrypted[string]) {
		if have.Value == "" && found.Value != "" {
			values[column] = found
		}
	}
	fill("name", patient.Name, study.PatientName)
	fill("hospital_code", patient.HospitalCode, study.PatientCode)
	fill("birthdate", patient.Birthdate, study.Birthdate)
	fill("sex", patient.Sex, study.Sex)
	if len(values) == 0 {
		return nil
	}

	return model.Update(ctx, patient, values)
}

// linkDaytimeTest follows the thesis schedule (docs/thesis): a recording started in the day within 24 h of the
// patient's overnight PSG is its MSLT. It looks both ways, so files may be imported in any order.
func linkDaytimeTest(ctx context.Context, study *models.Study) error {
	siblings, err := model.Query[models.Study]().
		WhereEq("patient_id", study.PatientID).
		WhereNe("id", study.ID).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}
	for i := range siblings {
		night, day := &siblings[i], study
		if !startsInDaytime(study) {
			night, day = study, &siblings[i]
		}
		if !isMorningAfter(night, day) {
			continue
		}
		if err := model.Update(ctx, day, db.Values{"study_type": "mslt", "overnight_study_id": night.ID}); err != nil {
			return err
		}
		if day == study {
			return nil
		}
	}

	return nil
}

func isMorningAfter(night, day *models.Study) bool {
	from, ok := night.RecordingStart()
	to, ok2 := day.RecordingStart()

	return ok && ok2 && !night.IsNapStudy() && !startsInDaytime(night) &&
		day.StudyType == "diagnostic" && day.OvernightStudyID == nil && startsInDaytime(day) &&
		to.After(from) && to.Sub(from) <= 24*time.Hour
}

func startsInDaytime(s *models.Study) bool {
	start, ok := s.RecordingStart()

	return ok && start.Hour() >= 6 && start.Hour() < 18
}
