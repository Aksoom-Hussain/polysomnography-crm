// Package aasm gives Go code the thresholds of the scoring manual knowledge base in this folder.
package aasm

import (
	_ "embed"
	"encoding/json"
	"regexp"
)

//go:embed aasm-v3.json
var manual []byte

// Filter is a recommended display filter (III.A) in Hz. 0 leaves that side open.
type Filter struct {
	Low  float64 `json:"low"`
	High float64 `json:"high"`
}

var filters, slowWaveUV = read()

// SlowWaveUV is the peak-to-peak height an EEG slow wave must reach to count towards N3.
func SlowWaveUV() float64 { return slowWaveUV }

func read() (map[string]Filter, float64) {
	var kb struct {
		Technical struct {
			Filters map[string]struct {
				Low  any `json:"lff"`
				High any `json:"hff"`
			} `json:"filters_hz"`
		} `json:"technical"`
		Bands struct {
			SlowWave struct {
				MinUV float64 `json:"min_p2p_uv"`
			} `json:"slow_wave"`
		} `json:"eeg_bands_hz"`
	}
	if err := json.Unmarshal(manual, &kb); err != nil {
		panic("aasm: " + err.Error())
	}

	out := map[string]Filter{}
	for kind, f := range kb.Technical.Filters {
		// "DC" and other words mean no filter on that side.
		low, _ := f.Low.(float64)
		high, _ := f.High.(float64)
		out[kind] = Filter{low, high}
	}

	return out, kb.Bands.SlowWave.MinUV
}

var kinds = []struct {
	kind  string
	label *regexp.Regexp
}{
	{"eog", regexp.MustCompile(`(?i)^(eog\b|e[12]\b|[lr]oc)`)},
	{"emg", regexp.MustCompile(`(?i)^(emg|chin|plm|leg|lat\b|rat\b)`)},
	{"ecg", regexp.MustCompile(`(?i)^(ecg|ekg)`)},
	{"eeg", regexp.MustCompile(`(?i)^(eeg\b|(fp|f|c|p|o|t|a|m)[0-9z]{1,2}\b)`)},
	{"airflow_thermal", regexp.MustCompile(`(?i)^(flow th|therm|oronasal|airflow)`)},
	{"effort_belts", regexp.MustCompile(`(?i)(rip|thorax|abdomen)`)},
	{"nasal_pressure", regexp.MustCompile(`(?i)^(pressure flow|nasal|pflow|flow$)`)},
	{"snore", regexp.MustCompile(`(?i)snore`)},
}

// SignalKind names the kind of signal a channel label stands for, as in the manual's filter table; "" when unknown.
func SignalKind(label string) string {
	for _, k := range kinds {
		if k.label.MatchString(label) {
			return k.kind
		}
	}

	return ""
}

// DisplayFilter is the recommended filter for a kind of signal.
func DisplayFilter(kind string) Filter { return filters[kind] }
