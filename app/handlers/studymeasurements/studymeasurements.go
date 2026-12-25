package studymeasurements

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Form struct {
	HeightCm *float64 `json:"height_cm"`
	WeightKg *float64 `json:"weight_kg"`
	NeckCm   *float64 `json:"neck_cm"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.HeightCm, rule.Between(30, 250)),
		rule.Field(&f.WeightKg, rule.Between(1, 400)),
		rule.Field(&f.NeckCm, rule.Between(15, 80)),
	)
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

	if err := model.Update(r, &study, db.Values{
		"height_cm": form.HeightCm, "weight_kg": form.WeightKg, "neck_cm": form.NeckCm,
	}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "study.measurements.updated", &study); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Measurements saved.")

	return web.Back()
}
