package models

import (
	"time"

	"go.laravel.com/db"
)

const (
	SummaryQueued  = "queued"
	SummaryRunning = "running"
	SummaryDone    = "done"
	SummaryFailed  = "failed"
)

// AISummary is a draft text by the local language model about one patient or one comparison grouping. Facts is
// everything the model was given; the page shows its values from there, never from the text.
type AISummary struct {
	ID        int64   `json:"id"`
	PatientID *int64  `json:"-"`
	GroupBy   *string `json:"-"`
	// Scope keeps a text about recordings that are not released away from researchers.
	Scope       string                `json:"-"`
	RequestedBy *int64                `json:"-"`
	Status      string                `json:"status"`
	Error       *string               `json:"error"`
	Model       string                `json:"model"`
	Facts       db.JSON[SummaryFacts] `json:"facts"`
	Overview    *string               `json:"overview"`
	KeyMeasures *db.JSON[[]string]    `json:"key_measures"`
	// Removed counts the sentences left out because the facts did not support them.
	Removed   int       `json:"removed"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (AISummary) TableName() string { return "ai_summaries" }

// SummaryFacts holds no name, code or date. Its slices are never nil, so stored and fresh facts compare equal.
type SummaryFacts struct {
	// Person is the patient's age and sex; empty for a comparison.
	Person string `json:"person"`
	// Columns are the nights of a patient, or the groups of a comparison.
	Columns  []SummaryColumn  `json:"columns"`
	Measures []SummaryMeasure `json:"measures"`
	Notes    []string         `json:"notes"`
}

type SummaryColumn struct {
	Label  string        `json:"label"`
	Detail string        `json:"detail"`
	Flags  []SummaryFlag `json:"flags"`
}

// SummaryFlag is a conclusion the application draws by rule. Topics are the words that tell which flag a sentence
// is about.
type SummaryFlag struct {
	Text   string   `json:"text"`
	Topics []string `json:"topics"`
}

type SummaryMeasure struct {
	Label  string   `json:"label"`
	Unit   string   `json:"unit"`
	Values []string `json:"values"`
	// Medians has one number per group; empty for a patient.
	Medians []float64 `json:"medians"`
}

// SummaryScope separates what researchers may read from what admin and clinician see.
func SummaryScope(user *User) string {
	if user.SeesIdentity() {
		return "clinical"
	}

	return "research"
}
