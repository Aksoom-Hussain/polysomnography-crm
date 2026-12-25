package models

import "slices"

// NapStudyTypes are daytime tests that follow an overnight PSG; they are not subjects of their own.
var NapStudyTypes = []string{"mslt", "mwt"}

func (s *Study) IsNapStudy() bool { return slices.Contains(NapStudyTypes, s.StudyType) }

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
