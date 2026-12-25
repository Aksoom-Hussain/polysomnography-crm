package msltnaps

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
	Nap             int      `json:"nap"`
	NoSleep         bool     `json:"no_sleep"`
	LightsOut       *string  `json:"lights_out"`
	LightsOn        *string  `json:"lights_on"`
	SleepLatencyMin *float64 `json:"sleep_latency_min"`
	REMLatencyMin   *float64 `json:"rem_latency_min"`
	TSTMin          *float64 `json:"tst_min"`
	N1Min           *float64 `json:"n1_min"`
	N2Min           *float64 `json:"n2_min"`
	N3Min           *float64 `json:"n3_min"`
	REMMin          *float64 `json:"rem_min"`
}

// A nap lasts at most 20 min without sleep, or until 15 min after sleep onset: 35 min in all.
func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nap, rule.Required, rule.Between(1, models.MSLTNaps)),
		rule.Field(&f.LightsOut, rule.DateFormat("15:04")),
		rule.Field(&f.LightsOn, rule.DateFormat("15:04")),
		rule.Field(&f.SleepLatencyMin,
			rule.When(!f.NoSleep, rule.Required, rule.Between(0, models.MSLTNoSleepMinutes)),
			rule.When(f.NoSleep, rule.Prohibited),
		),
		rule.Field(&f.REMLatencyMin, rule.When(f.NoSleep, rule.Prohibited), rule.Between(0, 15)),
		rule.Field(&f.TSTMin, rule.Between(0, 35)),
		rule.Field(&f.N1Min, rule.Between(0, 35)),
		rule.Field(&f.N2Min, rule.Between(0, 35)),
		rule.Field(&f.N3Min, rule.Between(0, 35)),
		rule.Field(&f.REMMin, rule.Between(0, 35)),
	)
}

// Store records a nap; entering the same nap again replaces it.
func Store(r *web.Request) *web.Response {
	study, err := authorized(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	_, _, err = model.UpdateOrCreate[models.MSLTNap](r,
		db.Values{"study_id": study.ID, "nap": form.Nap},
		db.Values{
			"entered_by":        models.CurrentUser(r).ID,
			"lights_out":        form.LightsOut,
			"lights_on":         form.LightsOn,
			"sleep_latency_min": form.SleepLatencyMin,
			"rem_latency_min":   form.REMLatencyMin,
			"tst_min":           form.TSTMin,
			"n1_min":            form.N1Min,
			"n2_min":            form.N2Min,
			"n3_min":            form.N3Min,
			"rem_min":           form.REMMin,
		},
	)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "study.mslt.nap.saved", &study); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "MSLT nap saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	study, err := authorized(r)
	if err != nil {
		return web.Fail(err)
	}
	nap, err := model.Query[models.MSLTNap]().WhereEq("study_id", study.ID).FromRouteBy(r, "nap", "nap")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &nap); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "study.mslt.nap.deleted", &study); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "MSLT nap removed.")

	return web.Back()
}

func authorized(r *web.Request) (models.Study, error) {
	study, err := model.FromRoute[models.Study](r, "study")
	if err != nil {
		return study, err
	}

	return study, auth.Authorize(r, models.EditStudy(&study))
}
