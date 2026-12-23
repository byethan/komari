package notifier

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/komari-monitor/komari/database/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestLegacyWeeklyRules(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "rules.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	for _, sql := range []string{
		"CREATE TABLE clients(uuid TEXT, name TEXT, traffic_limit INTEGER, traffic_limit_type TEXT, weight INTEGER)",
		"CREATE TABLE traffic_report_notifications(client TEXT, enable INTEGER, weekly INTEGER)",
		"INSERT INTO clients VALUES ('a','alpha',8192,'max',1),('b','beta',4096,'sum',0),('c','disabled',0,'max',2)",
		"INSERT INTO traffic_report_notifications VALUES ('a',1,1),('b',1,1),('c',0,1),('gone',1,1)",
	} {
		if err := db.Exec(sql).Error; err != nil {
			t.Fatal(err)
		}
	}
	nodes, err := weeklyClients(db)
	if err != nil || len(nodes) != 2 || nodes[1].TrafficLimit != 8192 {
		t.Fatalf("weekly selection: %v, %v", nodes, err)
	}
	monday := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	start, end := weeklyRange(monday)
	if !end.Equal(monday) || !start.Equal(monday.Add(-7*24*time.Hour)) {
		t.Fatal(start, end)
	}
	event := weeklyEvent(monday, nodes, []models.Record{
		{Client: "a", TrafficUp: 2048, TrafficDown: 0}, {Client: "a", TrafficDown: 1024},
		{Client: "b", TrafficUp: 2048, TrafficDown: 1024},
	})
	if event.Event != "WReport" || event.Message != "beta上周流量：3.00 KB\nalpha上周流量：2.00 KB" || len(event.Clients) != 2 {
		t.Fatalf("bad report: %v", event)
	}
}

func TestLegacyCPUThreshold(t *testing.T) {
	rule := cpuRule{Ratio: .8, Threshold: 90}
	var rows []models.Record
	for i := 0; i < 15; i++ {
		rows = append(rows, models.Record{Client: "a", Cpu: float32(93 - i%5)}, models.Record{Client: "b", Cpu: 89})
	}
	got := overloaded([]models.Client{{UUID: "a"}, {UUID: "b"}, {UUID: "no-samples"}}, rule, rows)
	if len(got) != 1 || got[0].UUID != "a" {
		t.Fatal(got)
	}
}
