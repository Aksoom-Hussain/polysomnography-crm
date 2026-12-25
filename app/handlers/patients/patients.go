package patients

import (
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type row struct {
	models.Patient
	Name       *string  `json:"name,omitempty"`
	Recordings int      `json:"recordings"`
	StudyTypes []string `json:"study_types"`
	Analysed   int      `json:"analysed"`
	Consented  int      `json:"consented"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	found, err := model.Query[models.Patient]().With("studies").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := []row{}
	for _, p := range found {
		studies := p.VisibleStudies(user)
		if len(studies) == 0 && !user.SeesIdentity() {
			continue
		}
		slices.SortFunc(studies, actions.ByRecordingStart)
		out := row{Patient: p, Recordings: len(studies), StudyTypes: []string{}}
		for _, s := range studies {
			out.StudyTypes = append(out.StudyTypes, s.StudyType)
			if s.Analysis != nil {
				out.Analysed++
			}
			if s.ResearchConsent {
				out.Consented++
			}
		}
		if user.SeesIdentity() {
			out.Name = &p.Name.Value
		}
		rows = append(rows, out)
	}

	return inertia.Render("Patients/Index", inertia.Props{"patients": rows, "canImport": user.SeesIdentity()})
}

type recording struct {
	models.Study
	RecordedOn *string         `json:"recorded_on,omitempty"`
	Summary    *models.Summary `json:"summary"`
}

type night struct {
	StudyID     int64               `json:"study_id"`
	SubjectCode string              `json:"subject_code"`
	Group       *string             `json:"group"`
	Values      map[string]*float64 `json:"values"`
}

type option struct {
	ID    int64  `json:"id"`
	Label string `json:"label"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	patient, err := model.Query[models.Patient]().With("studies").FromRoute(r, "patient")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewPatient(&patient)); err != nil {
		return web.Fail(err)
	}

	studies := patient.VisibleStudies(user)
	slices.SortFunc(studies, actions.ByRecordingStart)
	recordings := make([]recording, len(studies))
	action := "patient.view"
	if user.SeesIdentity() {
		action = "patient.view.identified"
	}
	for i, s := range studies {
		recordings[i] = recording{Study: s, Summary: s.Summary()}
		if user.SeesIdentity() {
			recordings[i].RecordedOn = &s.RecordedOn.Value
		}
		if err := actions.Audit(r, action, &s); err != nil {
			return web.Fail(err)
		}
	}

	subjects, err := actions.PatientNights(r, &patient, user)
	if err != nil {
		return web.Fail(err)
	}
	nights := make([]night, len(subjects))
	for i := range subjects {
		s := &subjects[i]
		nights[i] = night{StudyID: s.Study.ID, SubjectCode: s.Study.SubjectCode, Group: s.MSLT.Group, Values: map[string]*float64{}}
		for _, m := range actions.Metrics {
			nights[i].Values[m.Name] = m.Number(s)
		}
	}

	facts := actions.PatientFacts(subjects)
	summary, err := actions.CurrentSummary(r, actions.SummarySubject{PatientID: &patient.ID, Scope: models.SummaryScope(user)}, facts)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{
		"patient": patient, "recordings": recordings, "nights": nights, "metrics": actions.Metrics,
		"summary": summary, "canSummarize": facts != nil,
	}
	if user.SeesIdentity() {
		props["identity"] = patient.Identity()
		others, err := model.Query[models.Patient]().WhereNe("id", patient.ID).OrderBy("id").Get(r)
		if err != nil {
			return web.Fail(err)
		}
		options := make([]option, len(others))
		for i, p := range others {
			options[i] = option{ID: p.ID, Label: p.Code + " · " + p.Name.Value}
		}
		props["otherPatients"] = options
	}

	return inertia.Render("Patients/Show", props)
}
