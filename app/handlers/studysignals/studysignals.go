package studysignals

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/docs/aasm"
	"app/models"
	"app/support/dsp"
	"app/support/edf"
)

type Window struct {
	Channel int     `json:"channel"`
	From    float64 `json:"from"`
	Seconds float64 `json:"seconds"`
	Points  int     `json:"points"`
	Filter  bool    `json:"filter"`
}

// Trace is a window as drawn: its kind sets the scale, and Filter is the AASM display filter it went through.
type Trace struct {
	*edf.Window
	Kind   string       `json:"kind"`
	Filter *aasm.Filter `json:"filter"`
	// SlowWaveUV is sent for EEG, where the viewer marks the height of a slow wave.
	SlowWaveUV float64 `json:"slow_wave_uv,omitempty"`
}

func Show(r *web.Request) *web.Response {
	study, err := model.FromRoute[models.Study](r, "study")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewStudy(&study)); err != nil {
		return web.Fail(err)
	}

	q, err := r.Query[Window]()
	if err != nil {
		return web.Fail(err)
	}

	path := actions.StoragePath(r, study.FileFor(models.CurrentUser(r)))
	var trace Trace
	var filter edf.Filter
	if q.Filter {
		filter = func(s edf.Signal, samples []float64) {
			if f := aasm.DisplayFilter(aasm.SignalKind(s.Label)); f != (aasm.Filter{}) {
				dsp.Bandpass(samples, s.SampleRate, f.Low, f.High)
				trace.Filter = &f
			}
		}
	}
	trace.Window, err = edf.ReadWindow(path, q.Channel, q.From, min(max(q.Seconds, 1), 3600), min(max(q.Points, 100), 4000), filter)
	if err != nil {
		return web.Fail(err)
	}
	if trace.Kind = aasm.SignalKind(trace.Label); trace.Kind == "eeg" {
		trace.SlowWaveUV = aasm.SlowWaveUV()
	}

	return web.JSON(trace)
}
