package hypnogram

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// A ten-minute recording from 23:55:10.
var night = Night{Start: time.Date(2026, 10, 21, 23, 55, 10, 0, time.UTC), Seconds: 600}

func parse(t *testing.T, text string) Staging {
	t.Helper()
	s, err := Parse([]byte(text), night)
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func assertError(t *testing.T, text, want string) {
	t.Helper()
	if s, err := Parse([]byte(text), night); err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("got %v, %v; want an error with %q", s, err, want)
	}
}

func TestDominoProfileIsPlacedByClockTimeAcrossMidnight(t *testing.T) {
	head := "Signal ID: SchlafProfil\\profil\r\nStart Time: 21.10.2026 23:56:20\r\nRate: 30 s\r\n\r\n"
	s := parse(t, head+"23:56:20,000; Wach\r\n23:56:50,000; N1\r\n23:57:20,000; N2\r\n23:57:50,000; Bewegung\r\n00:00:20,000; Rem\r\n")

	want := slices.Repeat([]string{"UNS"}, 20)
	// 23:56:20 is 70 s in: its epoch runs 70-100 s and covers most of epoch 60-90 s.
	want[2], want[3], want[4], want[10] = "WAKE", "N1", "N2", "REM"
	if !slices.Equal(s.Stages, want) || s.Format != "DOMINO sleep profile" || s.Scored() != 4 {
		t.Fatalf("%+v", s)
	}

	assertError(t, strings.Replace(head, "21.10.2026", "14.10.2026", 1)+"23:56:20,000; N2\n", "14 October 2026")
	assertError(t, "09:00:00,000; N2\n09:00:30,000; N2\n", "inside the recording")
	if _, err := Parse([]byte("23:56:20; N2"), Night{Seconds: 600}); err == nil {
		t.Fatal("clock times need the recording's start time")
	}
}

func TestStageListsMustCoverTheRecording(t *testing.T) {
	rows := strings.Repeat("W\n", 5) + strings.Repeat("N2\n", 14) + "R\n"
	if s := parse(t, rows); s.Stages[4] != "WAKE" || s.Stages[5] != "N2" || s.Stages[19] != "REM" {
		t.Fatalf("%+v", s)
	}

	csv := "epoch,start,stage\n"
	for i := range 20 {
		csv += fmt.Sprintf("%d,%d,%d\n", i+1, i*30, []int{0, 1, 2, 3, 5}[i/4])
	}
	if s := parse(t, csv); s.Stages[0] != "WAKE" || s.Stages[12] != "N3" || s.Stages[19] != "REM" {
		t.Fatalf("%+v", s)
	}

	assertError(t, strings.Repeat("N2\n", 12), "12 rows")
	assertError(t, strings.Repeat("0\n2\n4\n4\n", 5), "could mean REM or stage 4")
	assertError(t, strings.Repeat("hello\n", 20), "inside the recording")
	assertError(t, "", "1 rows")
}

func TestUTF16Text(t *testing.T) {
	data := []byte{0xff, 0xfe}
	for _, c := range []byte(strings.Repeat("N2\r\n", 20)) {
		data = append(data, c, 0)
	}
	if s, err := Parse(data, night); err != nil || s.Scored() != 20 {
		t.Fatal(s, err)
	}
}

// scoringFile is an EDF+C file that holds only annotations.
func scoringFile(start, notes string) []byte {
	const samples = 200
	f := func(v any, width int) string { return fmt.Sprintf("%-*v", width, v) }
	head := f(0, 8) + f("X X X X", 80) + f("Startdate X X X X", 80) + start + f(512, 8) + f("EDF+C", 44) + f(1, 8) + f(1, 8) + f(1, 4)
	head += f("EDF Annotations", 16) + f("", 80) + f("", 8) + f(-1, 8) + f(1, 8) + f(-32768, 8) + f(32767, 8) + f("", 80) + f(samples, 8) + f("", 32)
	block := make([]byte, samples*2)
	copy(block, "+0\x14\x14\x00"+notes)

	return append([]byte(head), block...)
}

func TestEDFAnnotations(t *testing.T) {
	notes := "+0\x15120\x14Sleep stage W\x14\x00+120\x15450\x14Sleep stage 2\x14\x00+200\x153\x14EEG arousal\x14\x00+570\x1530\x14Sleep stage R\x14\x00"
	check := func(data []byte, first int) {
		t.Helper()
		s, err := Parse(data, night)
		if err != nil {
			t.Fatal(err)
		}
		if s.Format != "EDF+ annotations" || s.Stages[first] != "WAKE" || s.Stages[first+4] != "N2" {
			t.Fatalf("%+v", s)
		}
	}
	check(scoringFile("21.10.2623.55.10", notes), 0)
	check(scoringFile("21.10.2623.56.10", notes), 2) // scored from a minute into the recording
	check(scoringFile("01.01.8500.00.00", notes), 0) // de-identified, same length

	if _, err := Parse(scoringFile("01.01.8500.00.00", "+0\x15120\x14Sleep stage W\x14\x00"), night); err == nil || !strings.Contains(err.Error(), "different date") {
		t.Fatal(err)
	}
	if _, err := Parse(scoringFile("21.10.2623.55.10", "+0\x153\x14EEG arousal\x14\x00"), night); err == nil {
		t.Fatal("no stages")
	}
}
