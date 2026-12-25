package actions

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"app/models"
)

const (
	// minPSGSleepMinutes is the sleep the protocol wants before an MSLT (docs/thesis, visit schedule).
	minPSGSleepMinutes = 360
	maxSummaryNights   = 4
	// minSummaryGroup is the smallest group with a spread to compare.
	minSummaryGroup       = 2
	maxComparisonMeasures = 6
)

// summaryMetrics are the thesis endpoints and covariates given to the model, by column name.
var summaryMetrics = []string{
	"mslt_msl_min", "soremp_count", "ess_total", "fss_total", "stop_bang_total", "bmi",
	"tst_min", "se_pct", "waso_min", "n3_pct", "rem_pct", "arousal_index",
	"ahi", "odi3", "spo2_min", "plmi",
	"spindle_density_N2", "sw_density_N3", "sw_slope_uv_s_N3", "delta_power_rel_N3", "swa_drop_pct",
	"blood_il6", "blood_il8", "blood_tnf_alpha", "blood_fasting_glucose",
}

// definesGroups are measures that differ between the groups by definition, so the difference says nothing.
var definesGroups = map[string][]string{
	"phenotype": {"mslt_msl_min"},
	"severity":  {"ahi"},
	"bmi":       {"bmi"},
}

var nightTypes = map[string]string{
	"diagnostic": "diagnostic PSG", "titration": "PAP titration", "split_night": "split night", "hsat": "home sleep apnea test",
}

func summaryColumns() []Column {
	out := make([]Column, 0, len(summaryMetrics))
	for _, name := range summaryMetrics {
		if i := slices.IndexFunc(Metrics, func(c Column) bool { return c.Name == name }); i >= 0 {
			out = append(out, Metrics[i])
		}
	}

	return out
}

// summaryLabel adds the sleep stage where the page shows it as a heading.
func summaryLabel(c Column) string {
	if _, stage, ok := strings.Cut(c.Category, ", "); ok {
		return c.Label + ", " + stage
	}

	return c.Label
}

// PatientFacts is nil until a night has been analysed.
func PatientFacts(nights []Subject) *models.SummaryFacts {
	facts := &models.SummaryFacts{Columns: []models.SummaryColumn{}, Measures: []models.SummaryMeasure{}, Notes: []string{}}
	analysed := []*Subject{}
	for i := range nights {
		if nights[i].Study.Analysis != nil {
			analysed = append(analysed, &nights[i])
		}
	}
	if len(analysed) == 0 {
		return nil
	}
	if skipped := len(nights) - len(analysed); skipped > 0 {
		facts.Notes = append(facts.Notes, plural(skipped, "overnight study is", "overnight studies are")+" not analysed and left out.")
	}
	if len(analysed) > maxSummaryNights {
		facts.Notes = append(facts.Notes, fmt.Sprintf("Only the first %d nights are used.", maxSummaryNights))
		analysed = analysed[:maxSummaryNights]
	}

	facts.Person = person(&analysed[0].Study)
	for i, s := range analysed {
		label := fmt.Sprintf("Night %d", i+1)
		facts.Columns = append(facts.Columns, models.SummaryColumn{Label: label, Detail: nightTypes[s.Study.StudyType], Flags: nightFlags(s)})
		if s.Study.StudyType == "diagnostic" {
			if missing := missingRecords(s); len(missing) > 0 {
				facts.Notes = append(facts.Notes, label+" has no "+strings.Join(missing, ", ")+".")
			}
		}
	}
	for _, c := range summaryColumns() {
		m := models.SummaryMeasure{Label: summaryLabel(c), Unit: c.Unit, Medians: []float64{}}
		found := false
		for _, s := range analysed {
			v := c.Number(s)
			found = found || v != nil
			m.Values = append(m.Values, figure(v))
		}
		if found {
			facts.Measures = append(facts.Measures, m)
		}
	}

	return facts
}

func person(s *models.Study) string {
	var out []string
	if age, ok := s.AgeAtStudy(); ok {
		out = append(out, fmt.Sprintf("age %d years", int(age)))
	}
	if sex, ok := map[string]string{"F": "female", "M": "male"}[s.Sex.Value]; ok {
		out = append(out, sex)
	}

	return strings.Join(out, ", ")
}

func nightFlags(s *Subject) []models.SummaryFlag {
	flags := []models.SummaryFlag{}
	add := func(text string, topics ...string) {
		flags = append(flags, models.SummaryFlag{Text: text, Topics: topics})
	}
	switch severity := s.Text("respiratory.severity"); severity {
	case "":
	case "normal":
		add("The AHI is in the normal range", "ahi")
	default:
		add("The AHI puts the OSA severity at "+severity, "ahi", "severity", "osa", "apnea")
	}
	if s.MSLT.Group != nil {
		group := map[string]string{"sleepy_osa": "sleepy", "non_sleepy_osa": "non-sleepy"}[*s.MSLT.Group]
		add("The MSLT puts the patient in the "+group+" OSA group", "mslt", "sleepy", "non-sleepy")
		if group == "sleepy" && s.MSLT.SOREMPs >= 2 {
			add("There are 2 or more SOREMPs with a mean sleep latency of 8 min or less, which the protocol leaves open", "soremps")
		}
	}
	if bmi, ok := s.Study.BMI(); ok && bmi > obesityBMI {
		add(fmt.Sprintf("BMI is above %d, the thesis limit", obesityBMI), "bmi")
	}
	if tst, ok := lookup(s.analysis, "stats.TST").(float64); ok && tst < minPSGSleepMinutes && s.Study.StudyType == "diagnostic" {
		add(fmt.Sprintf("Total sleep time is under %d min, the minimum before an MSLT", minPSGSleepMinutes), "total sleep time")
	}

	return flags
}

