package studypatients

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Form names the patient the recording belongs to; null opens a new profile for it.
type Form struct {
	PatientID *int64 `json:"patient_id"`
}

func Update(r *web.Request) *web.Response {
	study, err := model.FromRoute[models.Study](r, "study")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditStudy(&study)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if form.PatientID == nil {
		err = actions.CreatePatient(r, &study)
	} else {
		exists, findErr := model.Query[models.Patient]().WhereEq("id", *form.PatientID).Exists(r)
		if findErr != nil {
			return web.Fail(findErr)
		}
		if !exists {
			return web.Invalid("patient_id", "Pick an existing patient.")
		}
		err = actions.MoveStudy(r, &study, *form.PatientID)
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "study.patient.changed", &study); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Recording moved. This is the profile it belongs to now.")

	return web.Redirect("/patients/" + strconv.FormatInt(*study.PatientID, 10))
}
