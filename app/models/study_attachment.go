package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
)

// StudyAttachment is a scanned questionnaire or other paper form kept with the study. ESS and FSS are licensed
// for paper only (docs/thesis/instruments.md), so the completed form is stored, never re-administered on screen.
type StudyAttachment struct {
	ID           int64                   `json:"id"`
	StudyID      int64                   `json:"study_id"`
	UploadedBy   *int64                  `json:"-"`
	Kind         string                  `json:"kind"`
	OriginalName crypt.Encrypted[string] `json:"-"`
	Path         string                  `json:"-"`
	ContentType  string                  `json:"content_type"`
	Size         int64                   `json:"size"`
	CreatedAt    time.Time               `json:"created_at"`
}

var AttachmentKinds = []string{"stop_bang", "ess", "fss", "consent", "other"}

// HandleAttachments covers upload, viewing and removal: scanned forms carry the patient's name.
func HandleAttachments(study *Study) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.SeesIdentity())
	}
}
