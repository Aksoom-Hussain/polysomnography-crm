// Package hypnogram reads sleep staging that was scored in other software and lays it on a recording's 30 s epochs.
package hypnogram

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"app/support/edf"
)

const (
	epochSeconds = 30
	unscored     = "UNS"
	day          = 24 * 60 * 60
)

// Night is the recording the staging belongs to. Start is its wall-clock start, zero when unknown.
type Night struct {
	Start   time.Time
	Seconds float64
}

type Staging struct {
	Format string
	Stages []string // one per epoch of the recording; UNS where the file has no stage
}

func (s Staging) Scored() int {
	n := 0
	for _, stage := range s.Stages {
		if stage != unscored {
			n++
		}
	}

	return n
}

// span is one stage from start to end, in seconds from the start of the recording.
type span struct {
	start, end float64
	stage      string
}

// Parse recognises EDF+ annotations, a SOMNOmedics DOMINO sleep profile, and one stage per line or CSV row. Its
// errors are written for the person who chose the file.
func Parse(data []byte, night Night) (Staging, error) {
	var (
		format string
		spans  []span
		err    error
	)
	if len(data) > 256 && strings.HasPrefix(string(data[192:]), "EDF+") {
		format = "EDF+ annotations"
		spans, err = fromEDF(data, night)
	} else {
		lines := textLines(data)
		if rows := profileRows(lines); len(rows) > 0 {
			format = "DOMINO sleep profile"
			spans, err = fromProfile(lines, rows, night)
		} else {
			format = "stage list"
			spans, err = fromList(lines, night)
		}
	}
	if err != nil {
		return Staging{}, err
	}

	out := Staging{Format: format, Stages: onEpochs(spans, night.epochs())}
	if out.Scored() == 0 {
		return Staging{}, errors.New("No sleep stages in this file fall inside the recording.")
	}

	return out, nil
}

func (n Night) epochs() int { return int(n.Seconds / epochSeconds) }

// onEpochs gives each epoch the stage at its middle, which is the stage that covers most of it (AASM majority rule)
// also when the file's epochs start a few seconds off the recording's.
func onEpochs(spans []span, epochs int) []string {
	stages := slices.Repeat([]string{unscored}, epochs)
	for _, s := range spans {
		first := max(int(math.Ceil((s.start-epochSeconds/2)/epochSeconds)), 0)
		for i := first; i < epochs && float64(i*epochSeconds+epochSeconds/2) < s.end; i++ {
			stages[i] = s.stage
		}
	}

	return stages
}

func fromEDF(data []byte, night Night) ([]span, error) {
	in := bytes.NewReader(data)
	h, err := edf.ReadHeader(in, int64(len(data)))
	if err != nil {
		return nil, errors.New("This EDF+ file is damaged or incomplete.")
	}
	notes, err := edf.ReadAnnotations(in, h)
	if err != nil {
		return nil, errors.New("This EDF+ file is damaged or incomplete.")
	}

	var spans []span
	end := 0.0
	for _, n := range notes {
		name, ok := strings.CutPrefix(strings.ToLower(n.Text), "sleep stage ")
		if !ok {
			continue
		}
		duration := n.Duration
		if duration == 0 {
			duration = epochSeconds
		}
		spans = append(spans, span{n.Onset, n.Onset + duration, stageOf(name)})
		end = max(end, n.Onset+duration)
	}
	if len(spans) == 0 {
		return nil, errors.New("This EDF+ file has no \"Sleep stage\" annotations.")
	}

	start, err := time.Parse("02.01.06 15.04.05", h.StartDate+" "+h.StartTime)
	offset := start.Sub(night.Start).Seconds()
	switch {
	case err == nil && !night.Start.IsZero() && math.Abs(offset) < day:
		for i := range spans {
			spans[i].start += offset
			spans[i].end += offset
		}
	case math.Abs(end-night.Seconds) > 2*epochSeconds:
		// A de-identified date can't be compared, so only a file of the same length is taken as the same night.
		return nil, errors.New("This staging has a different date and length from the recording. Choose the file for this night.")
	}

	return spans, nil
}

var (
	profileRow = regexp.MustCompile(`^(?:\d{1,4}[./-]\d{1,2}[./-]\d{1,4}\s+)?(\d{1,2}):(\d{2}):(\d{2})(?:[.,]\d+)?\s*;\s*([^;]+?)\s*;?$`)
	headerRate = regexp.MustCompile(`(?i)^(?:rate|epoch length)\s*:\s*(\d+)\s*s`)
	headerDate = regexp.MustCompile(`(?i)^start ?time\s*:\s*(\d{1,2})([./-])(\d{1,2})[./-](\d{4})\b`)
)

type profileEntry struct {
	clock int // seconds of the day
	stage string
}

func profileRows(lines []string) []profileEntry {
	var rows []profileEntry
	for _, line := range lines {
		if m := profileRow.FindStringSubmatch(line); m != nil {
			h, _ := strconv.Atoi(m[1])
			min, _ := strconv.Atoi(m[2])
			s, _ := strconv.Atoi(m[3])
			rows = append(rows, profileEntry{h*3600 + min*60 + s, stageOf(m[4])})
		}
	}

	return rows
}

