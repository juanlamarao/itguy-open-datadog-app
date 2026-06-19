package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
)

func (d *Datasource) refreshMonitorCache(ctx context.Context) error {
	body, _, err := d.client.get(ctx, d.datasourceKey, "/api/v1/monitor", nil)
	if err != nil {
		return err
	}

	var monitors []map[string]any
	if err := json.Unmarshal(body, &monitors); err != nil {
		return fmt.Errorf("unmarshal Datadog /api/v1/monitor response: %w", err)
	}

	d.cacheMu.Lock()
	defer d.cacheMu.Unlock()

	created := 0
	updated := 0
	skipped := 0

	for _, monitor := range monitors {
		id := asInt64(monitor["id"])
		if id == 0 {
			skipped++
			continue
		}

		key := d.cacheKey(id)
		if _, exists := d.monitorCache[key]; exists {
			updated++
			log.DefaultLogger.Debug("Open Datadog monitor cache item updated",
				"datasource_key", d.datasourceKey,
				"cache_key", key,
				"monitor_id", id,
				"monitor_name", asString(monitor["name"]),
			)
		} else {
			created++
			log.DefaultLogger.Debug("Open Datadog monitor cache item created",
				"datasource_key", d.datasourceKey,
				"cache_key", key,
				"monitor_id", id,
				"monitor_name", asString(monitor["name"]),
			)
		}

		d.monitorCache[key] = monitor
	}

	d.cacheUpdatedAt = time.Now()

	log.DefaultLogger.Info("Open Datadog monitor cache refreshed",
		"datasource_key", d.datasourceKey,
		"total_payload_monitors", len(monitors),
		"cache_items", len(d.monitorCache),
		"created", created,
		"updated", updated,
		"skipped_without_id", skipped,
		"cache_ttl_seconds", d.settings.CacheTTL,
		"cache_updated_at", d.cacheUpdatedAt.Format(time.RFC3339),
	)

	return nil
}

func (d *Datasource) cacheKey(monitorID int64) string {
	return d.datasourceKey + ":" + strconv.FormatInt(monitorID, 10)
}

func (d *Datasource) cacheSize() int {
	d.cacheMu.RLock()
	defer d.cacheMu.RUnlock()
	return len(d.monitorCache)
}

func (d *Datasource) isCacheExpired() bool {
	d.cacheMu.RLock()
	defer d.cacheMu.RUnlock()

	if len(d.monitorCache) == 0 || d.cacheUpdatedAt.IsZero() {
		return true
	}

	return time.Since(d.cacheUpdatedAt) > time.Duration(d.settings.CacheTTL)*time.Second
}

func (d *Datasource) getCachedMonitor(monitorID int64) (map[string]any, bool) {
	d.cacheMu.RLock()
	defer d.cacheMu.RUnlock()

	monitor, ok := d.monitorCache[d.cacheKey(monitorID)]
	return monitor, ok
}
