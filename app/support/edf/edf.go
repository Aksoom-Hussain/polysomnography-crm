// Package edf reads European Data Format (EDF/EDF+) recordings and writes
// de-identified copies of them.
package edf

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

const AnnotationLabel = "EDF Annotations"

type Signal struct {
	Label            string  `json:"label"`
	Transducer       string  `json:"transducer"`
	Unit             string  `json:"unit"`
	PhysicalMin      float64 `json:"physical_min"`
	PhysicalMax      float64 `json:"physical_max"`
	DigitalMin       int     `json:"digital_min"`
	DigitalMax       int     `json:"digital_max"`
	Prefilter        string  `json:"prefilter"`
	SamplesPerRecord int     `json:"samples_per_record"`
	SampleRate       float64 `json:"sample_rate"`
}

func (s Signal) IsAnnotation() bool {
	return s.Label == AnnotationLabel
}

func (s Signal) physical(digital int16) float64 {
	span := float64(s.DigitalMax - s.DigitalMin)
	if span == 0 {
		return float64(digital)
	}

	return (float64(digital)-float64(s.DigitalMin))*(s.PhysicalMax-s.PhysicalMin)/span + s.PhysicalMin
}

// Header holds the parsed fixed and per-signal header. Patient and Recording
// are identifying, so they never serialize...
type Header struct {
	Version        string   `json:"-"`
	Patient        string   `json:"-"`
	Recording      string   `json:"-"`
	StartDate      string   `json:"-"`
	StartTime      string   `json:"start_time"`
	HeaderBytes    int      `json:"header_bytes"`
	Format         string   `json:"format"`
	Records        int      `json:"records"`
	RecordDuration float64  `json:"record_duration"`
	Signals        []Signal `json:"signals"`
}

func (h *Header) Duration() float64 {
	return float64(h.Records) * h.RecordDuration
}

func (h *Header) recordBytes() int64 {
	n := 0
	for _, s := range h.Signals {
		n += s.SamplesPerRecord
	}

	return int64(n) * 2
}

func (h *Header) signalOffset(ch int) int64 {
	n := 0
	for _, s := range h.Signals[:ch] {
		n += s.SamplesPerRecord
	}

	return int64(n) * 2
}

func ReadFile(path string) (*Header, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}

	return ReadHeader(f, info.Size())
}

func ReadHeader(r io.Reader, size int64) (*Header, error) {
	fixed := make([]byte, 256)
	if _, err := io.ReadFull(r, fixed); err != nil {
		return nil, fmt.Errorf("edf: read fixed header: %w", err)
	}

	h := &Header{
		Version:   field(fixed, 0, 8),
		Patient:   field(fixed, 8, 80),
		Recording: field(fixed, 88, 80),
		StartDate: field(fixed, 168, 8),
		StartTime: field(fixed, 176, 8),
		Format:    field(fixed, 192, 44),
	}

	var err error
	if h.HeaderBytes, err = atoi(fixed, 184, 8); err != nil {
		return nil, err
	}
	if h.Records, err = atoi(fixed, 236, 8); err != nil {
		return nil, err
	}
	if h.RecordDuration, err = atof(fixed, 244, 8); err != nil {
		return nil, err
	}
	ns, err := atoi(fixed, 252, 4)
	if err != nil {
		return nil, err
	}
	if ns <= 0 || h.HeaderBytes != 256*(ns+1) {
		return nil, errors.New("edf: header size does not match signal count")
	}

	raw := make([]byte, ns*256)
	if _, err := io.ReadFull(r, raw); err != nil {
		return nil, fmt.Errorf("edf: read signal headers: %w", err)
	}

	h.Signals = make([]Signal, ns)
	for i := range h.Signals {
		if err := parseSignal(&h.Signals[i], raw, i, ns, h.RecordDuration); err != nil {
			return nil, fmt.Errorf("edf: signal %d: %w", i, err)
		}
	}

	if recordBytes := h.recordBytes(); h.Records < 0 && recordBytes > 0 {
		h.Records = int((size - int64(h.HeaderBytes)) / recordBytes)
	}

	return h, nil
}

func parseSignal(s *Signal, raw []byte, i, ns int, recordDuration float64) error {
	col := func(offset, width int) int { return ns*offset + i*width }

	s.Label = field(raw, col(0, 16), 16)
	s.Transducer = field(raw, col(16, 80), 80)
	s.Unit = field(raw, col(96, 8), 8)
	s.Prefilter = field(raw, col(136, 80), 80)

	var err error
	if s.PhysicalMin, err = atof(raw, col(104, 8), 8); err != nil {
		return err
	}
	if s.PhysicalMax, err = atof(raw, col(112, 8), 8); err != nil {
		return err
	}
	if s.DigitalMin, err = atoi(raw, col(120, 8), 8); err != nil {
		return err
	}
	if s.DigitalMax, err = atoi(raw, col(128, 8), 8); err != nil {
		return err
	}
	if s.SamplesPerRecord, err = atoi(raw, col(216, 8), 8); err != nil {
		return err
	}
	if recordDuration > 0 {
		s.SampleRate = float64(s.SamplesPerRecord) / recordDuration
	}

	return nil
}

