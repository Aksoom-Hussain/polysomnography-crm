package thesisexports

import (
	"encoding/csv"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	studies, err := actions.ResearchStudies(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	subjects, err := actions.Subjects(r, studies)
	if err != nil {
		return web.Fail(err)
	}

	var out strings.Builder
	w := csv.NewWriter(&out)
	header := make([]string, len(actions.Columns))
	for i, c := range actions.Columns {
		header[i] = c.Name
	}
	_ = w.Write(header)

	for i := range subjects {
		row := make([]string, len(actions.Columns))
		for j, c := range actions.Columns {
			row[j] = c.Cell(&subjects[i])
		}
		_ = w.Write(row)
		if err := actions.Audit(r, "study.thesis.exported", &subjects[i].Study); err != nil {
			return web.Fail(err)
		}
	}
	w.Flush()

	return web.Attachment("thesis-export-"+time.Now().Format("2006-01-02")+".csv", strings.NewReader(out.String()))
}
