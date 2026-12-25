package actions

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Audit(r *web.Request, action string, study *models.Study) error {
	entry := models.AuditLog{Action: action, IP: new(r.IP())}
	if user := models.CurrentUser(r); user != nil {
		entry.UserID = &user.ID
	}
	if study != nil {
		entry.StudyID = &study.ID
	}

	return model.Create(r, &entry)
}
