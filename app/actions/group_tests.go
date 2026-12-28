package actions

import (
	"context"
	"encoding/json"
	"log/slog"
	"slices"
	"time"
)

const (
	// minTestGroup and minTestPairs are the limits analysis/group_tests.py applies.
	minTestGroup = 3
	minTestPairs = 5
)

// sleepinessMeasures are correlated with every other measure (docs/thesis, statistics).
var sleepinessMeasures = []string{"mslt_msl_min", "ess_total"}

// GroupTests are the protocol's tests on a comparison. Results stay as group_tests.py printed them.
type GroupTests struct {
	Measures     map[string]json.RawMessage            `json:"measures"`
	Correlations map[string]map[string]json.RawMessage `json:"correlations"`
	// Groups are the keys the group indexes in Measures refer to.
	Groups []string `json:"groups"`
	Failed bool     `json:"failed"`
}

// RunGroupTests tests each measure between the groups. Patients without a group are left out, and so are measures
// that define the groups. A failure is reported on the page instead of taking the comparison down with it.
func RunGroupTests(ctx context.Context, c *Comparison, by Grouping) (GroupTests, error) {
	out := GroupTests{Measures: map[string]json.RawMessage{}, Correlations: map[string]map[string]json.RawMessage{}, Groups: []string{}}
	for _, g := range c.Groups {
		if g.Key != unknownGroup {
			out.Groups = append(out.Groups, g.Key)
		}
	}

	input := struct {
		Measures   map[string][][]float64 `json:"measures"`
		Sleepiness map[string][]*float64  `json:"sleepiness"`
		Values     map[string][]*float64  `json:"values"`
	}{map[string][][]float64{}, map[string][]*float64{}, map[string][]*float64{}}
	for _, m := range Metrics {
		groups := make([][]float64, len(out.Groups))
		all := make([]*float64, len(c.Patients))
		for i, p := range c.Patients {
			all[i] = p.Values[m.Name]
			if g := slices.Index(out.Groups, p.Group); g >= 0 && all[i] != nil {
				groups[g] = append(groups[g], *all[i])
			}
		}
		large := 0
		for i := range groups {
			if groups[i] == nil {
				groups[i] = []float64{}
			}
			if len(groups[i]) >= minTestGroup {
				large++
			}
		}
		if large > 1 && !slices.Contains(definesGroups[by.Key], m.Name) {
			input.Measures[m.Name] = groups
		}
		if slices.Contains(sleepinessMeasures, m.Name) {
			input.Sleepiness[m.Name] = all
		}
		input.Values[m.Name] = all
	}
	if len(input.Measures) == 0 && len(c.Patients) < minTestPairs {
		return out, nil
	}

	sent, err := json.Marshal(input)
	if err != nil {
		return out, err
	}
	printed, err := runPython(ctx, time.Minute, "group_tests.py", string(sent))
	if err == nil {
		err = json.Unmarshal(printed, &out)
	}
	if err != nil {
		slog.ErrorContext(ctx, "group tests failed", "error", err)
		out.Failed = true
	}

	return out, nil
}
