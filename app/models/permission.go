package models

import (
	"context"
	"encoding/json"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

// Permission is one row of the roles table. Allowed comes from asking the policies themselves, so the table cannot
// disagree with what the application enforces.
type Permission struct {
	Label   string        `json:"label"`
	Allowed map[Role]bool `json:"allowed"`
}

func Permissions(ctx context.Context) []Permission {
	analysis := db.NewJSON(json.RawMessage(`{}`))
	private := &Study{Analysis: &analysis}
	released := &Study{Analysis: &analysis, ResearchConsent: true, DeidentifiedPath: new("released.edf")}

	out := []Permission{}
	for _, p := range []struct {
		label   string
		ability auth.Ability[User]
	}{
		{"View and compare released studies, without identity", ViewStudy(released)},
		{"Download de-identified recordings", ExportStudy(released)},
		{"View every patient and recording, with identity", ViewStudy(private)},
		{"Import recordings", ImportStudies()},
		{"Run the analysis", AnalyzeStudy(private)},
		{"Correct sleep stages and events", EditScoring(private)},
		{"Enter measurements, questionnaires, naps and blood results", EditStudy(private)},
		{"Upload and open scanned forms", HandleAttachments(private)},
		{"Record or withdraw research consent", RecordConsent(private)},
		{"De-identify recordings for release", DeidentifyStudy(private)},
		{"Manage users and roles", ManageUsers()},
		{"Read the audit log", ViewAuditLog()},
	} {
		row := Permission{Label: p.label, Allowed: map[Role]bool{}}
		for _, role := range Roles {
			row.Allowed[role] = p.ability(ctx, &User{Role: role}) == nil
		}
		out = append(out, row)
	}

	return out
}
