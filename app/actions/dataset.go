package actions

import (
	"context"
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/model"

	"app/models"
)

// Subject is one overnight study with its records, keyed by pseudonyms only (docs/thesis, data handling).
type Subject struct {
	Study models.Study
	MSLT  models.MSLTSummary

	patient  string
	analysis map[string]any
	blood    map[string]any
	totals   map[string]int
}

// Column is one value per subject, in the thesis export and on the comparison and profile pages. A column without
// a Category is export-only: text, bookkeeping, or a value that must not be averaged.
type Column struct {
	Name     string `json:"name"`
	Label    string `json:"label"`
	Unit     string `json:"unit"`
	Category string `json:"category"`

	value func(s *Subject) any
}

// Columns follow docs/thesis/thesis-protocol.json endpoints, in export order.
var Columns = buildColumns()

// Metrics are the columns that can be compared across subjects.
var Metrics = metrics()

func metrics() []Column {
	var out []Column
	for _, c := range Columns {
		if c.Category != "" {
			out = append(out, c)
		}
	}

	return out
}

func buildColumns() []Column {
	const (
		person, sleep, breathing = "Patient", "Sleep", "Breathing and movement"
		sleepiness, blood        = "Sleepiness", "Blood results"
	)
	cols := []Column{
		{Name: "subject_code", value: func(s *Subject) any { return s.Study.SubjectCode }},
		{Name: "patient", value: func(s *Subject) any { return s.patient }},
		{Name: "group", value: func(s *Subject) any { return s.MSLT.Group }},
		{Name: "mslt_naps", value: func(s *Subject) any { return s.MSLT.Naps }},
		{"mslt_msl_min", "MSLT mean sleep latency", "min", sleepiness, func(s *Subject) any { return s.MSLT.MeanSleepLatency }},
		{"soremp_count", "SOREMPs", "", sleepiness, func(s *Subject) any {
			if s.MSLT.Naps == 0 {
				return nil
			}
			return s.MSLT.SOREMPs
		}},
		{"age_years", "Age", "y", person, func(s *Subject) any {
			if age, ok := s.Study.AgeAtStudy(); ok {
				return int(age)
			}
			return nil
		}},
		{Name: "sex", value: func(s *Subject) any { return s.Study.Sex.Value }},
		{"height_cm", "Height", "cm", person, func(s *Subject) any { return s.Study.HeightCm }},
		{"weight_kg", "Weight", "kg", person, func(s *Subject) any { return s.Study.WeightKg }},
		{"bmi", "BMI", "kg/m²", person, func(s *Subject) any {
			if bmi, ok := s.Study.BMI(); ok {
				return math.Round(bmi*10) / 10
			}
			return nil
		}},
		{"neck_cm", "Neck", "cm", person, func(s *Subject) any { return s.Study.NeckCm }},
		total("stop_bang", "STOP-Bang total", person),
		total("ess", "ESS total", sleepiness),
		total("fss", "FSS total", sleepiness),
		path("tst_min", "stats.TST", "Total sleep time", "min", sleep),
		path("se_pct", "stats.SE", "Sleep efficiency", "%", sleep),
		path("sleep_latency_min", "stats.SOL", "Sleep latency", "min", sleep),
		path("rem_latency_min", "stats.Lat_REM", "REM latency", "min", sleep),
		path("waso_min", "stats.WASO", "Wake after sleep onset", "min", sleep),
		path("n1_pct", "stats.%N1", "N1", "% TST", sleep),
		path("n2_pct", "stats.%N2", "N2", "% TST", sleep),
		path("n3_pct", "stats.%N3", "N3", "% TST", sleep),
		path("rem_pct", "stats.%REM", "REM", "% TST", sleep),
		path("arousal_index", "arousals.index", "Arousal index", "/h", sleep),
		path("ahi", "respiratory.ahi", "AHI", "/h", breathing),
		path("ahi_4", "respiratory.ahi_4", "AHI 4%", "/h", breathing),
		path("odi3", "spo2.odi3", "ODI 3%", "/h", breathing),
		path("spo2_min", "spo2.min", "SpO₂ nadir", "%", breathing),
		path("t90_pct", "spo2.t90_percent", "Sleep below 90% SpO₂", "% TST", breathing),
		path("hypoxic_burden", "respiratory.hypoxic_burden.value", "Hypoxic burden", "%·min/h", breathing),
		path("plmi", "plm.plmi", "PLM index", "/h", breathing),
	}
	for _, stage := range []string{"N2", "N3"} {
		spindles, waves := "Spindles, "+stage, "Slow waves, "+stage
		sp, sw := "microstructure.spindles.stages."+stage+".", "microstructure.slow_waves.stages."+stage+"."
		slow, fast := "microstructure.spindles.subtypes.slow."+stage+".", "microstructure.spindles.subtypes.fast."+stage+"."
		coupling := "microstructure.coupling.stages." + stage + "."
		cols = append(cols,
			path("spindle_density_"+stage, sp+"density", "Spindle density", "/min", spindles),
			path("spindle_duration_s_"+stage, sp+"duration_s", "Spindle duration", "s", spindles),
			path("spindle_frequency_hz_"+stage, sp+"frequency_hz", "Spindle frequency", "Hz", spindles),
			path("aperiodic_exponent_"+stage, "aperiodic.stages."+stage+".exponent", "1/f exponent", "", waves),
			path("sw_density_"+stage, sw+"density", "Slow-wave density", "/min", waves),
			path("sw_slope_uv_s_"+stage, sw+"slope_uv_s", "Slow-wave slope", "µV/s", waves),
			path("sw_frequency_hz_"+stage, sw+"frequency_hz", "Slow-wave frequency", "Hz", waves),
			path("delta_power_rel_"+stage, "bandpower."+stage+".Delta", "Delta power, relative", "", waves),
			path("delta_power_abs_uv2_"+stage, "spectral.absolute_uv2."+stage+".Delta", "Delta power, absolute", "µV²", waves),
			path("sigma_power_abs_uv2_"+stage, "spectral.absolute_uv2."+stage+".Sigma", "Sigma power, absolute", "µV²", spindles),
			path("slow_spindle_density_"+stage, slow+"density", "Slow spindle density", "/min", spindles),
			path("fast_spindle_density_"+stage, fast+"density", "Fast spindle density", "/min", spindles),
			path("fast_spindle_frequency_hz_"+stage, fast+"frequency_hz", "Fast spindle frequency", "Hz", spindles),
			// Phase is an angle: +179° and -179° average to 0°, the opposite direction. Export only.
			path("so_spindle_phase_deg_"+stage, coupling+"phase_deg", "", "", ""),
			path("so_spindle_consistency_"+stage, coupling+"vector_length", "Slow wave–spindle phase consistency", "", spindles),
			path("so_spindle_ndpac_"+stage, coupling+"ndpac", "Slow wave–spindle coupling (ndPAC)", "", spindles),
		)
	}
	const decline = "Slow-wave decline"
	cols = append(cols,
		path("spindle_channel", "microstructure.spindles.channel", "", "", ""),
		path("sw_channel", "microstructure.slow_waves.channel", "", "", ""),
		path("swa_first_nrem_uv2", "spectral.swa_dissipation.first", "Slow-wave activity, first NREM", "µV²", decline),
		path("swa_last_nrem_uv2", "spectral.swa_dissipation.last", "Slow-wave activity, last NREM", "µV²", decline),
		path("swa_ratio", "spectral.swa_dissipation.ratio", "Slow-wave activity ratio", "", decline),
		path("swa_drop_pct", "spectral.swa_dissipation.drop_pct", "Slow-wave activity drop", "%", decline),
		path("arousal_excluded_nrem_min", "microstructure.excluded_nrem_minutes", "", "", ""),
	)
	for _, b := range [][3]string{
		{"collected_on"},
		{"il6", "IL-6", "pg/mL"},
		{"il8", "IL-8", "pg/mL"},
		{"tnf_alpha", "TNF-α", "pg/mL"},
		{"fasting_glucose", "Fasting glucose", "mg/dL"},
		{"total_cholesterol", "Total cholesterol", "mg/dL"},
		{"triglycerides", "Triglycerides", "mg/dL"},
		{"hdl", "HDL", "mg/dL"},
		{"ldl", "LDL", "mg/dL"},
		{"vldl", "VLDL", "mg/dL"},
	} {
		c := Column{Name: "blood_" + b[0], Label: b[1], Unit: b[2], value: func(s *Subject) any { return s.blood[b[0]] }}
		if c.Label != "" {
			c.Category = blood
		}
		cols = append(cols, c)
	}

	return append(cols,
		path("staging", "rules.staging", "", "", ""),
		path("imported_events", "rules.imported_events", "", "", ""),
		path("staging_kappa", "agreement.kappa", "", "", ""),
		path("signal_loss_min", "signal_loss.minutes", "", "", ""),
		Column{Name: "edited_epochs", value: func(s *Subject) any {
			if edited, ok := lookup(s.analysis, "scoring.edited_epochs").([]any); ok {
				return len(edited)
			}
			return 0
		}},
		path("analysis_engine", "engine", "", "", ""),
		Column{Name: "analyzed_at", value: func(s *Subject) any {
			if s.Study.AnalyzedAt == nil {
				return nil
			}
			return s.Study.AnalyzedAt.UTC().Format(time.RFC3339)
		}},
	)
}

