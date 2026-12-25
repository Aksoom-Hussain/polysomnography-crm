package actions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

const (
	summaryAttempts = 3
	// summaryDeadline is past the job's own timeout, so a summary still open by then lost its worker.
	summaryDeadline = 20 * time.Minute
)

// SummarySubject is what a summary is about: a patient or a comparison grouping, as one role sees it.
type SummarySubject struct {
	PatientID *int64
	GroupBy   *string
	Scope     string
}

type SummaryView struct {
	models.AISummary
	// Outdated means the data changed after the text was written.
	Outdated bool `json:"outdated"`
}

// CurrentSummary is the latest one, or nil. Researchers lose it as soon as the data changes, because a recording it
// covers may have been withdrawn.
func CurrentSummary(ctx context.Context, about SummarySubject, facts *models.SummaryFacts) (*SummaryView, error) {
	query := model.Query[models.AISummary]().WhereEq("scope", about.Scope).OrderByDesc("id").Limit(1)
	if about.PatientID != nil {
		query = query.WhereEq("patient_id", *about.PatientID)
	} else {
		query = query.WhereEq("group_by", *about.GroupBy)
	}
	found, err := query.Get(ctx)
	if err != nil || len(found) == 0 {
		return nil, err
	}

	view := &SummaryView{AISummary: found[0], Outdated: !sameFacts(&found[0].Facts.V, facts)}
	if view.Outdated && about.Scope == "research" {
		return nil, nil
	}
	if isOpen(view) && date.Now(ctx).Sub(view.UpdatedAt) > summaryDeadline {
		view.Status, view.Error = models.SummaryFailed, new("Writing was interrupted. Try again.")
	}

	return view, nil
}

func isOpen(v *SummaryView) bool {
	return v.Status == models.SummaryQueued || v.Status == models.SummaryRunning
}

func sameFacts(a, b *models.SummaryFacts) bool {
	if b == nil {
		return false
	}
	left, errA := json.Marshal(a)
	right, errB := json.Marshal(b)

	return errA == nil && errB == nil && string(left) == string(right)
}

// StartSummary stores the request with its facts. It returns nil when the same one is already being written.
func StartSummary(ctx context.Context, user *models.User, about SummarySubject, facts *models.SummaryFacts) (*models.AISummary, error) {
	current, err := CurrentSummary(ctx, about, facts)
	if err != nil {
		return nil, err
	}
	if current != nil && isOpen(current) && !current.Outdated {
		return nil, nil
	}
	summary := models.AISummary{
		PatientID: about.PatientID, GroupBy: about.GroupBy, Scope: about.Scope, RequestedBy: &user.ID,
		Status: models.SummaryQueued, Model: services.From(ctx).Ollama.Model, Facts: db.JSON[models.SummaryFacts]{V: *facts},
	}

	return &summary, model.Create(ctx, &summary)
}

// WriteSummary asks the local model and keeps the best of a few attempts: the one with the fewest sentences the
// facts do not support. Unsupported sentences are never stored.
func WriteSummary(ctx context.Context, summary *models.AISummary) error {
	if err := model.Update(ctx, summary, db.Values{"status": models.SummaryRunning}); err != nil {
		return err
	}
	draft, err := draftSummary(ctx, &summary.Facts.V)
	if err != nil {
		message := err.Error()
		return model.Update(ctx, summary, db.Values{"status": models.SummaryFailed, "error": message})
	}

	return model.Update(ctx, summary, db.Values{
		"status": models.SummaryDone, "error": nil, "overview": draft.overview, "removed": draft.removed,
		"key_measures": db.NewJSON(draft.measures),
	})
}

type summaryDraft struct {
	overview string
	measures []string
	removed  int
}

func draftSummary(ctx context.Context, facts *models.SummaryFacts) (*summaryDraft, error) {
	ollama := services.From(ctx).Ollama
	system, question, schema := summaryPrompt(facts)
	var best *summaryDraft
	for seed := range summaryAttempts {
		var answer struct {
			Overview    string   `json:"overview"`
			KeyMeasures []string `json:"key_measures"`
		}
		if err := ollama.Ask(ctx, system, question, schema, seed+1, &answer); err != nil {
			return nil, err
		}
		overview, removed := CheckOverview(facts, answer.Overview)
		if overview == "" {
			continue
		}
		if best == nil || removed < best.removed {
			best = &summaryDraft{overview: overview, measures: keyMeasures(facts, answer.KeyMeasures), removed: removed}
		}
		if removed == 0 {
			break
		}
	}
	if best == nil {
		return nil, errors.New("The model's text did not match the data, so it was discarded. Try again.")
	}

	return best, nil
}

