package actions

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// StudyLinks gives a nap study its linked overnight study and the overnight studies of the same patient it may
// link to, and an overnight study the nap studies linked to it. Only for roles that see identity.
func StudyLinks(ctx context.Context, study *models.Study) (map[string]any, error) {
	if !study.IsNapStudy() {
		naps, err := model.Query[models.Study]().WhereEq("overnight_study_id", study.ID).OrderBy("id").Get(ctx)
		if err != nil {
			return nil, err
		}
		linked := make([]models.LinkedStudy, len(naps))
		for i := range naps {
			linked[i] = naps[i].Linked()
		}
		return map[string]any{"napStudies": linked}, nil
	}

	candidates, err := OvernightCandidates(ctx, study)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"overnightCandidates": candidates, "overnightStudy": nil}
	for _, c := range candidates {
		if study.OvernightStudyID != nil && c.ID == *study.OvernightStudyID {
			out["overnightStudy"] = c
		}
	}

	return out, nil
}

// OvernightCandidates are the patient's overnight studies. Patient fields are encrypted, so matching happens here.
// ponytail: decrypts every overnight study; add a patient key column if the study count reaches the thousands.
func OvernightCandidates(ctx context.Context, study *models.Study) ([]models.LinkedStudy, error) {
	overnight, err := model.Query[models.Study]().
		WhereNotIn("study_type", models.NapStudyTypes).
		WhereNe("id", study.ID).
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	out := []models.LinkedStudy{}
	for i := range overnight {
		if overnight[i].SamePatient(study) {
			out = append(out, overnight[i].Linked())
		}
	}

	return out, nil
}
