package models

import (
	"context"
	"encoding/json"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"

	"app/support/edf"
)

type Study struct {
	ID                 int64                     `json:"id"`
	SubjectCode        string                    `json:"subject_code"`
	PatientID          *int64                    `json:"patient_id"`
	PatientName        crypt.Encrypted[string]   `json:"-"`
	PatientCode        crypt.Encrypted[string]   `json:"-"`
	Birthdate          crypt.Encrypted[string]   `json:"-"`
	Sex                crypt.Encrypted[string]   `json:"-"`
	RecordedOn         crypt.Encrypted[string]   `json:"-"`
	OriginalFilename   crypt.Encrypted[string]   `json:"-"`
	RawPath            string                    `json:"-"`
	DeidentifiedPath   *string                   `json:"-"`
	DeidentifiedSha256 *string                   `json:"deidentified_sha256"`
	DeidentifiedAt     *time.Time                `json:"deidentified_at"`
	ResearchConsent    bool                      `json:"research_consent"`
	DurationSeconds    float64                   `json:"duration_seconds"`
	Signals            db.JSON[[]edf.Signal]     `json:"signals"`
	AnalysisStatus     *string                   `json:"analysis_status"`
	AnalysisError      *string                   `json:"analysis_error"`
	Analysis           *db.JSON[json.RawMessage] `json:"-"`
	AnalyzedAt         *time.Time                `json:"analyzed_at"`
	LightsOutSeconds   *float64                  `json:"lights_out_seconds"`
	LightsOnSeconds    *float64                  `json:"lights_on_seconds"`
	StudyType          string                    `json:"study_type" db:",default"`
	SupplementalO2     bool                      `json:"supplemental_o2"`
	Biomarkers         *db.JSON[Biomarkers]      `json:"biomarkers"`
	HeightCm           *float64                  `json:"height_cm"`
	WeightKg           *float64                  `json:"weight_kg"`
	NeckCm             *float64                  `json:"neck_cm"`
	OvernightStudyID   *int64                    `json:"overnight_study_id"`
	ImportedBy         *int64                    `json:"-"`
	CreatedAt          time.Time                 `json:"created_at"`
	UpdatedAt          time.Time                 `json:"updated_at"`
}

// Biomarkers are the thesis's fasting blood results (docs/thesis), typed in from the lab report:
// cytokines in pg/mL, glucose and lipids in mg/dL.
type Biomarkers struct {
	CollectedOn      *string  `json:"collected_on"`
	IL6              *float64 `json:"il6"`
	IL8              *float64 `json:"il8"`
	TNFAlpha         *float64 `json:"tnf_alpha"`
	FastingGlucose   *float64 `json:"fasting_glucose"`
	TotalCholesterol *float64 `json:"total_cholesterol"`
	Triglycerides    *float64 `json:"triglycerides"`
	HDL              *float64 `json:"hdl"`
	LDL              *float64 `json:"ldl"`
	VLDL             *float64 `json:"vldl"`
}

// StudyTypes change which AASM rules apply (VIII.1.A.5, Ch IX); the analysis warns on all but diagnostic.
var StudyTypes = []string{"diagnostic", "titration", "split_night", "hsat", "mslt", "mwt"}

// RecordingStart reads the EDF header's start date and time (dd.mm.yy hh.mm.ss).
func (s *Study) RecordingStart() (time.Time, bool) {
	t, err := time.Parse("02.01.06 15.04.05", s.RecordedOn.Value)
	return t, err == nil
}

// AgeAtStudy picks adult or pediatric rules (VIII.2.A.1); false when the header has no usable birthdate.
func (s *Study) AgeAtStudy() (float64, bool) {
	start, ok := s.RecordingStart()
	if !ok {
		return 0, false
	}
	born, err := time.Parse("02-Jan-2006", s.Birthdate.Value)
	if err != nil || born.After(start) {
		return 0, false
	}

	return start.Sub(born).Hours() / 24 / 365.25, true
}

