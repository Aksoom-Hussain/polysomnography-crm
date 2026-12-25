package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
)

// Patient groups the recordings of one person. Code is a random pseudonym, safe for researchers and exports; the
// identity comes from the EDF header and stays encrypted.
type Patient struct {
	ID           int64                   `json:"id"`
	Code         string                  `json:"code"`
	Name         crypt.Encrypted[string] `json:"-"`
	HospitalCode crypt.Encrypted[string] `json:"-"`
	Birthdate    crypt.Encrypted[string] `json:"-"`
	Sex          crypt.Encrypted[string] `json:"-"`
	CreatedAt    time.Time               `json:"created_at"`
	UpdatedAt    time.Time               `json:"updated_at"`

	Studies []Study `json:"-" model:"has_many"`
}

type PatientIdentity struct {
	Name         string `json:"name"`
	HospitalCode string `json:"hospital_code"`
	Birthdate    string `json:"birthdate"`
	Sex          string `json:"sex"`
}

func (p *Patient) Identity() PatientIdentity {
	return PatientIdentity{Name: p.Name.Value, HospitalCode: p.HospitalCode.Value, Birthdate: p.Birthdate.Value, Sex: p.Sex.Value}
}

// Matches compares the hospital codes when both sides have one, else the names. Two different birthdates never
// match: a wrong split is easy to see and undo, a wrong merge silently mixes two people's data.
func (p *Patient) Matches(s *Study) bool {
	norm := func(v string) string { return strings.ToLower(strings.TrimSpace(v)) }
	if a, b := norm(p.Birthdate.Value), norm(s.Birthdate.Value); a != "" && b != "" && a != b {
		return false
	}
	if a, b := norm(p.HospitalCode.Value), norm(s.PatientCode.Value); a != "" && b != "" {
		return a == b
	}
	a, b := norm(p.Name.Value), norm(s.PatientName.Value)

	return a != "" && a == b
}

// VisibleStudies are the loaded recordings the user may open; a researcher's are the research-ready ones.
func (p *Patient) VisibleStudies(user *User) []Study {
	out := []Study{}
	for _, s := range p.Studies {
		if user.SeesIdentity() || s.IsResearchReady() {
			out = append(out, s)
		}
	}

	return out
}

// ViewPatient needs the patient's studies loaded.
func ViewPatient(patient *Patient) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.SeesIdentity() || len(patient.VisibleStudies(user)) > 0 {
			return nil
		}

		return auth.DenyAsNotFound()
	}
}

func ImportStudies() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.SeesIdentity())
	}
}
