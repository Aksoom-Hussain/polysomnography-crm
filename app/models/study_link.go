package models

import (
	"slices"
	"strings"
)

// NapStudyTypes are daytime tests that follow an overnight PSG; they are not subjects of their own.
var NapStudyTypes = []string{"mslt", "mwt"}

func (s *Study) IsNapStudy() bool { return slices.Contains(NapStudyTypes, s.StudyType) }

// SamePatient matches on the EDF patient code when both headers have one, else on the patient name.
func (s *Study) SamePatient(o *Study) bool {
	norm := func(v string) string { return strings.ToLower(strings.TrimSpace(v)) }
	if a, b := norm(s.PatientCode.Value), norm(o.PatientCode.Value); a != "" && b != "" {
		return a == b
	}
	a, b := norm(s.PatientName.Value), norm(o.PatientName.Value)

	return a != "" && a == b
}

// LinkedStudy is the short form of a study shown next to the one it is linked with.
type LinkedStudy struct {
	ID          int64  `json:"id"`
	SubjectCode string `json:"subject_code"`
	StudyType   string `json:"study_type"`
	RecordedOn  string `json:"recorded_on"`
}

func (s *Study) Linked() LinkedStudy {
	return LinkedStudy{ID: s.ID, SubjectCode: s.SubjectCode, StudyType: s.StudyType, RecordedOn: s.RecordedOn.Value}
}
