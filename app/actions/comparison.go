package actions

import (
	"cmp"
	"context"
	"math"
	"slices"

	"go.laravel.com/model"

	"app/models"
)

// obesityBMI is the thesis exclusion limit (docs/thesis, exclusion 2).
const obesityBMI = 30

type Grouping struct {
	Key    string  `json:"key"`
	Label  string  `json:"label"`
	Groups []Group `json:"-"`

	of func(s *Subject) string
}

type Group struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	N     int    `json:"n"`
}

// unknownGroup holds patients whose study lacks the value the grouping needs.
const unknownGroup = "unknown"

var Groupings = []Grouping{
	{"phenotype", "Sleepiness group (MSLT)", []Group{{Key: "sleepy_osa", Label: "Sleepy OSA"}, {Key: "non_sleepy_osa", Label: "Non-sleepy OSA"}},
		func(s *Subject) string {
			if s.MSLT.Group == nil {
				return ""
			}
			return *s.MSLT.Group
		}},
	{"severity", "OSA severity (AHI)", []Group{{Key: "normal", Label: "Normal"}, {Key: "mild", Label: "Mild"}, {Key: "moderate", Label: "Moderate"}, {Key: "severe", Label: "Severe"}},
		func(s *Subject) string { return s.Text("respiratory.severity") }},
	{"sex", "Sex", []Group{{Key: "F", Label: "Female"}, {Key: "M", Label: "Male"}},
		func(s *Subject) string { return s.Study.Sex.Value }},
	{"bmi", "BMI", []Group{{Key: "lte_30", Label: "BMI 30 or less"}, {Key: "gt_30", Label: "BMI above 30"}},
		func(s *Subject) string {
			bmi, ok := s.Study.BMI()
			if !ok {
				return ""
			}
			if bmi > obesityBMI {
				return "gt_30"
			}
			return "lte_30"
		}},
	{"none", "Everyone together", []Group{{Key: "all", Label: "All patients"}}, func(*Subject) string { return "all" }},
}

type Stats struct {
	N      int      `json:"n"`
	Mean   *float64 `json:"mean"`
	SD     *float64 `json:"sd"`
	Median *float64 `json:"median"`
	Q1     *float64 `json:"q1"`
	Q3     *float64 `json:"q3"`
}

type ComparedPatient struct {
	PatientID int64               `json:"patient_id"`
	Code      string              `json:"code"`
	StudyID   int64               `json:"study_id"`
	Group     string              `json:"group"`
	Values    map[string]*float64 `json:"values"`
}

type LeftOut struct {
	PatientID int64  `json:"patient_id"`
	Code      string `json:"code"`
	Reason    string `json:"reason"`
}

type Comparison struct {
	Groups   []Group            `json:"groups"`
	Stats    map[string][]Stats `json:"stats"`
	Patients []ComparedPatient  `json:"patients"`
	LeftOut  []LeftOut          `json:"left_out"`
}

// Compare puts every patient in once, by their first diagnostic night: repeat nights of one person are not
// independent, and a titration or split night measures treatment. Stats holds one entry per group for each metric.
func Compare(ctx context.Context, user *models.User, by Grouping) (*Comparison, error) {
	subjects, err := cohort(ctx, user)
	if err != nil {
		return nil, err
	}

	groups, groupOf := by.assign(subjects)
	out := &Comparison{Groups: groups, Stats: map[string][]Stats{}, Patients: []ComparedPatient{}, LeftOut: []LeftOut{}}
	for i := range subjects {
		out.Patients = append(out.Patients, ComparedPatient{
			PatientID: *subjects[i].Study.PatientID, Code: subjects[i].patient, StudyID: subjects[i].Study.ID,
			Group: groups[groupOf[i]].Key, Values: map[string]*float64{},
		})
	}

	for _, m := range Metrics {
		values := make([][]float64, len(out.Groups))
		for i := range subjects {
			v := m.Number(&subjects[i])
			out.Patients[i].Values[m.Name] = v
			if v != nil {
				values[groupOf[i]] = append(values[groupOf[i]], *v)
			}
		}
		for _, v := range values {
			out.Stats[m.Name] = append(out.Stats[m.Name], Summarize(v))
		}
	}

	if user.SeesIdentity() {
		out.LeftOut, err = leftOut(ctx, out.Patients)
	}

	return out, err
}

