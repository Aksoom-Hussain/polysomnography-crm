package consents

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return record(r, true, "consent.grant", "Research consent recorded.")
}

func Destroy(r *web.Request) *web.Response {
	return record(r, false, "consent.revoke", "Research consent withdrawn. Researchers can no longer see this study.")
}

func record(r *web.Request, consent bool, action, message string) *web.Response {
	study, err := model.FromRoute[models.Study](r, "study")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.RecordConsent(&study)); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &study, db.Values{"research_consent": consent}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, action, &study); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", message)

	return web.Back()
}
