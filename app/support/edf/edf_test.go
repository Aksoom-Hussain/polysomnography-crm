package edf

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFixture(t *testing.T) string {
	t.Helper()

	pad := func(s string, n int) string { return fmt.Sprintf("%-*s", n, s) }
	var b bytes.Buffer
	b.WriteString(pad("0", 8))
	b.WriteString(pad("MCH-0234567 F 02-MAY-1951 Jane_Doe", 80))
	b.WriteString(pad("Startdate 02-MAR-2002 PSG-1234/2002 NN Telemetry03", 80))
	b.WriteString("02.03.02" + "22.15.00")
	b.WriteString(pad("768", 8) + pad("EDF+C", 44) + pad("2", 8) + pad("1", 8) + pad("2", 4))
	widths := []int{16, 80, 8, 8, 8, 8, 8, 80, 8, 32}
	cols := [][2]string{
		{"EEG C3-M2", AnnotationLabel}, {"AgAgCl", ""}, {"uV", ""},
		{"-100", "-1"}, {"100", "1"}, {"-32768", "-32768"}, {"32767", "32767"},
		{"HP:0.3Hz", ""}, {"4", "16"}, {"", ""},
	}
	for i, col := range cols {
		b.WriteString(pad(col[0], widths[i]) + pad(col[1], widths[i]))
	}

	for record := range 2 {
		for j := range 4 {
			_ = binary.Write(&b, binary.LittleEndian, int16((record*4+j)*1000))
		}
		tal := fmt.Sprintf("+%d\x14\x14\x00", record)
		if record == 1 {
			tal += "+1.5\x14JANE doe moved\x14\x00"
		}
		b.WriteString(tal + strings.Repeat("\x00", 32-len(tal)))
	}

	path := filepath.Join(t.TempDir(), "in.edf")
	if err := os.WriteFile(path, b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestReadHeader(t *testing.T) {
	h, err := ReadFile(writeFixture(t))
	if err != nil {
		t.Fatal(err)
	}

	if h.Records != 2 || len(h.Signals) != 2 || h.Signals[0].SampleRate != 4 || !h.Signals[1].IsAnnotation() {
		t.Fatalf("unexpected header: %+v", h)
	}
	if id := h.Identity(); id.Name != "Jane Doe" || id.Code != "MCH-0234567" || id.Birthdate != "02-MAY-1951" {
		t.Fatalf("unexpected identity: %+v", id)
	}
}

func TestReadWindowEnvelope(t *testing.T) {
	w, err := ReadWindow(writeFixture(t), 0, 0.5, 1, 2, nil)
	if err != nil {
		t.Fatal(err)
	}

	scale := 200.0 / 65535
	want := func(d int) float64 { return (float64(d)+32768)*scale - 100 }
	if len(w.Min) != 2 || w.Min[0] != want(2000) || w.Max[0] != want(3000) || w.Max[1] != want(5000) {
		t.Fatalf("unexpected window: %+v", w)
	}

	if _, err := ReadWindow(writeFixture(t), 1, 0, 1, 2, nil); err == nil {
		t.Fatal("annotation channel must not be readable as a trace")
	}
}

func TestReadWindowFiltersWithMarginButDrawsOnlyTheWindow(t *testing.T) {
	seen := 0
	w, err := ReadWindow(writeFixture(t), 0, 0.5, 1, 4, func(s Signal, samples []float64) {
		seen = len(samples)
		for i := range samples {
			samples[i] = float64(i)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	// 2 s at 4 Hz: the filter sees all 8 samples, the window starts at the third.
	if seen != 8 || len(w.Min) != 4 || w.Min[0] != 2 || w.Max[3] != 5 {
		t.Fatalf("filter saw %d samples, window %+v", seen, w)
	}
}

func TestDeidentify(t *testing.T) {
	src := writeFixture(t)
	dst := filepath.Join(t.TempDir(), "out.edf")

	sum, err := Deidentify(src, dst, "SUBJ-01")
	if err != nil || len(sum) != 64 {
		t.Fatalf("deidentify: %v %q", err, sum)
	}

	before, _ := os.ReadFile(src)
	after, _ := os.ReadFile(dst)
	if len(before) != len(after) {
		t.Fatalf("size changed: %d -> %d", len(before), len(after))
	}
	for _, leak := range []string{"Jane", "JANE", "Doe", "doe", "1951", "MCH-0234567", "PSG-1234", "02.03.02"} {
		if bytes.Contains(after, []byte(leak)) {
			t.Errorf("de-identified file still contains %q", leak)
		}
	}
	if !bytes.Contains(after, []byte("XXXX XXX moved")) {
		t.Error("annotation text was not kept around the masked name")
	}

	h, err := ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if h.Identity().Code != "SUBJ-01" || h.StartDate != "01.01.85" || h.StartTime != "22.15.00" {
		t.Fatalf("unexpected de-identified header: %+v", h)
	}
	if !bytes.Equal(before[768:768+8], after[768:768+8]) {
		t.Error("signal samples changed")
	}
}