// cohort is the comparison's one row per patient.
func cohort(ctx context.Context, user *models.User) ([]Subject, error) {
	studies, err := ResearchStudies(ctx, user)
	if err != nil {
		return nil, err
	}

	return Subjects(ctx, baselineNights(studies))
}

// assign counts the subjects into the grouping's groups and gives each subject's index in them.
func (by Grouping) assign(subjects []Subject) ([]Group, []int) {
	groups := slices.Clone(by.Groups)
	groupOf := make([]int, len(subjects))
	for i := range subjects {
		key := by.of(&subjects[i])
		g := slices.IndexFunc(groups, func(g Group) bool { return g.Key == key })
		if g < 0 {
			if g = slices.IndexFunc(groups, func(g Group) bool { return g.Key == unknownGroup }); g < 0 {
				groups = append(groups, Group{Key: unknownGroup, Label: "Not recorded"})
				g = len(groups) - 1
			}
		}
		groups[g].N++
		groupOf[i] = g
	}

	return groups, groupOf
}

func baselineNights(studies []models.Study) []models.Study {
	first := map[int64]models.Study{}
	for _, s := range studies {
		if s.StudyType != "diagnostic" || s.PatientID == nil {
			continue
		}
		if kept, ok := first[*s.PatientID]; !ok || ByRecordingStart(s, kept) < 0 {
			first[*s.PatientID] = s
		}
	}
	out := make([]models.Study, 0, len(first))
	for _, s := range first {
		out = append(out, s)
	}
	slices.SortFunc(out, func(a, b models.Study) int { return cmp.Compare(*a.PatientID, *b.PatientID) })

	return out
}

// ByRecordingStart orders studies by recording date, those without one last.
func ByRecordingStart(a, b models.Study) int {
	at, okA := a.RecordingStart()
	bt, okB := b.RecordingStart()
	switch {
	case okA && !okB:
		return -1
	case !okA && okB:
		return 1
	}

	return cmp.Or(at.Compare(bt), cmp.Compare(a.ID, b.ID))
}

func leftOut(ctx context.Context, included []ComparedPatient) ([]LeftOut, error) {
	patients, err := model.Query[models.Patient]().With("studies").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	out := []LeftOut{}
	for _, p := range patients {
		if slices.ContainsFunc(included, func(c ComparedPatient) bool { return c.PatientID == p.ID }) {
			continue
		}
		reason := "no diagnostic overnight study"
		for _, s := range p.Studies {
			if s.StudyType != "diagnostic" {
				continue
			}
			if s.ResearchConsent {
				reason = "not analysed yet"
				break
			}
			reason = "no research consent"
		}
		out = append(out, LeftOut{PatientID: p.ID, Code: p.Code, Reason: reason})
	}

	return out, nil
}

// Summarize gives sample SD and quartiles by linear interpolation, as NumPy and R do by default.
func Summarize(values []float64) Stats {
	out := Stats{N: len(values)}
	if len(values) == 0 {
		return out
	}

	sorted := slices.Sorted(slices.Values(values))
	sum := 0.0
	for _, v := range sorted {
		sum += v
	}
	mean := sum / float64(len(sorted))
	out.Mean = &mean
	if len(sorted) > 1 {
		squares := 0.0
		for _, v := range sorted {
			squares += (v - mean) * (v - mean)
		}
		out.SD = new(math.Sqrt(squares / float64(len(sorted)-1)))
	}

	quantile := func(q float64) *float64 {
		at := q * float64(len(sorted)-1)
		low := int(at)
		high := min(low+1, len(sorted)-1)
		return new(sorted[low] + (at-float64(low))*(sorted[high]-sorted[low]))
	}
	out.Median, out.Q1, out.Q3 = quantile(0.5), quantile(0.25), quantile(0.75)

	return out
}
