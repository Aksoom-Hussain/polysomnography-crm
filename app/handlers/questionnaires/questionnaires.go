package questionnaires

import (
	"maps"
	"slices"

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
	Instrument     string `json:"instrument"`
	Language       string `json:"language"`
	AdministeredOn string `json:"administered_on"`
	Items          []*int `json:"items"`
}

func (f *Form) Rules() validation.Rules {
	spec, ok := models.Instruments[f.Instrument]
	return validation.For(f,
		rule.Field(&f.Instrument, rule.Required, rule.In(slices.Sorted(maps.Keys(models.Instruments))...)),
		rule.Field(&f.Language, rule.Required, rule.In(models.InstrumentLanguages...)),
		rule.Field(&f.AdministeredOn, rule.Required, rule.DateFormat("2006-01-02")),
		rule.Field(&f.Items, rule.When(ok,
			rule.Required,
			rule.Size(spec.Items),
			rule.Each(rule.Required, rule.Between(spec.Min, spec.Max)),
		)),
	)
}

// Store records one form per instrument per study; entering it again replaces the earlier entry.
func Store(r *web.Request) *web.Response {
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

	items, total := make([]int, len(form.Items)), 0
	for i, v := range form.Items {
		items[i] = *v
		total += *v
	}
	_, _, err = model.UpdateOrCreate[models.Questionnaire](r,
		db.Values{"study_id": study.ID, "instrument": form.Instrument},
		db.Values{
			"entered_by":      models.CurrentUser(r).ID,
			"language":        form.Language,
			"administered_on": form.AdministeredOn,
			"items":           db.NewJSON(items),
			"total":           total,
		},
	)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "study.questionnaire."+form.Instrument, &study); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Questionnaire scores saved.")

	return web.Back()
}
