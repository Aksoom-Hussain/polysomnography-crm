package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

const (
	EditEpoch  = "epoch"
	EditAdd    = "add"
	EditDelete = "delete"
	EditReset  = "reset"
)

// Stages are the labels analyze.py writes into the hypnogram.
var Stages = []string{"WAKE", "N1", "N2", "N3", "REM"}

// EditableEvents are the event types a scorer may add or delete.
var EditableEvents = []string{
	"obstructive_apnea", "central_apnea", "mixed_apnea", "apnea", "hypopnea", "arousal", "desaturation", "plm",
}

type ScoringEvent struct {
	Type     string   `json:"type"`
	Start    float64  `json:"start"`
	Duration float64  `json:"duration"`
	Drop     *float64 `json:"drop,omitempty"`
}

type ScoringEdit struct {
	ID        int64                  `json:"id"`
	StudyID   int64                  `json:"study_id"`
	UserID    *int64                 `json:"user_id"`
	Kind      string                 `json:"kind"`
	Epoch     *int                   `json:"epoch"`
	Stage     *string                `json:"stage"`
	Event     *db.JSON[ScoringEvent] `json:"event"`
	CreatedAt time.Time              `json:"created_at"`
}

// EditSet is the net effect of a study's edits, in the shape analyze.py --edits reads.
type EditSet struct {
	Epochs  map[string]string `json:"epochs"`
	Added   []ScoringEvent    `json:"added"`
	Deleted []ScoringEvent    `json:"deleted"`
}

// FoldEdits replays edits in order. Deleting an event the scorer added removes the addition instead of
// recording a deletion, and a reset discards everything before it.
func FoldEdits(edits []ScoringEdit) EditSet {
	set := EditSet{Epochs: map[string]string{}, Added: []ScoringEvent{}, Deleted: []ScoringEvent{}}
	for _, e := range edits {
		switch e.Kind {
		case EditReset:
			set = EditSet{Epochs: map[string]string{}, Added: []ScoringEvent{}, Deleted: []ScoringEvent{}}
		case EditEpoch:
			if e.Epoch != nil && e.Stage != nil {
				set.Epochs[strconv.Itoa(*e.Epoch)] = *e.Stage
			}
		case EditAdd:
			if e.Event != nil {
				set.Added = append(set.Added, e.Event.V)
			}
		case EditDelete:
			if e.Event == nil {
				continue
			}
			if i := indexOf(set.Added, e.Event.V); i >= 0 {
				set.Added = append(set.Added[:i], set.Added[i+1:]...)
			} else {
				set.Deleted = append(set.Deleted, e.Event.V)
			}
		}
	}

	return set
}

func indexOf(events []ScoringEvent, target ScoringEvent) int {
	for i, e := range events {
		if e.Type == target.Type && e.Start == target.Start && e.Duration == target.Duration {
			return i
		}
	}
	return -1
}

func EditScoring(study *Study) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if study.Analysis == nil {
			return auth.Deny("Run the analysis before editing its scoring.")
		}
		return auth.Allow(user.SeesIdentity())
	}
}
