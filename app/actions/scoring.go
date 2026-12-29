package actions

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/models"
)

type ScoringHistoryRow struct {
	models.ScoringEdit
	UserName string           `json:"user_name"`
	Imported *ImportedSummary `json:"imported,omitempty"`
}

type ImportedSummary struct {
	Format string `json:"format"`
	Epochs int    `json:"epochs"`
	Group  string `json:"group,omitempty"`
	Events int    `json:"events"`
}

// ScoringSummary says whether a score is automatic or edited and by whom (AASM III.D.1).
type ScoringSummary struct {
	Edits    int        `json:"edits"`
	Editors  []string   `json:"editors"`
	LastEdit *time.Time `json:"last_edit"`
}

func ScoringHistory(ctx context.Context, study *models.Study, limit int) ([]ScoringHistoryRow, ScoringSummary, error) {
	edits, err := model.Query[models.ScoringEdit]().WhereEq("study_id", study.ID).OrderByDesc("id").Get(ctx)
	if err != nil {
		return nil, ScoringSummary{}, err
	}

	names := map[int64]string{}
	var ids []int64
	for _, e := range edits {
		if e.UserID != nil {
			if _, seen := names[*e.UserID]; !seen {
				names[*e.UserID] = "deleted user"
				ids = append(ids, *e.UserID)
			}
		}
	}
	if len(ids) > 0 {
		users, err := model.Query[models.User]().WhereIn("id", ids).Get(ctx)
		if err != nil {
			return nil, ScoringSummary{}, err
		}
		for _, u := range users {
			names[u.ID] = u.Name
		}
	}

	summary := ScoringSummary{Edits: len(edits), Editors: []string{}}
	seen := map[string]bool{}
	rows := make([]ScoringHistoryRow, 0, min(len(edits), limit))
	for i, e := range edits {
		name := "unknown"
		if e.UserID != nil {
			name = names[*e.UserID]
		}
		if !seen[name] {
			seen[name] = true
			summary.Editors = append(summary.Editors, name)
		}
		if i == 0 {
			summary.LastEdit = &e.CreatedAt
		}
		if i < limit {
			row := ScoringHistoryRow{ScoringEdit: e, UserName: name}
			if e.Staging != nil {
				row.Imported = &ImportedSummary{Format: e.Staging.V.Format, Epochs: e.Staging.V.Scored()}
			}
			if e.Events != nil {
				row.Imported = &ImportedSummary{Format: "DOMINO", Group: e.Events.V.Group, Events: len(e.Events.V.Events)}
			}
			rows = append(rows, row)
		}
	}

	return rows, summary, nil
}
