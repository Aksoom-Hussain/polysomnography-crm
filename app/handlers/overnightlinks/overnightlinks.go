package overnightlinks

import (
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Form struct {
	OvernightStudyID *int64 `json:"overnight_study_id"`
}

func Update(r *web.Request) *web.Response {
	study, err := model.FromRoute[models.Study](r, "study")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditStudy(&study)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if !study.IsNapStudy() {
		return web.Invalid("overnight_study_id", "Set the study type to MSLT or MWT before linking it to an overnight study.")
	}
	if form.OvernightStudyID != nil {
		candidates, err := actions.OvernightCandidates(r, &study)
		if err != nil {
			return web.Fail(err)
		}
		if !slices.ContainsFunc(candidates, func(c models.LinkedStudy) bool { return c.ID == *form.OvernightStudyID }) {
			return web.Invalid("overnight_study_id", "Pick an overnight study of the same patient.")
		}
	}

	if err := model.Update(r, &study, db.Values{"overnight_study_id": form.OvernightStudyID}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "study.overnight.linked", &study); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[bool]string{true: "Linked to the overnight study.", false: "Link removed."}[form.OvernightStudyID != nil])

	return web.Back()
}