func path(name, p, label, unit, category string) Column {
	return Column{name, label, unit, category, func(s *Subject) any { return lookup(s.analysis, p) }}
}

func total(instrument, label, category string) Column {
	return Column{instrument + "_total", label, "", category, func(s *Subject) any {
		if t, ok := s.totals[instrument]; ok {
			return t
		}
		return nil
	}}
}

func lookup(v any, p string) any {
	for key := range strings.SplitSeq(p, ".") {
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = m[key]
	}

	return v
}

// Number is the column's value for a subject, or nil when the study doesn't have it.
func (c Column) Number(s *Subject) *float64 {
	switch v := c.value(s).(type) {
	case float64:
		return &v
	case *float64:
		return v
	case int:
		return new(float64(v))
	default:
		return nil
	}
}

// Cell is the column's value as CSV text; blank when the study doesn't have it.
func (c Column) Cell(s *Subject) string {
	if n := c.Number(s); n != nil {
		return strconv.FormatFloat(*n, 'f', -1, 64)
	}
	switch v := c.value(s).(type) {
	case string:
		return v
	case *string:
		if v != nil {
			return *v
		}
	}

	return ""
}

func (s *Subject) Text(p string) string {
	text, _ := lookup(s.analysis, p).(string)

	return text
}

// ResearchStudies are the analysed overnight studies with research consent, for a researcher only the de-identified
// ones, ordered by subject code.
func ResearchStudies(ctx context.Context, user *models.User) ([]models.Study, error) {
	query := model.Query[models.Study]().
		WhereEq("research_consent", true).
		WhereNotNull("analysis").
		WhereNotIn("study_type", models.NapStudyTypes).
		OrderBy("subject_code")
	if !user.SeesIdentity() {
		query = query.WhereNotNull("deidentified_path")
	}

	return query.Get(ctx)
}

