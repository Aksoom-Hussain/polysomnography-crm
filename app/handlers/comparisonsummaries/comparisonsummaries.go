package comparisonsummaries

import (
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
)

type Form struct {
	GroupBy string `json:"group_by"`
}

func (f *Form) Rules() validation.Rules {
	keys := make([]string, len(actions.Groupings))
	for i, g := range actions.Groupings {
		keys[i] = g.Key
	}

	return validation.For(f, rule.Field(&f.GroupBy, rule.Required, rule.In(keys...)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	grouping := actions.Groupings[slices.IndexFunc(actions.Groupings, func(g actions.Grouping) bool { return g.Key == form.GroupBy })]
	comparison, err := actions.Compare(r, user, grouping)
	if err != nil {
		return web.Fail(err)
	}
	facts := actions.ComparisonFacts(comparison, grouping)
	if facts == nil {
		return web.Invalid("summary", "Two groups with at least two patients each are needed.")
	}

	summary, err := actions.StartSummary(r, user, actions.SummarySubject{GroupBy: &grouping.Key, Scope: models.SummaryScope(user)}, facts)
	if err != nil {
		return web.Fail(err)
	}
	if summary != nil {
		if _, err := queue.Dispatch(r, jobs.WriteSummary{SummaryID: summary.ID}); err != nil {
			return web.Fail(err)
		}
		if err := actions.Audit(r, "comparison.summary.requested", nil); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "The local model is writing. This takes up to a minute.")

	return web.Back()
}
