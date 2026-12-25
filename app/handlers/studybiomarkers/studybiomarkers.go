package studybiomarkers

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

type Form models.Biomarkers

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CollectedOn, rule.DateFormat("2006-01-02")),
		rule.Field(&f.IL6, rule.Min(0)),
		rule.Field(&f.IL8, rule.Min(0)),
		rule.Field(&f.TNFAlpha, rule.Min(0)),
		rule.Field(&f.FastingGlucose, rule.Min(0)),
		rule.Field(&f.TotalCholesterol, rule.Min(0)),
		rule.Field(&f.Triglycerides, rule.Min(0)),
		rule.Field(&f.HDL, rule.Min(0)),
		rule.Field(&f.LDL, rule.Min(0)),
		rule.Field(&f.VLDL, rule.Min(0)),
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

	values := db.Values{"biomarkers": db.JSON[models.Biomarkers]{V: models.Biomarkers(form)}}
	if err := model.Update(r, &study, values); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "study.biomarkers.updated", &study); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Blood results saved.")

	return web.Back()
}
