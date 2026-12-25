package studyreports

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"
	"maps"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	study, err := model.FromRoute[models.Study](r, "study")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewStudy(&study)); err != nil {
		return web.Fail(err)
	}
	if study.Analysis == nil {
		return web.Back()
	}

	_, scoring, err := actions.ScoringHistory(r, &study, 0)
	if err != nil {
		return web.Fail(err)
	}
	questionnaires, err := model.Query[models.Questionnaire]().WhereEq("study_id", study.ID).OrderBy("instrument").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	naps, err := model.Query[models.MSLTNap]().WhereEq("study_id", study.ID).OrderBy("nap").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{
		"study": study, "analysis": study.AnalysisJSON(), "scoring": scoring, "questionnaires": questionnaires,
		"msltNaps": naps, "mslt": models.SummarizeMSLT(naps),
	}
	if models.CurrentUser(r).SeesIdentity() {
		props["identity"] = study.Identity()
		attachments, err := model.Query[models.StudyAttachment]().WhereEq("study_id", study.ID).OrderBy("id").Get(r)
		if err != nil {
			return web.Fail(err)
		}
		props["attachments"] = attachments
		props["stopBangFacts"] = study.StopBangFacts()
		links, err := actions.StudyLinks(r, &study)
		if err != nil {
			return web.Fail(err)
		}
		maps.Copy(props, links)
	}
	if err := actions.Audit(r, "study.report", &study); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Studies/Report", props)
}
