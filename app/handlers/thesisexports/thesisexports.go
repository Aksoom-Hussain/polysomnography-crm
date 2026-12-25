package thesisexports

import (
	"encoding/csv"
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// subject is one consented study, keyed by subject code only (docs/thesis, data handling).
type subject struct {
	study    models.Study
	analysis map[string]any
	blood    map[string]any
	totals   map[string]int
	mslt     models.MSLTSummary
}

type column struct {
	name  string
	value func(s *subject) any
}

// Columns follow docs/thesis/thesis-protocol.json endpoints. A blank cell is a value the study doesn't have.
var columns = buildColumns()

func buildColumns() []column {
	cols := []column{
		{"subject_code", func(s *subject) any { return s.study.SubjectCode }},
		{"group", func(s *subject) any { return s.mslt.Group }},
		{"mslt_naps", func(s *subject) any { return s.mslt.Naps }},
		{"mslt_msl_min", func(s *subject) any { return s.mslt.MeanSleepLatency }},
		{"soremp_count", func(s *subject) any {
			if s.mslt.Naps == 0 {
				return nil
			}
			return s.mslt.SOREMPs
		}},
		{"age_years", func(s *subject) any {
			if age, ok := s.study.AgeAtStudy(); ok {
				return int(age)
			}
			return nil
		}},
		{"sex", func(s *subject) any { return s.study.Sex.Value }},
		{"height_cm", func(s *subject) any { return s.study.HeightCm }},
		{"weight_kg", func(s *subject) any { return s.study.WeightKg }},
		{"bmi", func(s *subject) any {
			if bmi, ok := s.study.BMI(); ok {
				return math.Round(bmi*10) / 10
			}
			return nil
		}},
		{"neck_cm", func(s *subject) any { return s.study.NeckCm }},
		total("stop_bang"), total("ess"), total("fss"),
		path("tst_min", "stats.TST"),
		path("se_pct", "stats.SE"),
		path("sleep_latency_min", "stats.SOL"),
		path("rem_latency_min", "stats.Lat_REM"),
		path("waso_min", "stats.WASO"),
		path("n1_pct", "stats.%N1"),
		path("n2_pct", "stats.%N2"),
		path("n3_pct", "stats.%N3"),
		path("rem_pct", "stats.%REM"),
		path("arousal_index", "arousals.index"),
		path("ahi", "respiratory.ahi"),
		path("ahi_4", "respiratory.ahi_4"),
		path("odi3", "spo2.odi3"),
		path("spo2_min", "spo2.min"),
		path("plmi", "plm.plmi"),
	}
	for _, stage := range []string{"N2", "N3"} {
		sp, sw := "microstructure.spindles.stages."+stage+".", "microstructure.slow_waves.stages."+stage+"."
		cols = append(cols,
			path("spindle_density_"+stage, sp+"density"),
			path("spindle_duration_s_"+stage, sp+"duration_s"),
			path("spindle_frequency_hz_"+stage, sp+"frequency_hz"),
			path("sw_density_"+stage, sw+"density"),
			path("sw_slope_uv_s_"+stage, sw+"slope_uv_s"),
			path("sw_frequency_hz_"+stage, sw+"frequency_hz"),
			path("delta_power_rel_"+stage, "bandpower."+stage+".Delta"),
			path("delta_power_abs_uv2_"+stage, "spectral.absolute_uv2."+stage+".Delta"),
			path("sigma_power_abs_uv2_"+stage, "spectral.absolute_uv2."+stage+".Sigma"),
			path("slow_spindle_density_"+stage, "microstructure.spindles.subtypes.slow."+stage+".density"),
			path("fast_spindle_density_"+stage, "microstructure.spindles.subtypes.fast."+stage+".density"),
			path("fast_spindle_frequency_hz_"+stage, "microstructure.spindles.subtypes.fast."+stage+".frequency_hz"),
			path("so_spindle_phase_deg_"+stage, "microstructure.coupling.stages."+stage+".phase_deg"),
			path("so_spindle_consistency_"+stage, "microstructure.coupling.stages."+stage+".vector_length"),
			path("so_spindle_ndpac_"+stage, "microstructure.coupling.stages."+stage+".ndpac"),
		)
	}
	cols = append(cols,
		path("spindle_channel", "microstructure.spindles.channel"),
		path("sw_channel", "microstructure.slow_waves.channel"),
		path("swa_first_nrem_uv2", "spectral.swa_dissipation.first"),
		path("swa_last_nrem_uv2", "spectral.swa_dissipation.last"),
		path("swa_ratio", "spectral.swa_dissipation.ratio"),
		path("swa_drop_pct", "spectral.swa_dissipation.drop_pct"),
		path("arousal_excluded_nrem_min", "microstructure.excluded_nrem_minutes"),
	)
	for _, key := range []string{
		"collected_on", "il6", "il8", "tnf_alpha", "fasting_glucose",
		"total_cholesterol", "triglycerides", "hdl", "ldl", "vldl",
	} {
		cols = append(cols, column{"blood_" + key, func(s *subject) any { return s.blood[key] }})
	}

	return append(cols,
		path("staging", "rules.staging"),
		column{"edited_epochs", func(s *subject) any {
			if edited, ok := lookup(s.analysis, "scoring.edited_epochs").([]any); ok {
				return len(edited)
			}
			return 0
		}},
		path("analysis_engine", "engine"),
		column{"analyzed_at", func(s *subject) any {
			if s.study.AnalyzedAt == nil {
				return nil
			}
			return s.study.AnalyzedAt.UTC().Format(time.RFC3339)
		}},
	)
}

func path(name, p string) column {
	return column{name, func(s *subject) any { return lookup(s.analysis, p) }}
}

func total(instrument string) column {
	return column{instrument + "_total", func(s *subject) any {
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

func Show(r *web.Request) *web.Response {
	query := model.Query[models.Study]().
		WhereEq("research_consent", true).
		WhereNotNull("analysis").
		WhereNotIn("study_type", models.NapStudyTypes).
		OrderBy("subject_code")
	if !models.CurrentUser(r).SeesIdentity() {
		query = query.WhereNotNull("deidentified_path")
	}
	studies, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	ids := make([]int64, len(studies))
	for i, s := range studies {
		ids[i] = s.ID
	}
	questionnaires, err := model.Query[models.Questionnaire]().WhereIn("study_id", ids).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	totals := map[int64]map[string]int{}
	for _, q := range questionnaires {
		if totals[q.StudyID] == nil {
			totals[q.StudyID] = map[string]int{}
		}
		totals[q.StudyID][q.Instrument] = q.Total
	}

	naps, err := model.Query[models.MSLTNap]().WhereIn("study_id", ids).OrderBy("nap").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	napsOf := map[int64][]models.MSLTNap{}
	for _, n := range naps {
		napsOf[n.StudyID] = append(napsOf[n.StudyID], n)
	}

	var out strings.Builder
	w := csv.NewWriter(&out)
	header := make([]string, len(columns))
	for i, c := range columns {
		header[i] = c.name
	}
	_ = w.Write(header)

	for _, study := range studies {
		s := subject{study: study, totals: totals[study.ID], mslt: models.SummarizeMSLT(napsOf[study.ID])}
		_ = json.Unmarshal(study.AnalysisJSON(), &s.analysis)
		if study.Biomarkers != nil {
			raw, _ := json.Marshal(study.Biomarkers.V)
			_ = json.Unmarshal(raw, &s.blood)
		}
		row := make([]string, len(columns))
		for i, c := range columns {
			row[i] = cell(c.value(&s))
		}
		_ = w.Write(row)
		if err := actions.Audit(r, "study.thesis.exported", &study); err != nil {
			return web.Fail(err)
		}
	}
	w.Flush()

	return web.Attachment("thesis-export-"+time.Now().Format("2006-01-02")+".csv", strings.NewReader(out.String()))
}

func cell(v any) string {
	switch v := v.(type) {
	case nil:
		return ""
	case *float64:
		if v == nil {
			return ""
		}
		return strconv.FormatFloat(*v, 'f', -1, 64)
	case *string:
		if v == nil {
			return ""
		}
		return *v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case int:
		return strconv.Itoa(v)
	case string:
		return v
	default:
		b, _ := json.Marshal(v)
		return string(b)
	}
}
