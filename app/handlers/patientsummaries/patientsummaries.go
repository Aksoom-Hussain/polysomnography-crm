package patientsummaries

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	patient, err := model.Query[models.Patient]().With("studies").FromRoute(r, "patient")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewPatient(&patient)); err != nil {
		return web.Fail(err)
	}

	nights, err := actions.PatientNights(r, &patient, user)
	if err != nil {
		return web.Fail(err)
	}
	facts := actions.PatientFacts(nights)
	if facts == nil {
		return web.Invalid("summary", "Analyse an overnight study first.")
	}
	summary, err := actions.StartSummary(r, user, actions.SummarySubject{PatientID: &patient.ID, Scope: models.SummaryScope(user)}, facts)
	if err != nil {
		return web.Fail(err)
	}
	if summary != nil {
		if _, err := queue.Dispatch(r, jobs.WriteSummary{SummaryID: summary.ID}); err != nil {
			return web.Fail(err)
		}
		for i := range nights {
			if err := actions.Audit(r, "patient.summary.requested", &nights[i].Study); err != nil {
				return web.Fail(err)
			}
		}
	}

	inertia.Flash(r, "toast", "The local model is writing. This takes up to a minute.")

	return web.Back()
}