// Subjects loads the questionnaires, naps and patient codes that belong to the studies, keeping their order.
func Subjects(ctx context.Context, studies []models.Study) ([]Subject, error) {
	ids := make([]int64, len(studies))
	patientIDs := []int64{}
	for i, s := range studies {
		ids[i] = s.ID
		if s.PatientID != nil {
			patientIDs = append(patientIDs, *s.PatientID)
		}
	}

	questionnaires, err := model.Query[models.Questionnaire]().WhereIn("study_id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	totals := map[int64]map[string]int{}
	for _, q := range questionnaires {
		if totals[q.StudyID] == nil {
			totals[q.StudyID] = map[string]int{}
		}
		totals[q.StudyID][q.Instrument] = q.Total
	}

	naps, err := model.Query[models.MSLTNap]().WhereIn("study_id", ids).OrderBy("nap").Get(ctx)
	if err != nil {
		return nil, err
	}
	napsOf := map[int64][]models.MSLTNap{}
	for _, n := range naps {
		napsOf[n.StudyID] = append(napsOf[n.StudyID], n)
	}

	patients, err := model.Query[models.Patient]().WhereIn("id", patientIDs).Get(ctx)
	if err != nil {
		return nil, err
	}
	codes := map[int64]string{}
	for _, p := range patients {
		codes[p.ID] = p.Code
	}

	out := make([]Subject, len(studies))
	for i, study := range studies {
		s := Subject{Study: study, MSLT: models.SummarizeMSLT(napsOf[study.ID]), totals: totals[study.ID]}
		if study.PatientID != nil {
			s.patient = codes[*study.PatientID]
		}
		_ = json.Unmarshal(study.AnalysisJSON(), &s.analysis)
		if study.Biomarkers != nil {
			raw, _ := json.Marshal(study.Biomarkers.V)
			_ = json.Unmarshal(raw, &s.blood)
		}
		out[i] = s
	}

	return out, nil
}

// PatientNights are the patient's overnight studies the user may see, oldest first.
func PatientNights(ctx context.Context, patient *models.Patient, user *models.User) ([]Subject, error) {
	nights := []models.Study{}
	for _, s := range patient.VisibleStudies(user) {
		if !s.IsNapStudy() {
			nights = append(nights, s)
		}
	}
	slices.SortFunc(nights, ByRecordingStart)

	return Subjects(ctx, nights)
}

func hasBlood(s *Subject) bool {
	for name, v := range s.blood {
		if name != "collected_on" && v != nil {
			return true
		}
	}

	return false
}