func isComparison(facts *models.SummaryFacts) bool {
	return len(facts.Measures) > 0 && len(facts.Measures[0].Medians) > 0
}

// keyMeasures keeps the known labels the model picked. A comparison shows all of its measures, already ranked.
func keyMeasures(facts *models.SummaryFacts, picked []string) []string {
	out := []string{}
	for _, m := range facts.Measures {
		if isComparison(facts) || slices.Contains(picked, m.Label) {
			out = append(out, m.Label)
		}
	}

	return out
}

const summaryRules = `You write short overviews of sleep-study results for a sleep clinician. The facts you are given are all you know.
Rules:
- State only what the facts state, in the same words where you can.
- Do not write measured values. They are shown next to your text.
- Do not judge a result (no "low", "high", "normal", "poor") unless a flag says it.
- No diagnosis, cause, risk, history, treatment or advice. No "significant": no statistical test was run.
- Plain, complete sentences. No lists.`

func summaryPrompt(facts *models.SummaryFacts) (system, question string, schema map[string]any) {
	properties := map[string]any{"overview": map[string]any{"type": "string"}}
	required := []string{"overview"}
	var b strings.Builder

	if isComparison(facts) {
		wording := "a higher median"
		if len(facts.Columns) > 2 {
			wording = "the highest or the lowest median"
		}
		system = summaryRules + "\n- Each sentence names one group first, then says which measures have " + wording + " in it. Write one sentence for each group and say each difference once.\n- Write group and measure names exactly as given."
		b.WriteString("Groups:\n")
		for _, c := range facts.Columns {
			fmt.Fprintf(&b, "- %s, %s\n", c.Label, c.Detail)
		}
		b.WriteString("Measures:\n")
		for _, m := range facts.Measures {
			high, low := slices.Index(m.Medians, slices.Max(m.Medians)), slices.Index(m.Medians, slices.Min(m.Medians))
			if len(facts.Columns) == 2 {
				fmt.Fprintf(&b, "- %s: higher median in %s\n", m.Label, facts.Columns[high].Label)
			} else {
				fmt.Fprintf(&b, "- %s: highest median in %s, lowest in %s\n", m.Label, facts.Columns[high].Label, facts.Columns[low].Label)
			}
		}
		b.WriteString("\nWrite \"overview\": one sentence for each group on how it differs in these measures.")
	} else {
		system = summaryRules
		if len(facts.Columns) > 1 {
			system += "\n- Each sentence is about one night and names it, such as \"On night 1\". Cover every night. Never compare nights."
		}
		if facts.Person != "" {
			fmt.Fprintf(&b, "Patient: %s\n", facts.Person)
		}
		labels := []string{}
		for i, c := range facts.Columns {
			fmt.Fprintf(&b, "%s, %s\nFlags:\n", c.Label, c.Detail)
			for _, f := range c.Flags {
				fmt.Fprintf(&b, "- %s\n", f.Text)
			}
			if len(c.Flags) == 0 {
				b.WriteString("- none\n")
			}
			b.WriteString("Measures: ")
			for _, m := range facts.Measures {
				fmt.Fprintf(&b, "%s %s %s; ", m.Label, m.Values[i], m.Unit)
			}
			b.WriteString("\n")
		}
		for _, m := range facts.Measures {
			labels = append(labels, m.Label)
		}
		b.WriteString("\nWrite \"overview\": 2 to 4 sentences on what the flags show. Then \"key_measures\": the 4 to 6 measures a clinician should look at first.")
		properties["key_measures"] = map[string]any{
			"type": "array", "items": map[string]any{"type": "string", "enum": labels}, "minItems": min(4, len(labels)), "maxItems": 6,
		}
		required = append(required, "key_measures")
	}

	return system, b.String(), map[string]any{"type": "object", "properties": properties, "required": required}
}
