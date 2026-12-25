package models

import (
	"math"
	"time"
)

// MSLTNap is one nap of the daytime MSLT, copied from the scored MSLT report (AASM II.2.C). The naps hang off the
// overnight PSG study, which is the subject's row in the thesis.
type MSLTNap struct {
	ID        int64   `json:"id"`
	StudyID   int64   `json:"study_id"`
	EnteredBy *int64  `json:"-"`
	Nap       int     `json:"nap"`
	LightsOut *string `json:"lights_out"`
	LightsOn  *string `json:"lights_on"`
	// SleepLatencyMin is nil when the patient did not sleep; the nap then counts as 20 min (II.2.D).
	SleepLatencyMin *float64  `json:"sleep_latency_min"`
	REMLatencyMin   *float64  `json:"rem_latency_min" db:"rem_latency_min"`
	TSTMin          *float64  `json:"tst_min" db:"tst_min"`
	N1Min           *float64  `json:"n1_min" db:"n1_min"`
	N2Min           *float64  `json:"n2_min" db:"n2_min"`
	N3Min           *float64  `json:"n3_min" db:"n3_min"`
	REMMin          *float64  `json:"rem_min" db:"rem_min"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (MSLTNap) TableName() string { return "mslt_naps" }

const (
	MSLTNaps           = 5
	MSLTNoSleepMinutes = 20.0
	SleepyMSLMinutes   = 8.0
)

type MSLTSummary struct {
	Naps             int      `json:"naps"`
	MeanSleepLatency *float64 `json:"mean_sleep_latency"`
	SOREMPs          int      `json:"soremps"`
	// Group is the thesis phenotype, set only once all five naps are in (docs/thesis: MSL ≤8 min = sleepy).
	Group *string `json:"group"`
}

// SummarizeMSLT follows AASM II.2.D: mean latency over the naps done, no sleep counting as 20 min; a SOREMP is
// any nap with REM, since a nap ends 15 min after sleep onset.
func SummarizeMSLT(naps []MSLTNap) MSLTSummary {
	out := MSLTSummary{Naps: len(naps)}
	if len(naps) == 0 {
		return out
	}

	sum := 0.0
	for _, n := range naps {
		if n.SleepLatencyMin == nil {
			sum += MSLTNoSleepMinutes
		} else {
			sum += *n.SleepLatencyMin
		}
		if n.REMLatencyMin != nil {
			out.SOREMPs++
		}
	}
	msl := math.Round(sum/float64(len(naps))*10) / 10
	out.MeanSleepLatency = &msl

	if len(naps) == MSLTNaps {
		group := "non_sleepy_osa"
		if msl <= SleepyMSLMinutes {
			group = "sleepy_osa"
		}
		out.Group = &group
	}

	return out
}
