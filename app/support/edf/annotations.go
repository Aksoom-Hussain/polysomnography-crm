package edf

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Annotation is one EDF+ note, with its onset in seconds from the start of the file.
type Annotation struct {
	Onset    float64
	Duration float64
	Text     string
}

// ReadAnnotations reads every note in the file's annotation signals. The empty notes that only keep a data
// record's time are left out.
func ReadAnnotations(in io.ReaderAt, h *Header) ([]Annotation, error) {
	var out []Annotation
	for i := range int64(h.Records) {
		for ch, s := range h.Signals {
			if !s.IsAnnotation() {
				continue
			}
			block := make([]byte, s.SamplesPerRecord*2)
			if _, err := in.ReadAt(block, int64(h.HeaderBytes)+i*h.recordBytes()+h.signalOffset(ch)); err != nil {
				return nil, fmt.Errorf("edf: read annotations of record %d: %w", i, err)
			}
			out = append(out, parseAnnotations(block)...)
		}
	}

	return out, nil
}

// parseAnnotations splits time-stamped lists: "+onset[\x15duration]\x14text\x14...\x14" ended by \x00.
func parseAnnotations(block []byte) []Annotation {
	var out []Annotation
	for list := range bytes.SplitSeq(block, []byte{0}) {
		parts := strings.Split(string(list), "\x14")
		if len(parts) < 2 {
			continue
		}
		onsetText, durationText, _ := strings.Cut(parts[0], "\x15")
		onset, err := strconv.ParseFloat(onsetText, 64)
		if err != nil {
			continue
		}
		duration, _ := strconv.ParseFloat(durationText, 64)
		for _, text := range parts[1:] {
			if text != "" {
				out = append(out, Annotation{Onset: onset, Duration: duration, Text: text})
			}
		}
	}

	return out
}
