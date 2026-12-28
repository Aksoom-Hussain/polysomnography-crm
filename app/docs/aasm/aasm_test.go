package aasm

import "testing"

func TestSignalKindsAndTheirFilters(t *testing.T) {
	for label, want := range map[string]string{
		"C4:M1": "eeg", "F3-A2": "eeg", "EEG C3-M2": "eeg", "O2": "eeg", "E1:M2": "eog", "LOC1": "eog", "Chin 1": "emg",
		"PLM l": "emg", "ECG": "ecg", "Flow Th": "airflow_thermal", "Pressure Flow": "nasal_pressure", "RIP Thorax": "effort_belts",
		"Sum RIPs": "effort_belts", "Pressure Snore": "snore", "SPO2": "", "Pulse": "", "Pos.": "", "Activity": "", "Accu": "",
	} {
		if got := SignalKind(label); got != want {
			t.Errorf("%s: got %q, want %q", label, got, want)
		}
	}
	if f := DisplayFilter("eeg"); f != (Filter{0.3, 35}) {
		t.Errorf("EEG filter %+v", f)
	}
	if f := DisplayFilter("nasal_pressure"); f != (Filter{0, 100}) {
		t.Errorf("nasal pressure is DC-coupled, got %+v", f)
	}
	if SlowWaveUV() != 75 {
		t.Errorf("slow wave height %v", SlowWaveUV())
	}
	if f := DisplayFilter(""); f != (Filter{}) {
		t.Errorf("unknown signals are shown as recorded, got %+v", f)
	}
}
