package models

import (
	"time"

	"go.laravel.com/db"
)

// Questionnaire holds the item scores copied from a completed paper form (docs/thesis/instruments.md). The
// item wording stays on paper: ESS and FSS are not licensed for on-screen use.
type Questionnaire struct {
	ID             int64          `json:"id"`
	StudyID        int64          `json:"study_id"`
	EnteredBy      *int64         `json:"-"`
	Instrument     string         `json:"instrument"`
	Language       string         `json:"language"`
	AdministeredOn string         `json:"administered_on"`
	Items          db.JSON[[]int] `json:"items"`
	Total          int            `json:"total"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

type Instrument struct {
	Items    int
	Min, Max int
}

var Instruments = map[string]Instrument{
	"stop_bang": {Items: 8, Min: 0, Max: 1},
	"ess":       {Items: 8, Min: 0, Max: 3},
	"fss":       {Items: 9, Min: 1, Max: 7},
}

var InstrumentLanguages = []string{"en", "hi"}

// StopBangFacts answers STOP-Bang N (neck ≥40 cm) and B (BMI >35) from the recorded measurements, and A (age >50)
// and G (male) from the EDF header, keyed as in docs/thesis/thesis-protocol.json. A missing key means the study doesn't say.
func (s *Study) StopBangFacts() map[string]int {
	facts := map[string]int{}
	if s.NeckCm != nil {
		facts["neck_gte_40cm"] = map[bool]int{false: 0, true: 1}[*s.NeckCm >= 40]
	}
	if bmi, ok := s.BMI(); ok {
		facts["bmi_gt_35"] = map[bool]int{false: 0, true: 1}[bmi > 35]
	}
	if age, ok := s.AgeAtStudy(); ok {
		facts["age_gt_50"] = map[bool]int{false: 0, true: 1}[age > 50]
	}
	switch s.Sex.Value {
	case "M":
		facts["male"] = 1
	case "F":
		facts["male"] = 0
	}

	return facts
}