// BMI is weight over height squared, in kg/m²; false until both are recorded.
func (s *Study) BMI() (float64, bool) {
	if s.HeightCm == nil || s.WeightKg == nil {
		return 0, false
	}
	m := *s.HeightCm / 100

	return *s.WeightKg / (m * m), true
}

// Identity is the identified view of a study, sent only to roles that see identity.
type Identity struct {
	Name             string `json:"name"`
	PatientCode      string `json:"patient_code"`
	Birthdate        string `json:"birthdate"`
	Sex              string `json:"sex"`
	RecordedOn       string `json:"recorded_on"`
	OriginalFilename string `json:"original_filename"`
}

func (s *Study) Identity() Identity {
	return Identity{
		Name:             s.PatientName.Value,
		PatientCode:      s.PatientCode.Value,
		Birthdate:        s.Birthdate.Value,
		Sex:              s.Sex.Value,
		RecordedOn:       s.RecordedOn.Value,
		OriginalFilename: s.OriginalFilename.Value,
	}
}

// AnalysisJSON is the stored analysis passed through untouched, or nil before the first run.
func (s *Study) AnalysisJSON() json.RawMessage {
	if s.Analysis == nil {
		return nil
	}

	return s.Analysis.V
}

// AutoScore is the automatic hypnogram from the last analysis, which manual edits are applied to
// so a re-score after an edit does not re-stage the night.
func (s *Study) AutoScore() map[string]json.RawMessage {
	if s.Analysis == nil {
		return nil
	}
	var a map[string]json.RawMessage
	if json.Unmarshal(s.Analysis.V, &a) != nil {
		return nil
	}
	hypnogram, ok := a["auto_hypnogram"]
	if !ok {
		hypnogram, ok = a["hypnogram"]
	}
	if !ok || a["confidence"] == nil {
		return nil
	}

	return map[string]json.RawMessage{"hypnogram": hypnogram, "confidence": a["confidence"]}
}

// Summary holds the headline figures shown in study lists.
type Summary struct {
	TST  *float64 `json:"tst"`
	SE   *float64 `json:"se"`
	AHI  *float64 `json:"ahi"`
	ODI3 *float64 `json:"odi3"`
}

func (s *Study) Summary() *Summary {
	if s.Analysis == nil {
		return nil
	}

	var a struct {
		Stats struct {
			TST *float64 `json:"TST"`
			SE  *float64 `json:"SE"`
		} `json:"stats"`
		Respiratory struct {
			AHI *float64 `json:"ahi"`
		} `json:"respiratory"`
		SpO2 struct {
			ODI3 *float64 `json:"odi3"`
		} `json:"spo2"`
	}
	if json.Unmarshal(s.Analysis.V, &a) != nil {
		return nil
	}

	return &Summary{TST: a.Stats.TST, SE: a.Stats.SE, AHI: a.Respiratory.AHI, ODI3: a.SpO2.ODI3}
}

func (s *Study) IsResearchReady() bool {
	return s.ResearchConsent && s.DeidentifiedPath != nil
}

// FileFor picks the recording a user may read: researchers only ever get the de-identified copy...
func (s *Study) FileFor(user *User) string {
	if user.SeesIdentity() {
		return s.RawPath
	}

	return *s.DeidentifiedPath
}

func ViewStudy(study *Study) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.SeesIdentity() || study.IsResearchReady() {
			return nil
		}

		return auth.DenyAsNotFound()
	}
}

func RecordConsent(study *Study) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.SeesIdentity())
	}
}

func DeidentifyStudy(study *Study) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == Admin)
	}
}

// EditStudy covers scoring settings (lights, study type, oxygen), which are read against the identified recording.
func EditStudy(study *Study) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.SeesIdentity())
	}
}

// AnalyzeStudy runs on the identified source recording, so only roles that may read it can start one.
func AnalyzeStudy(study *Study) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.SeesIdentity())
	}
}

func ExportStudy(study *Study) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if study.DeidentifiedPath == nil {
			return auth.Deny("This study has not been de-identified yet.")
		}
		if !user.SeesIdentity() && !study.IsResearchReady() {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
