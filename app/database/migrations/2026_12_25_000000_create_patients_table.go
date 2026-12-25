package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/actions"
	"app/models"
)

func createPatientsTable(ctx context.Context) error {
	err := schema.Create(ctx, "patients", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.Text("name")
		table.Text("hospital_code")
		table.Text("birthdate")
		table.Text("sex")
		table.Timestamps()
	})
	if err != nil {
		return err
	}
	err = schema.Alter(ctx, "studies", func(table *schema.Blueprint) {
		table.ForeignID("patient_id").Nullable().References("patients").NullOnDelete()
		table.Index("patient_id")
	})
	if err != nil {
		return err
	}

	// Recordings imported before profiles existed. Ids first, so a fresh database never loads the Study model here.
	ids, err := db.Select[int64](ctx, "select id from studies order by id")
	if err != nil {
		return err
	}
	for _, id := range ids {
		study, err := model.Find[models.Study](ctx, id)
		if err != nil {
			return err
		}
		if err := actions.AssignPatient(ctx, &study); err != nil {
			return err
		}
	}

	return nil
}
