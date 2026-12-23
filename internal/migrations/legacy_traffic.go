package migrations

import (
	"github.com/komari-monitor/komari/database/models"
	"github.com/komari-monitor/komari/internal/metricstore"
	"time"
)

// The 1.2.x counters store bytes transferred per sample. A percentile is
// meaningful for gauges, but would discard most of a billing interval's bytes.
func legacyHourValue(metric string, values []float64) float64 {
	if metric != metricstore.MetricTrafficUp && metric != metricstore.MetricTrafficDown {
		return legacyP95(values)
	}
	var total float64
	for _, v := range values {
		total += v
	}
	return total
}

type legacySample struct {
	models.Record
	LongTerm bool
}

type trafficSlots struct {
	slot     time.Time
	client   string
	pending  []legacySample
	prev     models.Record
	havePrev bool
}

func (s *trafficSlots) add(row legacySample) []metricstore.Point {
	slot := row.Time.UTC().Truncate(15 * time.Minute)
	var out []metricstore.Point
	if row.Client != s.client || !slot.Equal(s.slot) {
		out = s.finish()
		if row.Client != s.client {
			s.havePrev = false
		}
		s.slot, s.client = slot, row.Client
	}
	s.pending = append(s.pending, row)
	return out
}

// Match the old weekly report's merge rule. Prefer a non-empty long-term
// delta in an overlapping slot, otherwise keep the individual raw samples.
// Every original gauge sample still contributes to its hourly percentile.
func (s *trafficSlots) finish() []metricstore.Point {
	if len(s.pending) == 0 {
		return nil
	}
	raw, stored := false, false
	for _, r := range s.pending {
		if !r.LongTerm {
			raw = true
		} else if r.TrafficUp != 0 || r.TrafficDown != 0 {
			stored = true
		}
	}
	points := make([]metricstore.Point, 0, len(s.pending)*15)
	for _, r := range s.pending {
		skip := (r.LongTerm && raw && r.TrafficUp == 0 && r.TrafficDown == 0) || (!r.LongTerm && stored)
		if skip {
			r.TrafficUp, r.TrafficDown = 0, 0
		} else {
			if s.havePrev {
				r.TrafficUp = legacyDelta(r.TrafficUp, r.NetTotalUp, s.prev.NetTotalUp)
				r.TrafficDown = legacyDelta(r.TrafficDown, r.NetTotalDown, s.prev.NetTotalDown)
			}
			s.prev, s.havePrev = r.Record, true
		}
		points = append(points, recordToPoints(r.Record)...)
	}
	s.pending = s.pending[:0]
	return points
}

func legacyDelta(delta, current, previous int64) int64 {
	if delta > 0 {
		return delta
	}
	if current < 0 || previous < 0 {
		return 0
	}
	if current < previous {
		return current
	}
	return current - previous
}