func missingRecords(s *Subject) []string {
	var out []string
	if s.MSLT.Naps < models.MSLTNaps {
		out = append(out, "complete MSLT")
	}
	for _, q := range [][2]string{{"ess", "ESS"}, {"fss", "FSS"}, {"stop_bang", "STOP-Bang"}} {
		if _, ok := s.totals[q[0]]; !ok {
			out = append(out, q[1])
		}
	}
	if _, ok := s.Study.BMI(); !ok {
		out = append(out, "height and weight")
	}
	if !hasBlood(s) {
		out = append(out, "blood results")
	}

	return out
}

// ComparisonFacts picks the measures that differ most and leaves their values to the page. It is nil unless two
// groups have two patients each.
func ComparisonFacts(c *Comparison, by Grouping) *models.SummaryFacts {
	facts := &models.SummaryFacts{Columns: []models.SummaryColumn{}, Measures: []models.SummaryMeasure{}, Notes: []string{}}
	groups := []int{}
	for i, g := range c.Groups {
		switch {
		case g.Key == unknownGroup:
			facts.Notes = append(facts.Notes, plural(g.N, "patient has", "patients have")+" no group and "+map[bool]string{true: "is", false: "are"}[g.N == 1]+" left out.")
		case g.N >= minSummaryGroup:
			groups = append(groups, i)
			facts.Columns = append(facts.Columns, models.SummaryColumn{Label: g.Label, Detail: plural(g.N, "patient", "patients"), Flags: []models.SummaryFlag{}})
		case g.N > 0:
			facts.Notes = append(facts.Notes, g.Label+" has only 1 patient and is left out.")
		}
	}
	if len(groups) < 2 {
		return nil
	}

	type ranked struct {
		measure models.SummaryMeasure
		note    string
		spread  float64
	}
	var found []ranked
	for _, col := range summaryColumns() {
		if slices.Contains(definesGroups[by.Key], col.Name) {
			continue
		}
		r := ranked{measure: models.SummaryMeasure{Label: summaryLabel(col), Unit: col.Unit}}
		stats := make([]Stats, len(groups))
		usable := true
		var partial []string
		for k, g := range groups {
			s := c.Stats[col.Name][g]
			stats[k] = s
			if s.N < minSummaryGroup {
				usable = false
				break
			}
			r.measure.Values = append(r.measure.Values, fmt.Sprintf("%s (%s to %s)", figure(s.Median), figure(s.Q1), figure(s.Q3)))
			r.measure.Medians = append(r.measure.Medians, *s.Median)
			if s.N < c.Groups[g].N {
				partial = append(partial, fmt.Sprintf("%d of %d in %s", s.N, c.Groups[g].N, c.Groups[g].Label))
			}
		}
		if !usable || slices.Max(r.measure.Medians) == slices.Min(r.measure.Medians) {
			continue
		}
		if len(partial) > 0 {
			r.note = r.measure.Label + " is recorded for " + strings.Join(partial, " and ") + "."
		}
		r.spread = standardisedSpread(stats)
		found = append(found, r)
	}
	if len(found) == 0 {
		return nil
	}
	slices.SortStableFunc(found, func(a, b ranked) int { return cmp.Compare(b.spread, a.spread) })
	for _, r := range found[:min(len(found), maxComparisonMeasures)] {
		facts.Measures = append(facts.Measures, r.measure)
		if r.note != "" {
			facts.Notes = append(facts.Notes, r.note)
		}
	}

	return facts
}

// standardisedSpread is the gap between the furthest group means over the pooled SD (Cohen's d for two groups). It
// only orders the measures; it is not a test and is never shown.
func standardisedSpread(stats []Stats) float64 {
	low, high, squares, df := math.Inf(1), math.Inf(-1), 0.0, 0
	for _, s := range stats {
		low, high = min(low, *s.Mean), max(high, *s.Mean)
		squares += *s.SD * *s.SD * float64(s.N-1)
		df += s.N - 1
	}
	if squares == 0 {
		return math.MaxFloat64
	}

	return (high - low) / math.Sqrt(squares/float64(df))
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}

	return fmt.Sprintf("%d %s", n, many)
}

// figure rounds like the pages do (figure in types.ts).
func figure(v *float64) string {
	if v == nil {
		return "—"
	}
	places := 1
	switch size := math.Abs(*v); {
	case size < 1:
		places = 3
	case size < 100:
		places = 2
	}
	scale := math.Pow(10, float64(places))

	return strconv.FormatFloat(math.Round(*v*scale)/scale, 'f', -1, 64)
}
