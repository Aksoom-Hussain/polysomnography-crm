package hypnogram

import (
	"strings"
	"testing"
)

const flowHead = "Signal ID: FlowD\\flow\r\nStart Time: 21/10/2026 23:55:10\r\nUnit: s\r\nSignal Type: Impuls\r\n\r\n"

func events(t *testing.T, text string) Events {
	t.Helper()
	if !IsEventList([]byte(text)) {
		t.Fatal("not taken for an event list")
	}
	e, err := ParseEvents([]byte(text), night)
	if err != nil {
		t.Fatal(err)
	}

	return e
}

func TestDominoFlowEventsArePlacedByClockTime(t *testing.T) {
	e := events(t, flowHead+
		"23:56:10,246-23:56:22,246; 12;Hypopnea\r\n"+
		"23:59:50,000-00:00:10,500; 20;Obstructive Apnea\r\n"+
		"22.10.2026 00:01:10,000-00:01:25,000; 15;Zentrale Apnoe; N2\r\n"+
		"00:02:10,000-00:02:29,240; 19;Flow Limitation\r\n"+
		"23:55:00,000-23:55:09,000; 9;Hypopnea\r\n") // before the recording starts

	want := []Event{{"hypopnea", 60.246, 12}, {"obstructive_apnea", 280, 20.5}, {"central_apnea", 360, 15}}
	if e.Group != Respiratory || len(e.Events) != 3 || e.Skipped != 1 || e.Outside != 1 {
		t.Fatalf("%+v", e)
	}
	for i, w := range want {
		got := e.Events[i]
		if got.Type != w.Type || got.Start-w.Start > 1e-6 || w.Start-got.Start > 1e-6 || got.Duration-w.Duration > 1e-6 || w.Duration-got.Duration > 1e-6 {
			t.Errorf("event %d: got %+v, want %+v", i, got, w)
		}
	}
}

func TestDominoEventGroups(t *testing.T) {
	list := func(id, name string) string {
		return "Signal ID: " + id + "\nSignal Type: Impuls\n\n23:56:10,000-23:56:20,000; 10;" + name + "\n"
	}
	for _, c := range []struct{ id, name, group, kind string }{
		{`FlowDR\flow`, "Mixed Apnea", Respiratory, "mixed_apnea"},
		{`Spo2\SpO2_Analyse`, "Desaturation", Desaturation, "desaturation"},
		{`PLM\plm`, "P-Marker", LegMovement, "plm"},
		{`PLM\plm`, "I-Marker", LegMovement, ""}, // an isolated leg movement is not periodic
		{`KorrelationMA\MAK`, "Respiratory Arousal", Arousal, "arousal"},
		{`KorrelationMA\MAK`, "PLM Arousal (EEG)", Arousal, "arousal"},
		{`KorrelationMA\MAK`, "Arousal (Autonomic)", Arousal, ""}, // no EEG shift
		{`SchlafFFT\MA`, "Arousal EMG", Arousal, ""},
		{`FlowD\flow`, "Gemischte Apnoe", Respiratory, "mixed_apnea"},
		{`FlowD\flow`, "Flusslimitationen", Respiratory, ""},
		{`FlowD\flow`, "Körperlage Event", Respiratory, ""},
		{`Spo2\SpO2_Analyse`, "Körperlage Entsättigung", Desaturation, ""},
		{`PLM\plm`, "LM-Körperlage", LegMovement, ""},
		{`PLM\plm`, "LM-Resp", LegMovement, ""},
		{`KorrelationMA\MAK`, "Respiratorische Arousal (EEG)", Arousal, "arousal"},
	} {
		e := events(t, list(c.id, c.name))
		if e.Group != c.group || (c.kind == "") != (len(e.Events) == 0) || c.kind != "" && e.Events[0].Type != c.kind {
			t.Errorf("%s %s: %+v", c.id, c.name, e)
		}
	}

	for text, want := range map[string]string{
		list(`FlowD\flow`, "Apnée"):                   "not known", // never dropped in silence: the AHI would be too low
		list(`Snore\snore`, "Snore"):                  "not used here",
		list(`PLM\plm1`, "P-Marker"):                  "one leg",
		flowHead:                                      "empty",
		flowHead + "09:00:00-09:00:10; 10;Hypopnea\n": "inside the recording",
		strings.Replace(flowHead, "21/10", "14/10", 1) + "23:56:10-23:56:20; 10;Hypopnea\n": "14 October 2026",
		flowHead + "23:56:10-23:56:20; 10;Hypopnea\n23:57:10 Hypopnea\n":                    "can't be read",
	} {
		if e, err := ParseEvents([]byte(text), night); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("got %+v, %v; want an error with %q", e, err, want)
		}
	}
}

func TestProfileDatesFollowTheWindowsFormat(t *testing.T) {
	const rows = "\n23:56:20,000; Stadium 2\n"
	for _, start := range []string{"21/10/2026 23:56:20", "10/21/2026 11:56:20 PM", "21.10.2026 23:56:20"} {
		if s := parse(t, "Start Time: "+start+rows); s.Scored() != 1 || s.Stages[2] != "N2" {
			t.Errorf("%s: %+v", start, s)
		}
	}
	assertError(t, "Start Time: 14/10/2026 23:56:20"+rows, "14 October 2026")
	if IsEventList([]byte("Start Time: 21/10/2026 23:56:20" + rows)) {
		t.Fatal("a sleep profile is not an event list")
	}
}

func TestWindowsTextKeepsItsUmlauts(t *testing.T) {
	e := events(t, "Signal ID: Spo2\\SpO2_Analyse\r\nSignal Type: Impuls\r\n\r\n23:56:10,000-23:56:20,000; 10;Ents\xe4ttigung\r\n")
	if len(e.Events) != 1 || e.Events[0].Type != "desaturation" {
		t.Fatalf("%+v", e)
	}
}
