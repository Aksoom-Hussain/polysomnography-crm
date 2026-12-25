package models

import "time"

type AuditLog struct {
	ID      int64  `json:"id"`
	UserID  *int64 `json:"user_id"`
	StudyID *int64 `json:"study_id"`
	// TargetUserID is the account an administrator changed.
	TargetUserID *int64    `json:"target_user_id"`
	Action       string    `json:"action"`
	IP           *string   `json:"ip" db:"ip"`
	CreatedAt    time.Time `json:"created_at"`

	User       *User  `json:"user,omitzero" model:"belongs_to"`
	Study      *Study `json:"study,omitzero" model:"belongs_to"`
	TargetUser *User  `json:"target_user,omitzero" model:"belongs_to"`
}
