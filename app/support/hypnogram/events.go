package hypnogram

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Event groups. A file holds one group, and its list replaces the automatic events of that group.
const (
	Respiratory  = "respiratory"
	Desaturation = "desaturation"
	LegMovement  = "plm"
	Arousal      = "arousal"
)

type Event struct {
	Type            string
	Start, Duration float64 // seconds from the start of the recording
}

// Events is one DOMINO event list. Skipped counts rows the analysis has no use for, such as flow limitations, and
// Outside those before or after the recording.
type Events struct {
	Group            string
	Events           []Event
	Skipped, Outside int
}

const ignored = "-"

// The names are DOMINO's own, in English and German; matching ignores case.
var eventNames = map[string]map[string]string{
	Respiratory: {
		"obstructive apnea": "obstructive_apnea", "obstructive apnoea": "obstructive_apnea", "obstruktive apnoe": "obstructive_apnea",
		"central apnea": "central_apnea", "central apnoea": "central_apnea", "zentrale apnoe": "central_apnea",
		"mixed apnea": "mixed_apnea", "mixed apnoea": "mixed_apnea", "mixed apnoe": "mixed_apnea", "gemischte apnoe": "mixed_apnea",
		"apnea": "apnea", "apnoea": "apnea", "apnoe": "apnea",
		"hypopnea": "hypopnea", "hypopnoea": "hypopnea", "hypopnoe": "hypopnea",
		"obstructive hypopnea": "hypopnea", "obstructive hypopnoea": "hypopnea", "obstruktive hypopnoe": "hypopnea",
		"central hypopnea": "hypopnea", "central hypopnoea": "hypopnea", "zentrale hypopnoe": "hypopnea",
		"flow limitation": ignored, "limitation": ignored, "rera": ignored, "body event": ignored, "body": ignored,
		"flusslimitationen": ignored, "körperlage event": ignored,
	},
	Desaturation: {
		"desaturation": "desaturation", "entsaettigung": "desaturation", "entsättigung": "desaturation",
		"body position desaturation": ignored, "bodyentsaettigung": ignored, "hypoxic burden": ignored,
		"körperlage entsättigung": ignored,
	},
	LegMovement: {
		"p-marker": "plm",
		"i-marker": ignored, "lm resp": ignored, "i-resp-marker": ignored, "lm body position": ignored, "body-marker": ignored,
		"lm-resp": ignored, "lm-körperlage": ignored,
	},
	Arousal: {"arousal": "arousal", "arousal eeg": "arousal", "ma": "arousal", "ma eeg": "arousal"},
}

var (
	eventRow = regexp.MustCompile(`^(?:\d{1,4}[./-]\d{1,2}[./-]\d{1,4}\s+)?(\d{1,2}):(\d{2}):(\d{2}(?:[.,]\d+)?)\s*-\s*(?:\d{1,4}[./-]\d{1,2}[./-]\d{1,4}\s+)?(\d{1,2}):(\d{2}):(\d{2}(?:[.,]\d+)?)\s*;[^;]*;\s*([^;]+?)\s*(?:;.*)?$`)
	signalID = regexp.MustCompile(`(?i)^signal ?id\s*:\s*(\S+)`)
	// Classified arousals name their cause and, in brackets, the channel that showed them.
	arousalName = regexp.MustCompile(`^(?:.+ )?(?:arousal|ma)(?: \((eeg|emg|autonomic|autonom)\))?$`)
)

// IsEventList tells a DOMINO event list from a file of sleep stages.
func IsEventList(data []byte) bool {
	for _, line := range textLines(data) {
		if eventRow.MatchString(line) || strings.HasPrefix(strings.ToLower(line), "signal type: impuls") {
			return true
		}
	}

	return false
}

// ParseEvents reads the text DOMINO writes for flow, SpO2, PLM and arousal events. An event name it does not know is
// an error: leaving it out unseen would lower an index.
func ParseEvents(data []byte, night Night) (Events, error) {
	lines := textLines(data)
	if err := checkNight(lines, night); err != nil {
		return Events{}, err
	}
	group, err := groupOf(lines)
	if err != nil {
		return Events{}, err
	}

	out, rows := Events{Group: group}, 0
	origin := clockSeconds(strconv.Itoa(night.Start.Hour()), strconv.Itoa(night.Start.Minute()), strconv.Itoa(night.Start.Second()))
	for _, line := range lines {
		m := eventRow.FindStringSubmatch(line)
		if m == nil {
			if rows > 0 && line != "" {
				return Events{}, fmt.Errorf("This event list has a line that can't be read: %q.", line)
			}
			continue
		}
		rows++
		kind, known := eventType(group, m[7])
		if !known {
			return Events{}, fmt.Errorf("The event name %q is not known. Export the list from DOMINO in English or German.", m[7])
		}
		if kind == ignored {
			out.Skipped++
			continue
		}
		start := clockSeconds(m[1], m[2], m[3])
		at, length := wrap(start-origin), wrap(clockSeconds(m[4], m[5], m[6])-start)
		if length == 0 || at+length > night.Seconds {
			out.Outside++
			continue
		}
		out.Events = append(out.Events, Event{Type: kind, Start: at, Duration: length})
	}
	if rows == 0 {
		return Events{}, errors.New("This event list is empty. Score the events in DOMINO before exporting them.")
	}
	if len(out.Events) == 0 && out.Outside > 0 {
		return Events{}, errors.New("No events in this file fall inside the recording.")
	}

	return out, nil
}

func groupOf(lines []string) (string, error) {
	for _, line := range lines {
		m := signalID.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		analysis, channel, _ := strings.Cut(strings.ToLower(m[1]), `\`)
		switch {
		case strings.HasPrefix(analysis, "flowd"):
			return Respiratory, nil
		case analysis == "spo2":
			return Desaturation, nil
		case analysis == "plm" && (channel == "" || channel == "plm"):
			return LegMovement, nil
		case analysis == "plm":
			return "", errors.New("This list covers one leg only. Export the combined PLM events.")
		case analysis == "korrelationma", analysis == "schlaffft" && channel == "ma", analysis == "sleepki" && channel == "arousal":
			return Arousal, nil
		}

		return "", fmt.Errorf("Events of %q are not used here. Choose DOMINO's flow, SpO2, PLM or arousal events.", m[1])
	}

	return "", errors.New("This event list has no \"Signal ID\" line, so its kind is unknown. Export it from DOMINO again.")
}

func eventType(group, name string) (string, bool) {
	name = strings.ToLower(name)
	if kind, ok := eventNames[group][name]; ok {
		return kind, true
	}
	if group != Arousal {
		return "", false
	}
	if name == "arousal emg" || name == "ma emg" {
		return ignored, true
	}
	m := arousalName.FindStringSubmatch(name)
	if m == nil {
		return "", false
	}
	// V.A.1 defines an arousal by an EEG shift, so those seen only in the EMG or the pulse are left out.
	if m[1] != "" && m[1] != "eeg" {
		return ignored, true
	}

	return Arousal, true
}

func clockSeconds(h, m, s string) float64 {
	hours, _ := strconv.Atoi(h)
	minutes, _ := strconv.Atoi(m)
	seconds, _ := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)

	return float64(hours*3600+minutes*60) + seconds
}

// wrap turns a difference of clock times into seconds later, across midnight.
func wrap(seconds float64) float64 {
	if seconds < 0 {
		return seconds + day
	}

	return seconds
}
