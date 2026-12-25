package actions

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Audit(r *web.Request, action string, study *models.Study) error {
	entry := models.AuditLog{Action: action}
	if study != nil {
		entry.StudyID = &study.ID
	}

	return record(r, entry)
}

// AuditUser logs a change made to a user account.
func AuditUser(r *web.Request, action string, target *models.User) error {
	return record(r, models.AuditLog{Action: action, TargetUserID: &target.ID})
}

func record(r *web.Request, entry models.AuditLog) error {
	entry.IP = new(r.IP())
	if user := models.CurrentUser(r); user != nil {
		entry.UserID = &user.ID
	}

	return model.Create(r, &entry)
}
