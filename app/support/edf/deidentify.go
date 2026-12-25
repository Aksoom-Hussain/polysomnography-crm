package edf

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
)

// Identity is the EDF+ patient field: "code sex birthdate name", with "X" for unknown.
type Identity struct {
	Code      string
	Sex       string
	Birthdate string
	Name      string
}

func (h *Header) Identity() Identity {
	parts := strings.Fields(h.Patient)
	if len(parts) < 4 || !strings.HasPrefix(h.Format, "EDF+") {
		return Identity{Name: h.Patient}
	}

	clean := func(s string) string {
		if s == "X" {
			return ""
		}
		return strings.ReplaceAll(s, "_", " ")
	}

	return Identity{
		Code:      clean(parts[0]),
		Sex:       clean(parts[1]),
		Birthdate: clean(parts[2]),
		Name:      clean(strings.Join(parts[3:], " ")),
	}
}

// Deidentify writes a copy of src to dst with the patient and recording
// fields replaced by subject, the start date set to the EDF+ anonymous
// date 01.01.85, and any patient name tokens in annotation text masked.
// It returns the SHA-256 of the written file.
func Deidentify(src, dst, subject string) (string, error) {
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()

	info, err := in.Stat()
	if err != nil {
		return "", err
	}
	h, err := ReadHeader(in, info.Size())
	if err != nil {
		return "", err
	}

	header := make([]byte, h.HeaderBytes)
	if _, err := in.ReadAt(header, 0); err != nil {
		return "", err
	}
	put(header, 8, 80, strings.ReplaceAll(subject, " ", "_")+" X X X")
	put(header, 88, 80, "Startdate X X X X")
	put(header, 168, 8, "01.01.85")

	tmp := dst + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp)

	sum := sha256.New()
	w := bufio.NewWriterSize(io.MultiWriter(out, sum), 1<<20)
	if _, err := w.Write(header); err != nil {
		out.Close()
		return "", err
	}

	if err := copyRecords(w, in, h, nameTokens(h.Patient)); err != nil {
		out.Close()
		return "", err
	}
	if err := w.Flush(); err != nil {
		out.Close()
		return "", err
	}
	if err := out.Close(); err != nil {
		return "", err
	}

	if err := os.Rename(tmp, dst); err != nil {
		return "", err
	}

	return hex.EncodeToString(sum.Sum(nil)), nil
}

func copyRecords(w io.Writer, in io.ReaderAt, h *Header, tokens [][]byte) error {
	size := h.recordBytes()
	record := make([]byte, size)

	for i := range int64(h.Records) {
		if _, err := in.ReadAt(record, int64(h.HeaderBytes)+i*size); err != nil {
			return fmt.Errorf("edf: read record %d: %w", i, err)
		}

		for ch, s := range h.Signals {
			if s.IsAnnotation() {
				start := h.signalOffset(ch)
				mask(record[start:start+int64(s.SamplesPerRecord)*2], tokens)
			}
		}

		if _, err := w.Write(record); err != nil {
			return err
		}
	}

	return nil
}

func nameTokens(patient string) [][]byte {
	var tokens [][]byte
	for _, t := range strings.FieldsFunc(patient, func(r rune) bool { return r == ' ' || r == '_' || r == ',' }) {
		if len(t) >= 3 && strings.ContainsFunc(t, func(r rune) bool { return r >= 'A' && r <= 'z' }) {
			tokens = append(tokens, []byte(strings.ToLower(t)))
		}
	}

	return tokens
}

// mask overwrites each case-insensitive token match with X of the same
// length, so annotation byte offsets stay valid...
func mask(b []byte, tokens [][]byte) {
	lower := make([]byte, len(b))
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		lower[i] = c
	}
	for _, t := range tokens {
		for at := 0; ; {
			i := bytes.Index(lower[at:], t)
			if i < 0 {
				break
			}
			copy(b[at+i:at+i+len(t)], bytes.Repeat([]byte("X"), len(t)))
			at += i + len(t)
		}
	}
}
