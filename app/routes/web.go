package routes

import (
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/auditlogs"
	"app/handlers/comparisons"
	"app/handlers/comparisonsummaries"
	"app/handlers/consents"
	"app/handlers/dashboards"
	"app/handlers/deidentifications"
	"app/handlers/msltnaps"
	"app/handlers/overnightlinks"
	"app/handlers/passwords"
	"app/handlers/patients"
	"app/handlers/patientsummaries"
	"app/handlers/profiles"
	"app/handlers/questionnaires"
	"app/handlers/scoringedits"
	"app/handlers/sessions"
	"app/handlers/studies"
	"app/handlers/studyanalyses"
	"app/handlers/studyattachments"
	"app/handlers/studybiomarkers"
	"app/handlers/studyexports"
	"app/handlers/studymeasurements"
	"app/handlers/studypatients"
	"app/handlers/studyreports"
	"app/handlers/studysignals"
	"app/handlers/studystagings"
	"app/handlers/suspensions"
	"app/handlers/thesisexports"
	"app/handlers/userpasswords"
	"app/handlers/users"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Redirect("/", "/dashboard")
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/dashboard", dashboards.Show).Name("dashboard")

		route.Get("/profile", profiles.Show)
		route.Put("/profile", profiles.Update)
		route.Put("/profile/password", passwords.Update)

		route.Get("/patients", patients.Index)
		route.Get("/patients/{patient}", patients.Show)
		route.Post("/patients/{patient}/summary", patientsummaries.Store)
		route.Get("/comparison", comparisons.Index)
		route.Post("/comparison/summary", comparisonsummaries.Store)

		route.Get("/studies", studies.Index)
		// A night at 512 Hz is about 500 MB, and a patient has two or more recordings.
		route.Post("/studies", studies.Store).Limits(web.Limits{Uploads: 8 << 30}).Timeout(time.Hour)
		route.Get("/exports/thesis", thesisexports.Show)
		route.Get("/studies/{study}", studies.Show).Name("studies.show")
		route.Put("/studies/{study}", studies.Update)
		route.Get("/studies/{study}/signal", studysignals.Show)
		route.Get("/studies/{study}/export", studyexports.Show)
		route.Post("/studies/{study}/analysis", studyanalyses.Store)
		route.Post("/studies/{study}/scoring-edits", scoringedits.Store)
		route.Post("/studies/{study}/staging", studystagings.Store)
		route.Get("/studies/{study}/report", studyreports.Show)
		route.Put("/studies/{study}/biomarkers", studybiomarkers.Update)
		route.Put("/studies/{study}/measurements", studymeasurements.Update)
		route.Put("/studies/{study}/patient", studypatients.Update)
		route.Put("/studies/{study}/overnight-study", overnightlinks.Update)
		route.Post("/studies/{study}/questionnaires", questionnaires.Store)
		route.Post("/studies/{study}/mslt-naps", msltnaps.Store)
		route.Delete("/studies/{study}/mslt-naps/{nap}", msltnaps.Destroy)
		route.Post("/studies/{study}/attachments", studyattachments.Store)
		route.Get("/studies/{study}/attachments/{attachment}", studyattachments.Show)
		route.Delete("/studies/{study}/attachments/{attachment}", studyattachments.Destroy)
		route.Post("/studies/{study}/deidentification", deidentifications.Store)
		route.Post("/studies/{study}/consent", consents.Store)
		route.Delete("/studies/{study}/consent", consents.Destroy)

		route.Get("/users", users.Index)
		route.Post("/users", users.Store)
		route.Get("/users/{user}/edit", users.Edit)
		route.Put("/users/{user}", users.Update)
		route.Put("/users/{user}/password", userpasswords.Update)
		route.Post("/users/{user}/suspension", suspensions.Store)
		route.Delete("/users/{user}/suspension", suspensions.Destroy)
		route.Get("/audit", auditlogs.Index)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
