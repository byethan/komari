package notifier

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/komari-monitor/komari/database/dbcore"
	"github.com/komari-monitor/komari/database/models"
	"github.com/komari-monitor/komari/internal/config"
	"github.com/komari-monitor/komari/internal/metricstore"
	"github.com/komari-monitor/komari/internal/scheduler"
	logger "github.com/komari-monitor/komari/utils/log"
	"github.com/komari-monitor/komari/utils/messageSender"
	"gorm.io/gorm"
)

// These tables belong to 1.2.x installations. Never create a new rule on upgrade.
type cpuRule struct {
	ID               uint
	Name             string
	Clients          models.StringArray
	Threshold, Ratio float32
	Interval         int
	LastNotified     *time.Time
}

func weeklyClients(db *gorm.DB) ([]models.Client, error) {
	var nodes []models.Client
	err := db.Table("clients AS c").Select("c.uuid, c.name, c.traffic_limit, c.traffic_limit_type").
		Joins("JOIN traffic_report_notifications AS t ON t.client = c.uuid").
		Where("t.enable = ? AND t.weekly = ?", true, true).Order("c.weight, c.uuid").Scan(&nodes).Error
	return nodes, err
}

func weeklyRange(now time.Time) (time.Time, time.Time) {
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	end := midnight.AddDate(0, 0, -(int(now.Weekday())+6)%7)
	return end.AddDate(0, 0, -7), end
}

func weeklyEvent(now time.Time, nodes []models.Client, rows []models.Record) models.EventMessage {
	type totals struct{ up, down int64 }
	usage := make(map[string]totals)
	for _, r := range rows {
		u := usage[r.Client]
		u.up += r.TrafficUp
		u.down += r.TrafficDown
		usage[r.Client] = u
	}
	lines := make([]string, 0, len(nodes))
	for _, node := range nodes {
		text := "暂无数据"
		if u, ok := usage[node.UUID]; ok {
			text = humanBytes(computeUsedByType(strings.ToLower(node.TrafficLimitType), u.up, u.down))
		}
		lines = append(lines, node.Name+"上周流量："+text)
	}
	return models.EventMessage{Event: "WReport", Time: now.UTC(), Clients: nodes, Message: strings.Join(lines, "\n"), Emoji: "📈"}
}

func weeklyReport(ctx context.Context, db *gorm.DB, now time.Time) error {
	nodes, err := weeklyClients(db)
	if err != nil || len(nodes) == 0 {
		return err
	}
	start, end := weeklyRange(now)
	rows, err := metricstore.GetRecordsByTime(ctx, start, end.Add(-time.Millisecond), metricstore.RecordQueryOptions{
		MetricNames: []string{metricstore.MetricTrafficUp, metricstore.MetricTrafficDown},
	})
	if err != nil {
		return err
	}
	return messageSender.SendEvent(weeklyEvent(now, nodes, rows))
}

func overloaded(nodes []models.Client, rule cpuRule, rows []models.Record) []models.Client {
	type counts struct{ above, total int }
	byID := make(map[string]counts)
	for _, r := range rows {
		n := byID[r.Client]
		n.total++
		if r.Cpu >= rule.Threshold {
			n.above++
		}
		byID[r.Client] = n
	}
	var result []models.Client
	for _, node := range nodes {
		n := byID[node.UUID]
		// Preserve the previous scheduler's minimum count and rounding.
		if n.above >= max(1, int(float32(n.total)*rule.Ratio)) {
			result = append(result, node)
		}
	}
	return result
}

func checkCPU(ctx context.Context, db *gorm.DB, id uint, interval int, now time.Time) error {
	var rule cpuRule
	result := db.Table("load_notifications").Where("id = ? AND metric = ? AND `interval` = ?", id, "cpu", interval).Limit(1).Find(&rule)
	if result.Error != nil || result.RowsAffected == 0 || len(rule.Clients) == 0 {
		return result.Error
	}
	start := now.Add(-time.Duration(interval) * time.Minute)
	if rule.LastNotified != nil && rule.LastNotified.After(start) {
		return nil
	}
	var nodes []models.Client
	if err := db.Select("uuid, name").Where("uuid IN ?", []string(rule.Clients)).Order("weight, uuid").Find(&nodes).Error; err != nil {
		return err
	}
	rows, err := metricstore.GetRecordsByTime(ctx, start, now, metricstore.RecordQueryOptions{MetricNames: []string{metricstore.MetricCPU}})
	if err != nil {
		return err
	}
	affected := overloaded(nodes, rule, rows)
	if len(affected) == 0 {
		return nil
	}
	if err := messageSender.SendEvent(models.EventMessage{Event: "Alert", Time: now.UTC(), Clients: affected, Message: rule.Name, Emoji: "⚠️"}); err != nil {
		return err
	}
	return db.Table("load_notifications").Where("id = ?", id).Update("last_notified", now.UTC()).Error
}

func registerLegacy(name, spec string, run func(context.Context, *gorm.DB, time.Time) error) error {
	return scheduler.AddContextFunc(name, spec, false, func(ctx context.Context) {
		enabled, err := config.GetAs[bool](config.NotificationEnabledKey, false)
		if err != nil || !enabled {
			return
		}
		if err := run(ctx, dbcore.GetDBInstance().WithContext(ctx), time.Now()); err != nil {
			logger.Errorf("notifier", "%s failed: %v", name, err)
		}
	})
}

// RegisterLegacyRules keeps existing weekly reports and CPU alerts opt-in.
// Disable this before switching the same rules to plugins.
func RegisterLegacyRules() error {
	db := dbcore.GetDBInstance()
	if db.Migrator().HasTable("traffic_report_notifications") {
		nodes, err := weeklyClients(db)
		if err != nil {
			return err
		}
		if err := registerLegacy("legacy:weekly", "0 0 0 * * 1", weeklyReport); err != nil {
			return err
		}
		logger.Infof("notifier", "Legacy weekly report registered for %d clients", len(nodes))
	}
	if !db.Migrator().HasTable("load_notifications") {
		return nil
	}
	var rules []cpuRule
	if err := db.Table("load_notifications").Where("metric = ?", "cpu").Find(&rules).Error; err != nil {
		return err
	}
	for _, rule := range rules {
		if rule.Interval <= 0 || rule.Interval > 24*60 || rule.Ratio < 0 || rule.Ratio > 1 {
			return fmt.Errorf("invalid CPU rule %d", rule.ID)
		}
		var count int64
		if err := db.Model(&models.Client{}).Where("uuid IN ?", []string(rule.Clients)).Count(&count).Error; err != nil {
			return err
		}
		if err := registerLegacy(fmt.Sprintf("legacy:cpu:%d", rule.ID), scheduler.Every(time.Duration(rule.Interval)*time.Minute), func(ctx context.Context, db *gorm.DB, now time.Time) error {
			return checkCPU(ctx, db, rule.ID, rule.Interval, now)
		}); err != nil {
			return err
		}
		logger.Infof("notifier", "Legacy CPU rule registered for %d clients", count)
	}
	return nil
}
