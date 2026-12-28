// Package dsp filters signals for display.
package dsp

import "math"

// section is one second-order Butterworth stage in direct form.
type section struct{ b0, b1, b2, a1, a2 float64 }

func design(cutoff, rate float64, highpass bool) section {
	w := 2 * math.Pi * cutoff / rate
	cos, alpha := math.Cos(w), math.Sin(w)/math.Sqrt2
	a0 := 1 + alpha
	edge, sign := (1-cos)/2, 1.0
	if highpass {
		edge, sign = (1+cos)/2, -1.0
	}

	return section{edge / a0, sign * 2 * edge / a0, edge / a0, -2 * cos / a0, (1 - alpha) / a0}
}

func (s section) run(x []float64) {
	var x1, x2, y1, y2 float64
	for i, v := range x {
		y := s.b0*v + s.b1*x1 + s.b2*x2 - s.a1*y1 - s.a2*y2
		x2, x1, y2, y1 = x1, v, y1, y
		x[i] = y
	}
}

// Bandpass filters x in place, forwards and backwards so waves keep their place in time. A cutoff of 0 leaves that
// side open, and so does a high cutoff the sampling rate can't show.
func Bandpass(x []float64, rate, low, high float64) {
	if len(x) == 0 {
		return
	}
	first := x[0] // start from rest, or the offset of a DC-coupled channel rings through the window
	for i := range x {
		x[i] -= first
	}
	var stages []section
	if low > 0 && low < rate/2 {
		stages = append(stages, design(low, rate, true))
	}
	if high > 0 && high < 0.45*rate {
		stages = append(stages, design(high, rate, false))
	}
	for range 2 {
		for _, s := range stages {
			s.run(x)
		}
		for i, j := 0, len(x)-1; i < j; i, j = i+1, j-1 {
			x[i], x[j] = x[j], x[i]
		}
	}
	if low == 0 {
		for i := range x {
			x[i] += first
		}
	}
}