// fromProfile places each row by its clock time, because a profile often starts later than the recording.
func fromProfile(lines []string, rows []profileEntry, night Night) ([]span, error) {
	if err := checkNight(lines, night); err != nil {
		return nil, err
	}
	length := float64(epochSeconds)
	for _, line := range lines {
		if m := headerRate.FindStringSubmatch(line); m != nil {
			if seconds, _ := strconv.Atoi(m[1]); seconds > 0 {
				length = float64(seconds)
			}
		}
	}

	origin := night.Start.Hour()*3600 + night.Start.Minute()*60 + night.Start.Second()
	at := rows[0].clock - origin
	switch { // the nearest time of day, before or after the recording's start
	case at <= -day/2:
		at += day
	case at > day/2:
		at -= day
	}
	spans := make([]span, len(rows))
	for i, r := range rows {
		if i > 0 {
			step := (r.clock - rows[i-1].clock + day) % day
			at += step
			spans[i-1].end = min(spans[i-1].end, float64(at))
		}
		spans[i] = span{float64(at), float64(at) + length, r.stage}
	}

	return spans, nil
}

// checkNight refuses a file with clock times that can't be lined up with the recording, or that is from another night.
func checkNight(lines []string, night Night) error {
	if night.Start.IsZero() {
		return errors.New("The recording has no start time, so a file with clock times can't be lined up with it.")
	}
	for _, line := range lines {
		m := headerDate.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		// DOMINO writes the date the way Windows is set up: with slashes the month may come first.
		layouts := []string{"2.1.2006"}
		if m[2] == "/" {
			layouts = append(layouts, "1.2.2006")
		}
		var started time.Time
		for _, layout := range layouts {
			date, err := time.Parse(layout, m[1]+"."+m[3]+"."+m[4])
			if err != nil {
				continue
			}
			// One day of slack: the file may begin after midnight.
			if math.Abs(date.Sub(night.Start.Truncate(day*time.Second)).Hours()) <= 24 {
				return nil
			}
			if started.IsZero() {
				started = date
			}
		}
		if !started.IsZero() {
			return fmt.Errorf("This file is from %s, not from this night.", started.Format("2 January 2006"))
		}
	}

	return nil
}

// fromList reads one stage per epoch from the start of the recording. Without times the only proof that it belongs
// to this recording is its length, so that has to match.
func fromList(lines []string, night Night) ([]span, error) {
	column, separator := 0, ""
	if len(lines) > 0 {
		for _, sep := range []string{",", ";", "\t"} {
			cells := cells(lines[0], sep)
			if i := slices.IndexFunc(cells, func(c string) bool {
				return slices.Contains([]string{"stage", "sleep_stage", "sleep stage"}, strings.ToLower(c))
			}); i >= 0 {
				column, separator, lines = i, sep, lines[1:]
				break
			}
		}
	}

	names := make([]string, len(lines))
	for i, line := range lines {
		names[i] = line
		if separator != "" {
			row := cells(line, separator)
			if column >= len(row) {
				return nil, fmt.Errorf("Row %d has no stage.", i+1)
			}
			names[i] = row[column]
		}
	}
	if slices.Contains(names, "4") && !slices.Contains(names, "5") {
		return nil, errors.New("This file uses the number 4 but not 5, so 4 could mean REM or stage 4. Use stage names (W, N1, N2, N3, R).")
	}
	if n := night.epochs(); len(names) < n-1 || len(names) > n+1 {
		return nil, fmt.Errorf("This file has %d rows, but the recording has %d epochs of 30 s. A list without clock times must cover the whole recording.", len(names), n)
	}

	spans := make([]span, len(names))
	for i, name := range names {
		spans[i] = span{float64(i * epochSeconds), float64((i + 1) * epochSeconds), stageOf(name)}
	}

	return spans, nil
}

func cells(line, separator string) []string {
	out := strings.Split(line, separator)
	for i := range out {
		out[i] = strings.Trim(strings.TrimSpace(out[i]), `"`)
	}

	return out
}

// stageOf reads AASM, Rechtschaffen and Kales, and German DOMINO names. Anything else, such as movement or
// artifact, is left unscored.
func stageOf(name string) string {
	switch strings.ToUpper(strings.TrimSpace(name)) {
	case "W", "WAKE", "WACH", "0":
		return "WAKE"
	case "N1", "S1", "1", "STADIUM 1":
		return "N1"
	case "N2", "S2", "2", "STADIUM 2":
		return "N2"
	case "N3", "S3", "3", "N4", "S4", "4", "STADIUM 3", "STADIUM 4":
		return "N3"
	case "R", "REM", "5":
		return "REM"
	}

	return unscored
}

// textLines decodes UTF-8, UTF-16 or Windows (ANSI) text and drops blank lines at the ends.
func textLines(data []byte) []string {
	text := string(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
	if order := byteOrder(data); order != nil {
		units := make([]uint16, (len(data)-2)/2)
		for i := range units {
			units[i] = order.Uint16(data[2+2*i:])
		}
		text = string(utf16.Decode(units))
	} else if !utf8.ValidString(text) {
		runes := make([]rune, len(text))
		for i := range len(text) {
			runes[i] = rune(text[i])
		}
		text = string(runes)
	}

	lines := strings.Split(strings.TrimSpace(text), "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}

	return lines
}

func byteOrder(data []byte) binary.ByteOrder {
	switch {
	case bytes.HasPrefix(data, []byte{0xff, 0xfe}):
		return binary.LittleEndian
	case bytes.HasPrefix(data, []byte{0xfe, 0xff}):
		return binary.BigEndian
	}

	return nil
}
