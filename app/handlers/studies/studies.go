package studies

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
)

// Settings are the scoring inputs the EDF header does not carry. Lights are wall-clock times,
// stored as seconds from the recording start so TRT, SL and WASO follow II.1.B.
type Settings struct {
	LightsOut      *string `json:"lights_out"`
	LightsOn       *string `json:"lights_on"`
	StudyType      string  `json:"study_type"`
	SupplementalO2 bool    `json:"supplemental_o2"`
}

func (f *Settings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.LightsOut, rule.DateFormat("15:04")),
		rule.Field(&f.LightsOn, rule.DateFormat("15:04")),
		rule.Field(&f.StudyType, rule.Required, rule.In(models.StudyTypes...)),
	)
}

type row struct {
	models.Study
	PatientName *string         `json:"patient_name,omitempty"`
	Summary     *models.Summary `json:"summary"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	query := model.Query[models.Study]().OrderByDesc("id")
	if !user.SeesIdentity() {
		query = query.WhereEq("research_consent", true).WhereNotNull("deidentified_path")
	}

	found, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]row, len(found))
	for i, study := range found {
		rows[i] = row{Study: study, Summary: study.Summary()}
		if user.SeesIdentity() {
			rows[i].PatientName = &study.PatientName.Value
		}
	}

	return inertia.Render("Studies/Index", inertia.Props{"studies": rows})
}

type Upload struct {
	Files []*web.Upload `json:"files"`
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Files, rule.Required))
}

// Store files each recording under the patient its header names and queues its analysis. One bad file does not
// stop the others.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ImportStudies()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Upload]()
	if err != nil {
		return web.Fail(err)
	}

	imported, failed := 0, []string{}
	for _, file := range form.Files {
		study, err := actions.ImportStudy(r, file.Path(), file.Name)
		if err != nil {
			failed = append(failed, err.Error())
			continue
		}
		imported++
		if err := model.Update(r, study, db.Values{"imported_by": models.CurrentUser(r).ID, "analysis_status": "queued"}); err != nil {
			return web.Fail(err)
		}
		if _, err := queue.Dispatch(r, jobs.AnalyzeStudy{StudyID: study.ID, Restage: true}); err != nil {
			return web.Fail(err)
		}
		if err := actions.Audit(r, "study.import", study); err != nil {
			return web.Fail(err)
		}
	}

	if imported > 0 {
		inertia.Flash(r, "toast", fmt.Sprintf("%d of %d recordings imported. Analysis is running.", imported, len(form.Files)))
	}
	if len(failed) > 0 {
		return web.Invalid("files", strings.Join(failed, "; "))
	}

	return web.Back()
}

func Show(r *web.Request) *web.Response {
	study, err := model.FromRoute[models.Study](r, "study")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewStudy(&study)); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	props := inertia.Props{
		"study":         study,
		"deidentified":  study.DeidentifiedPath != nil,
		"canDeidentify": user.Role == models.Admin,
		"canConsent":    user.SeesIdentity(),
		"viewingSource": user.SeesIdentity(),
		"canAnalyze":    user.SeesIdentity(),
		"analysis":      study.AnalysisJSON(),
		"studyTypes":    models.StudyTypes,
	}

	history, scoring, err := actions.ScoringHistory(r, &study, 200)
	if err != nil {
		return web.Fail(err)
	}
	props["scoringHistory"] = history
	props["scoring"] = scoring
	canEdit, err := auth.Can(r, models.EditScoring(&study))
	if err != nil {
		return web.Fail(err)
	}
	props["canEditScoring"] = canEdit

	action := "study.view"
	if user.SeesIdentity() {
		props["identity"] = study.Identity()
		props["settings"] = settingsOf(&study)
		links, err := actions.StudyLinks(r, &study)
		if err != nil {
			return web.Fail(err)
		}
		maps.Copy(props, links)
		action = "study.view.identified"
	}
	if err := actions.Audit(r, action, &study); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Studies/Show", props)
}

func Update(r *web.Request) *web.Response {
	study, err := model.FromRoute[models.Study](r, "study")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditStudy(&study)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Settings]()
	if err != nil {
		return web.Fail(err)
	}

	lightsOut, err := offset(&study, form.LightsOut, 0)
	if err != nil {
		return web.Invalid("lights_out", err.Error())
	}
	lightsOn, err := offset(&study, form.LightsOn, study.DurationSeconds)
	if err != nil {
		return web.Invalid("lights_on", err.Error())
	}
	if lightsOut != nil && lightsOn != nil && *lightsOn <= *lightsOut {
		return web.Invalid("lights_on", "Lights on must come after lights out.")
	}

	values := db.Values{
		"lights_out_seconds": lightsOut,
		"lights_on_seconds":  lightsOn,
		"study_type":         form.StudyType,
		"supplemental_o2":    form.SupplementalO2,
	}
	if !slices.Contains(models.NapStudyTypes, form.StudyType) {
		values["overnight_study_id"] = nil
	}
	if study.Analysis != nil {
		values["analysis_status"] = "queued"
		values["analysis_error"] = nil
	}
	if err := model.Update(r, &study, values); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "study.settings.updated", &study); err != nil {
		return web.Fail(err)
	}

	if study.Analysis != nil {
		if _, err := queue.Dispatch(r, jobs.AnalyzeStudy{StudyID: study.ID}); err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "toast", "Settings saved. Re-scoring the study with them now.")
	} else {
		inertia.Flash(r, "toast", "Settings saved.")
	}

	return web.Back()
}

// offset turns a lights clock time into seconds from the recording start. A time up to an hour outside
// the recording clamps to its edge (lights out just before the recorder started, lights on after it stopped).
func offset(study *models.Study, clock *string, edge float64) (*float64, error) {
	if clock == nil {
		return nil, nil
	}
	start, ok := study.RecordingStart()
	if !ok {
		return nil, fmt.Errorf("The recording has no start time, so lights times cannot be placed.")
	}
	t, _ := time.Parse("15:04", *clock)

	day := 24 * time.Hour
	at := time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute
	from := time.Duration(start.Hour())*time.Hour + time.Duration(start.Minute())*time.Minute + time.Duration(start.Second())*time.Second
	sec := ((at-from)%day + day) % day

	switch end := time.Duration(study.DurationSeconds * float64(time.Second)); {
	case sec <= end:
	case sec <= end+time.Hour:
		sec = end
	case sec >= day-time.Hour:
		sec = 0
	default:
		return nil, fmt.Errorf("%s is outside the recording (%s to %s).", *clock, start.Format("15:04"), start.Add(end).Format("15:04"))
	}
	if sec == 0 && edge > 0 {
		sec = time.Duration(edge * float64(time.Second))
	}

	v := sec.Seconds()
	return &v, nil
}

type settings struct {
	RecordingStart string  `json:"recording_start"`
	Age            *int    `json:"age"`
	LightsOut      *string `json:"lights_out"`
	LightsOn       *string `json:"lights_on"`
	StudyType      string  `json:"study_type"`
	SupplementalO2 bool    `json:"supplemental_o2"`
}

func settingsOf(study *models.Study) settings {
	out := settings{StudyType: study.StudyType, SupplementalO2: study.SupplementalO2}
	if age, ok := study.AgeAtStudy(); ok {
		out.Age = new(int(age))
	}
	start, ok := study.RecordingStart()
	if !ok {
		return out
	}
	out.RecordingStart = start.Format("15:04:05")
	clock := func(sec *float64) *string {
		if sec == nil {
			return nil
		}
		return new(start.Add(time.Duration(*sec * float64(time.Second))).Format("15:04"))
	}
	out.LightsOut, out.LightsOn = clock(study.LightsOutSeconds), clock(study.LightsOnSeconds)

	return out
}
