package actions

import (
	"cmp"
	"context"
	"slices"

	"go.laravel.com/model"

	"app/models"
)

// thesisGroupTarget is the planned size of each group (docs/thesis, 15 sleepy and 15 non-sleepy).
const thesisGroupTarget = 15

// attentionLimit keeps the to-do list to one screen; AttentionTotal still counts everything.
const attentionLimit = 8

// Dashboard holds counts and pseudonyms only, no identity, so it is safe on a shared screen.
type Dashboard struct {
	Patients   int            `json:"patients"`
	Recordings int            `json:"recordings"`
	Overnight  int            `json:"overnight"`
	Analysed   int            `json:"analysed"`
	Pending    int            `json:"pending"`
	Released   int            `json:"released"`
	StudyTypes map[string]int `json:"study_types"`

	// Cohort is the comparison page's: one consented, analysed diagnostic night per patient.
	Cohort      int     `json:"cohort"`
	Phenotypes  []Group `json:"phenotypes"`
	GroupTarget int     `json:"group_target"`
	Severity    []Group `json:"severity"`

	// Completeness counts patients with a diagnostic night, by what is recorded on their first one.
	Completeness   []Group `json:"completeness"`
	CompletenessOf int     `json:"completeness_of"`

	Attention      []AttentionItem `json:"attention"`
	AttentionTotal int             `json:"attention_total"`
	Recent         []RecentStudy   `json:"recent"`
}

type RecentStudy struct {
	models.Study
	Summary *models.Summary `json:"summary"`
}

type AttentionItem struct {
	StudyID     int64    `json:"study_id"`
	SubjectCode string   `json:"subject_code"`
	StudyType   string   `json:"study_type"`
	Failed      bool     `json:"failed"`
	Reasons     []string `json:"reasons"`
}

func BuildDashboard(ctx context.Context, user *models.User) (*Dashboard, error) {
	query := model.Query[models.Study]().OrderByDesc("id")
	if !user.SeesIdentity() {
		query = query.WhereEq("research_consent", true).WhereNotNull("deidentified_path")
	}
	studies, err := query.Get(ctx)
	if err != nil {
		return nil, err
	}

	out := &Dashboard{
		Recordings: len(studies), StudyTypes: map[string]int{}, GroupTarget: thesisGroupTarget,
		Attention: []AttentionItem{}, Recent: []RecentStudy{},
	}
	patients := map[int64]bool{}
	for i := range studies {
		s := &studies[i]
		out.StudyTypes[s.StudyType]++
		if s.PatientID != nil {
			patients[*s.PatientID] = true
		}
		if !s.IsNapStudy() {
			out.Overnight++
		}
		if s.Analysis != nil {
			out.Analysed++
		}
		if isPending(s) {
			out.Pending++
		}
		if s.IsResearchReady() {
			out.Released++
		}
		if len(out.Recent) < 5 {
			out.Recent = append(out.Recent, RecentStudy{Study: *s, Summary: s.Summary()})
		}
		if reasons := openTasks(s); len(reasons) > 0 && user.SeesIdentity() {
			out.Attention = append(out.Attention, AttentionItem{
				StudyID: s.ID, SubjectCode: s.SubjectCode, StudyType: s.StudyType, Failed: hasFailed(s), Reasons: reasons,
			})
		}
	}
	out.Patients = len(patients)

	slices.SortStableFunc(out.Attention, func(a, b AttentionItem) int {
		rank := map[bool]int{true: 0, false: 1}
		return cmp.Compare(rank[a.Failed], rank[b.Failed])
	})
	out.AttentionTotal = len(out.Attention)
	out.Attention = out.Attention[:min(len(out.Attention), attentionLimit)]

	nights, err := Subjects(ctx, baselineNights(studies))
	if err != nil {
		return nil, err
	}
	out.CompletenessOf = len(nights)
	out.Completeness = completeness(nights, user)

	subjects, err := cohort(ctx, user)
	if err != nil {
		return nil, err
	}
	out.Cohort = len(subjects)
	out.Phenotypes, _ = groupingBy("phenotype").assign(subjects)
	out.Severity, _ = groupingBy("severity").assign(subjects)

	return out, nil
}

func groupingBy(key string) Grouping {
	return Groupings[slices.IndexFunc(Groupings, func(g Grouping) bool { return g.Key == key })]
}

func isPending(s *models.Study) bool {
	return s.AnalysisStatus != nil && (*s.AnalysisStatus == "queued" || *s.AnalysisStatus == "running")
}

func hasFailed(s *models.Study) bool {
	return s.AnalysisStatus != nil && *s.AnalysisStatus == "failed"
}

func openTasks(s *models.Study) []string {
	var out []string
	switch {
	case hasFailed(s):
		out = append(out, "Analysis failed")
	case s.Analysis == nil && !isPending(s):
		out = append(out, "Not analysed yet")
	}
	if s.IsNapStudy() && s.OvernightStudyID == nil {
		out = append(out, "Not linked to an overnight study")
	}
	if !s.IsNapStudy() {
		switch {
		case !s.ResearchConsent:
			out = append(out, "No research consent")
		case s.DeidentifiedPath == nil:
			out = append(out, "Waiting for de-identification")
		}
	}

	return out
}

func completeness(nights []Subject, user *models.User) []Group {
	has := func(instrument string) func(*Subject) bool {
		return func(s *Subject) bool { _, ok := s.totals[instrument]; return ok }
	}
	steps := []struct {
		key, label string
		done       func(*Subject) bool
	}{
		{"analysis", "Sleep study analysed", func(s *Subject) bool { return s.Study.Analysis != nil }},
		{"mslt", "MSLT, all 5 naps", func(s *Subject) bool { return s.MSLT.Naps == models.MSLTNaps }},
		{"body", "Height and weight", func(s *Subject) bool { _, ok := s.Study.BMI(); return ok }},
		{"stop_bang", "STOP-Bang", has("stop_bang")},
		{"ess", "Epworth (ESS)", has("ess")},
		{"fss", "Fatigue (FSS)", has("fss")},
		{"blood", "Blood results", func(s *Subject) bool {
			for name, v := range s.blood {
				if name != "collected_on" && v != nil {
					return true
				}
			}
			return false
		}},
		{"consent", "Research consent", func(s *Subject) bool { return s.Study.ResearchConsent }},
		{"deidentified", "De-identified", func(s *Subject) bool { return s.Study.DeidentifiedPath != nil }},
	}
	if !user.SeesIdentity() {
		// Every study a researcher sees is consented and de-identified already.
		steps = steps[:len(steps)-2]
	}

	out := make([]Group, len(steps))
	for i, step := range steps {
		out[i] = Group{Key: step.key, Label: step.label}
		for j := range nights {
			if step.done(&nights[j]) {
				out[i].N++
			}
		}
	}

	return out
}
