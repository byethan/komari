package migrations

import (
	"testing"
	"time"

	"github.com/komari-monitor/komari/database/models"
	"github.com/komari-monitor/komari/internal/metricstore"
)

func TestTrafficSlots(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var slots trafficSlots
	var points []metricstore.Point
	add := func(client string, m int, old bool, delta, total int64) {
		points = append(points, slots.add(legacySample{Record: models.Record{
			Client: client, Time: start.Add(time.Duration(m) * time.Minute), Cpu: 80,
			TrafficUp: delta, NetTotalUp: total}, LongTerm: old})...)
	}
	add("a", 0, true, 100, 100)
	add("a", 1, false, 20, 20)
	add("a", 2, false, 80, 100)
	add("a", 15, true, 0, 150)
	add("a", 16, false, 0, 130)
	add("a", 17, false, 0, 150)
	add("a", 31, false, 0, 12)
	add("b", 1, false, 0, 9000)
	points = append(points, slots.finish()...)
	var up, cpu []float64
	for _, p := range points {
		switch p.MetricName {
		case metricstore.MetricTrafficUp:
			up = append(up, p.Value)
		case metricstore.MetricCPU:
			cpu = append(cpu, p.Value)
		}
	}
	if n := legacyHourValue(metricstore.MetricTrafficUp, up); n != 162 {
		t.Fatalf("upload=%v", up)
	}
	if len(cpu) != 8 || legacyHourValue(metricstore.MetricCPU, cpu) != 80 {
		t.Fatalf("cpu=%v", cpu)
	}
	if legacyHourValue(metricstore.MetricTrafficDown, []float64{2, 4}) != 6 {
		t.Fatal("download not summed")
	}
}
