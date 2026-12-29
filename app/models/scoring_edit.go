package models

import (
	"context"
	"slices"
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
	EditImport = "import"

	EditImportEvents = "import_events"
)

// Unscored marks an epoch an imported hypnogram does not stage.
const Unscored = "UNS"

// Stages are the labels analyze.py writes into the hypnogram.
var Stages = []string{"WAKE", "N1", "N2", "N3", "REM"}

// EditableEvents are the event types a scorer may add or delete.
var EditableEvents = []string{
	"obstructive_apnea", "central_apnea", "mixed_apnea", "apnea", "hypopnea", "arousal", "desaturation", "plm",
}

// EventGroups are the lists other software exports, each with the event types it covers.
var EventGroups = map[string][]string{
	"respiratory":  {"obstructive_apnea", "central_apnea", "mixed_apnea", "apnea", "hypopnea"},
	"desaturation": {"desaturation"},
	"arousal":      {"arousal"},
	"plm":          {"plm"},
}

type ScoringEvent struct {
	Type     string   `json:"type"`
	Start    float64  `json:"start"`
	Duration float64  `json:"duration"`
	Drop     *float64 `json:"drop,omitempty"`
}

// ImportedStaging is a manual hypnogram scored in other software, one stage per 30 s epoch of the recording.
type ImportedStaging struct {
	Format string   `json:"format"`
	Stages []string `json:"stages"`
}

// Scored counts the epochs the file staged.
func (s ImportedStaging) Scored() int {
	n := 0
	for _, stage := range s.Stages {
		if stage != Unscored {
			n++
		}
	}

	return n
}

// ImportedEvents is one group's complete event list scored in other software.
type ImportedEvents struct {
	Group  string         `json:"group"`
	Events []ScoringEvent `json:"events"`
}

type ScoringEdit struct {
	ID        int64                     `json:"id"`
	StudyID   int64                     `json:"study_id"`
	UserID    *int64                    `json:"user_id"`
	Kind      string                    `json:"kind"`
	Epoch     *int                      `json:"epoch"`
	Stage     *string                   `json:"stage"`
	Event     *db.JSON[ScoringEvent]    `json:"event"`
	Staging   *db.JSON[ImportedStaging] `json:"-"`
	Events    *db.JSON[ImportedEvents]  `json:"-"`
	CreatedAt time.Time                 `json:"created_at"`
}

// EditSet is the net effect of a study's edits, in the shape analyze.py --edits reads.
type EditSet struct {
	Imported *ImportedStaging          `json:"imported"`
	Lists    map[string][]ScoringEvent `json:"lists"`
	Epochs   map[string]string         `json:"epochs"`
	Added    []ScoringEvent            `json:"added"`
	Deleted  []ScoringEvent            `json:"deleted"`
}

// FoldEdits replays edits in order. Deleting an event the scorer added removes the addition instead of
// recording a deletion, an imported hypnogram replaces every earlier epoch stage, an imported event list replaces
// every earlier change to its group, and a reset discards everything before it.
func FoldEdits(edits []ScoringEdit) EditSet {
	set := emptyEditSet()
	for _, e := range edits {
		switch e.Kind {
		case EditReset:
			set = emptyEditSet()
		case EditImport:
			if e.Staging != nil {
				set.Imported, set.Epochs = &e.Staging.V, map[string]string{}
			}
		case EditImportEvents:
			if e.Events != nil {
				group := e.Events.V.Group
				inGroup := func(ev ScoringEvent) bool { return slices.Contains(EventGroups[group], ev.Type) }
				set.Lists[group] = e.Events.V.Events
				set.Added = slices.DeleteFunc(set.Added, inGroup)
				set.Deleted = slices.DeleteFunc(set.Deleted, inGroup)
			}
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

func emptyEditSet() EditSet {
	return EditSet{
		Lists: map[string][]ScoringEvent{}, Epochs: map[string]string{}, Added: []ScoringEvent{}, Deleted: []ScoringEvent{},
	}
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
