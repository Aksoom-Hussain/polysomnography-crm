package feature_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/process"
	"go.laravel.com/processtest"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestComparisonRunsTheProtocolTestsAfterThePage(t *testing.T) {
	client := tests.New(t)
	clinician := userWithRole(t, client, models.Clinician)
	for i, ahi := range []float64{6, 8, 10, 40, 50, 60} {
		s := study(t, client, true, true)
		analysis := fmt.Sprintf(`{"stats":{"TST":%v},"respiratory":{"ahi":%v,"severity":%q}}`, 300+i, ahi, []string{"mild", "severe"}[i/3])
		if err := model.Update(client.Context(), &s, db.Values{
			"subject_code": fmt.Sprintf("PSG-T%d", i), "patient_code": crypt.NewEncrypted(fmt.Sprintf("T%d", i)),
			"analysis": db.NewJSON(json.RawMessage(analysis)),
		}); err != nil {
			t.Fatal(err)
		}
		if err := actions.AssignPatient(client.Context(), &s); err != nil {
			t.Fatal(err)
		}
	}

	var input string
	fails := false
	processtest.New(client).Respond("*group_tests.py*", processtest.AnswerFunc(func(cmd *process.Command) processtest.Answer {
		input = cmd.Input
		if fails {
			return processtest.Result{ExitCode: 1, ErrorOutput: "no scipy"}
		}
		return processtest.Result{Output: `{"measures":{"tst_min":{"p":0.1,"groups":[1,3]}},"correlations":{}}`}
	}))

	page := client.ActingAs(&clinician).Get("/comparison?group_by=severity").AssertDeferred("tests")
	page.LoadDeferredProps().
		AssertProp("tests.failed", false).
		AssertProp("tests.groups.3", "severe").
		AssertProp("tests.measures.tst_min.p", 0.1)
	client.AssertDatabaseCount("audit_logs", 1) // one view, though the page asks twice

	var sent struct {
		Measures map[string][][]float64 `json:"measures"`
	}
	if err := json.Unmarshal([]byte(input), &sent); err != nil {
		t.Fatal(err, input)
	}
	if got := sent.Measures["tst_min"]; len(got) != 4 || len(got[1]) != 3 || len(got[3]) != 3 {
		t.Fatalf("groups sent: %v", got)
	}
	if _, circular := sent.Measures["ahi"]; circular {
		t.Fatal("AHI defines the severity groups, so testing it proves nothing")
	}
	if strings.Contains(input, "PSG-") || strings.Contains(input, "T0") {
		t.Fatal(errors.New("patients' codes must not reach the script"), input)
	}

	fails = true
	client.ActingAs(&clinician).Get("/comparison?group_by=severity").LoadDeferredProps().AssertProp("tests.failed", true)
}
