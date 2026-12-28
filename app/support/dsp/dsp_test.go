package dsp

import (
	"math"
	"testing"
)

// gain is the peak of the filtered middle of a unit sine with an offset, and shift the lag of that peak in samples.
func gain(hz, low, high float64) (float64, int) {
	const rate = 256.0
	x := make([]float64, 60*256)
	for i := range x {
		x[i] = 500 + math.Sin(2*math.Pi*hz*float64(i)/rate)
	}
	Bandpass(x, rate, low, high)
	peak, at := 0.0, 0
	for i := 30 * 256; i < 30*256+int(rate/hz); i++ {
		if x[i] > peak {
			peak, at = x[i], i
		}
	}

	return peak, at - 30*256 - int(math.Round(rate/hz/4))
}

func TestBandpassKeepsTheBandAndItsTiming(t *testing.T) {
	if g, shift := gain(10, 0.3, 35); math.Abs(g-1) > 0.02 || shift < -1 || shift > 1 {
		t.Fatalf("10 Hz: gain %.3f, shift %d", g, shift)
	}
	if g, _ := gain(1, 0.3, 35); math.Abs(g-1) > 0.05 {
		t.Fatalf("slow waves must keep their height, got %.3f", g)
	}
	if g, _ := gain(50, 0.3, 35); g > 0.25 {
		t.Fatalf("50 Hz mains: gain %.3f", g)
	}
	if g, _ := gain(1, 10, 100); g > 0.01 {
		t.Fatalf("movement in EMG: gain %.3f", g)
	}
}
