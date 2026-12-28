package comparisons

import (
	"context"
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Query struct {
	GroupBy string `json:"group_by"`
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[Query]()
	if err != nil {
		return web.Fail(err)
	}
	i := max(0, slices.IndexFunc(actions.Groupings, func(g actions.Grouping) bool { return g.Key == query.GroupBy }))
	grouping := actions.Groupings[i]

	user := models.CurrentUser(r)
	comparison, err := actions.Compare(r, user, grouping)
	if err != nil {
		return web.Fail(err)
	}
	facts := actions.ComparisonFacts(comparison, grouping)
	summary, err := actions.CurrentSummary(r, actions.SummarySubject{GroupBy: &grouping.Key, Scope: models.SummaryScope(user)}, facts)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Comparison/Index", inertia.Props{
		"groupBy":   grouping.Key,
		"groupings": actions.Groupings,
		"metrics":   actions.Metrics,
		// Runs only when patients' values are sent, so the page's second request for the tests is not logged again.
		"comparison": func(context.Context) (*actions.Comparison, error) {
			return comparison, actions.Audit(r, "comparison.view", nil)
		},
		"summary":      summary,
		"canSummarize": facts != nil,
		"tests": inertia.Defer(func(ctx context.Context) (actions.GroupTests, error) {
			return actions.RunGroupTests(ctx, comparison, grouping)
		}),
	})
}