// Window is a min/max envelope of one signal, one pair per bucket, which
// draws a faithful trace at any zoom without sending every sample.
type Window struct {
	From       float64   `json:"from"`
	Seconds    float64   `json:"seconds"`
	Label      string    `json:"label"`
	Unit       string    `json:"unit"`
	SampleRate float64   `json:"sample_rate"`
	Min        []float64 `json:"min"`
	Max        []float64 `json:"max"`
}

// Filter changes a signal's samples in place before they are drawn.
type Filter func(s Signal, samples []float64)

// filterMargin is how much signal on either side a filter gets to settle, in seconds.
const filterMargin = 15

// ReadWindow reads one signal between two moments. filter may be nil.
func ReadWindow(path string, ch int, from, seconds float64, points int, filter Filter) (*Window, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	h, err := ReadHeader(f, info.Size())
	if err != nil {
		return nil, err
	}
	if ch < 0 || ch >= len(h.Signals) || h.Signals[ch].IsAnnotation() {
		return nil, errors.New("edf: no such signal")
	}

	from = math.Max(0, math.Min(from, h.Duration()))
	seconds = math.Max(0, math.Min(seconds, h.Duration()-from))
	points = max(1, points)

	s := h.Signals[ch]
	first := int64(math.Round(from * s.SampleRate))
	count := int64(math.Round(seconds * s.SampleRate))
	w := &Window{From: from, Seconds: seconds, Label: s.Label, Unit: s.Unit, SampleRate: s.SampleRate}
	if count == 0 {
		return w, nil
	}

	buckets := int(min(int64(points), count))
	w.Min = make([]float64, buckets)
	w.Max = make([]float64, buckets)
	for i := range buckets {
		w.Min[i], w.Max[i] = math.Inf(1), math.Inf(-1)
	}

	start, end := first, first+count
	if filter != nil {
		margin := int64(filterMargin * s.SampleRate)
		start, end = max(start-margin, 0), min(end+margin, int64(h.Records)*int64(s.SamplesPerRecord))
	}
	samples, err := readSamples(f, h, ch, start, end)
	if err != nil {
		return nil, err
	}
	if filter != nil {
		filter(s, samples)
	}
	for i, v := range samples[first-start : first-start+count] {
		b := int(int64(i) * int64(buckets) / count)
		w.Min[b] = math.Min(w.Min[b], v)
		w.Max[b] = math.Max(w.Max[b], v)
	}

	return w, nil
}

// readSamples reads a signal's samples start to end (exclusive) in physical units.
func readSamples(f io.ReaderAt, h *Header, ch int, start, end int64) ([]float64, error) {
	s := h.Signals[ch]
	perRecord := int64(s.SamplesPerRecord)
	out := make([]float64, 0, end-start)
	buf := make([]byte, perRecord*2)
	for record := start / perRecord; record*perRecord < end; record++ {
		offset := int64(h.HeaderBytes) + record*h.recordBytes() + h.signalOffset(ch)
		if _, err := f.ReadAt(buf, offset); err != nil {
			return nil, fmt.Errorf("edf: read record %d: %w", record, err)
		}
		for j := max(start-record*perRecord, 0); j < min(end-record*perRecord, perRecord); j++ {
			out = append(out, s.physical(int16(uint16(buf[2*j])|uint16(buf[2*j+1])<<8)))
		}
	}

	return out, nil
}

func field(b []byte, offset, width int) string {
	return strings.TrimSpace(string(b[offset : offset+width]))
}

func atoi(b []byte, offset, width int) (int, error) {
	n, err := strconv.Atoi(field(b, offset, width))
	if err != nil {
		return 0, fmt.Errorf("edf: bad integer at byte %d: %w", offset, err)
	}

	return n, nil
}

func atof(b []byte, offset, width int) (float64, error) {
	n, err := strconv.ParseFloat(field(b, offset, width), 64)
	if err != nil {
		return 0, fmt.Errorf("edf: bad number at byte %d: %w", offset, err)
	}

	return n, nil
}

func put(b []byte, offset, width int, value string) {
	copy(b[offset:offset+width], bytes.Repeat([]byte(" "), width))
	copy(b[offset:offset+width], value)
}
