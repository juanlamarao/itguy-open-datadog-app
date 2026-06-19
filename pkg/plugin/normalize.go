package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
	"github.com/grafana/grafana-plugin-sdk-go/data"
)

const (
	topQueryTypeMonitor = "monitor"

	queryTypeMonitors      = "monitors"
	queryTypeGroupMonitors = "group_monitors"
	queryTypeAll           = "all"

	resultTypeMonitorsList      = "monitors_list"
	resultTypeCountByStatus     = "count_by_status"
	resultTypeCountByType       = "count_by_type"
	resultTypeCountByTag        = "count_by_tag"
	resultTypeCountByMuteStatus = "count_by_mute_status"

	outputTypeDefault        = "default"
	outputTypeZabbixProblems = "zabbix_problems"
)

type normalizedMonitorRow struct {
	OrgURL          string
	ID              int64
	Type            string
	Name            string
	Message         string
	Query           string
	Multi           bool
	Priority        string
	Tags            string
	Status          string
	LastTriggeredTS int64
	MutedUntilTS    int64
	MonitorURL      string
	Source          string
	RawJSON         string
}

type countRow struct {
	Name  string
	Count int64
}

type datadogSearchResponse struct {
	Items              []map[string]any
	Counts             map[string][]countRow
	MetadataTotalCount int64
}

func (d *Datasource) executeMonitorQuery(ctx context.Context, qm queryModel) ([]normalizedMonitorRow, error) {
	switch qm.SearchType {
	case queryTypeMonitors:
		return d.fetchAndNormalizeMonitorSearch(ctx, qm.SearchQuery)
	case queryTypeGroupMonitors:
		return d.fetchAndNormalizeGroupMonitorSearch(ctx, qm.SearchQuery)
	case queryTypeAll:
		monitorRows, err := d.fetchAndNormalizeMonitorSearch(ctx, qm.SearchQuery)
		if err != nil {
			return nil, err
		}

		monitorRows = d.filterStandaloneMonitorRowsForAll(monitorRows)

		groupRows, err := d.fetchAndNormalizeGroupMonitorSearch(ctx, qm.SearchQuery)
		if err != nil {
			return nil, err
		}

		rows := make([]normalizedMonitorRow, 0, len(monitorRows)+len(groupRows))
		rows = append(rows, monitorRows...)
		rows = append(rows, groupRows...)

		log.DefaultLogger.Info("Open Datadog all monitor query consolidated",
			"datasource_key", d.datasourceKey,
			"standalone_monitor_rows", len(monitorRows),
			"group_monitor_rows", len(groupRows),
			"total_rows", len(rows),
		)

		return rows, nil
	default:
		return nil, fmt.Errorf("unsupported search type: %s", qm.SearchType)
	}
}

func (d *Datasource) executeMonitorCountQuery(ctx context.Context, qm queryModel) ([]countRow, error) {
	countKey, err := countKeyForResultType(qm.ResultType)
	if err != nil {
		return nil, err
	}

	var rows []countRow
	switch qm.SearchType {
	case queryTypeMonitors:
		counts, err := d.fetchSearchCounts(ctx, "/api/v1/monitor/search", "monitors", qm.SearchQuery)
		if err != nil {
			return nil, err
		}
		rows = counts[countKey]
	case queryTypeGroupMonitors:
		counts, err := d.fetchSearchCounts(ctx, "/api/v1/monitor/groups/search", "groups", qm.SearchQuery)
		if err != nil {
			return nil, err
		}
		rows = counts[countKey]
	case queryTypeAll:
		monitorCounts, err := d.fetchSearchCounts(ctx, "/api/v1/monitor/search", "monitors", qm.SearchQuery)
		if err != nil {
			return nil, err
		}

		groupCounts, err := d.fetchSearchCounts(ctx, "/api/v1/monitor/groups/search", "groups", qm.SearchQuery)
		if err != nil {
			return nil, err
		}

		rows = mergeCountRows(monitorCounts[countKey], groupCounts[countKey])
	default:
		return nil, fmt.Errorf("unsupported search type: %s", qm.SearchType)
	}

	log.DefaultLogger.Info("Open Datadog monitor count query processed",
		"datasource_key", d.datasourceKey,
		"search_type", qm.SearchType,
		"result_type", qm.ResultType,
		"count_key", countKey,
		"rows", len(rows),
	)

	return rows, nil
}

func countKeyForResultType(resultType string) (string, error) {
	switch resultType {
	case resultTypeCountByStatus:
		return "status", nil
	case resultTypeCountByType:
		return "type", nil
	case resultTypeCountByTag:
		return "tag", nil
	case resultTypeCountByMuteStatus:
		return "muted", nil
	default:
		return "", fmt.Errorf("unsupported result type for counts: %s", resultType)
	}
}

func mergeCountRows(rowSets ...[]countRow) []countRow {
	totals := make(map[string]int64)
	order := make([]string, 0)

	for _, rows := range rowSets {
		for _, row := range rows {
			name := strings.TrimSpace(row.Name)
			if name == "" {
				continue
			}
			if _, exists := totals[name]; !exists {
				order = append(order, name)
			}
			totals[name] += row.Count
		}
	}

	merged := make([]countRow, 0, len(order))
	for _, name := range order {
		merged = append(merged, countRow{Name: name, Count: totals[name]})
	}

	return merged
}

func (d *Datasource) filterStandaloneMonitorRowsForAll(rows []normalizedMonitorRow) []normalizedMonitorRow {
	filtered := make([]normalizedMonitorRow, 0, len(rows))
	skippedMulti := 0

	for _, row := range rows {
		if row.Source == "monitor" && row.Multi {
			skippedMulti++
			log.DefaultLogger.Debug("Open Datadog all monitor query skipped multi monitor row",
				"datasource_key", d.datasourceKey,
				"monitor_id", row.ID,
				"monitor_name", row.Name,
				"source", row.Source,
				"multi", row.Multi,
			)
			continue
		}

		filtered = append(filtered, row)
	}

	log.DefaultLogger.Info("Open Datadog all monitor query filtered standalone monitor rows",
		"datasource_key", d.datasourceKey,
		"input_rows", len(rows),
		"output_rows", len(filtered),
		"skipped_multi_monitor_rows", skippedMulti,
	)

	return filtered
}

func (d *Datasource) fetchAndNormalizeMonitorSearch(ctx context.Context, searchQuery string) ([]normalizedMonitorRow, error) {
	items, err := d.fetchPaginatedSearch(ctx, "/api/v1/monitor/search", "monitors", searchQuery)
	if err != nil {
		return nil, err
	}

	rows := make([]normalizedMonitorRow, 0, len(items))
	for _, item := range items {
		id := firstInt64(item, nil, "id", "monitor_id")
		cache, cacheHit := d.getCachedMonitor(id)
		if cacheHit {
			log.DefaultLogger.Debug("Open Datadog monitor search item enriched from cache",
				"datasource_key", d.datasourceKey,
				"monitor_id", id,
			)
		}

		rows = append(rows, d.normalizeMonitorPayload(item, cache, "monitor"))
	}

	return rows, nil
}

func (d *Datasource) fetchAndNormalizeGroupMonitorSearch(ctx context.Context, searchQuery string) ([]normalizedMonitorRow, error) {
	items, err := d.fetchPaginatedSearch(ctx, "/api/v1/monitor/groups/search", "groups", searchQuery)
	if err != nil {
		return nil, err
	}

	rows := make([]normalizedMonitorRow, 0, len(items))
	for _, item := range items {
		id := firstInt64(item, nil, "monitor_id", "id")
		cache, cacheHit := d.getCachedMonitor(id)
		if cacheHit {
			log.DefaultLogger.Debug("Open Datadog group monitor item enriched from cache",
				"datasource_key", d.datasourceKey,
				"monitor_id", id,
			)
		} else {
			log.DefaultLogger.Debug("Open Datadog group monitor item without monitor cache enrichment",
				"datasource_key", d.datasourceKey,
				"monitor_id", id,
			)
		}

		rows = append(rows, d.normalizeMonitorPayload(item, cache, "group_monitor"))
	}

	return rows, nil
}

func (d *Datasource) fetchSearchCounts(ctx context.Context, endpoint string, resultKey string, searchQuery string) (map[string][]countRow, error) {
	params := url.Values{}
	params.Set("query", searchQuery)
	params.Set("page", "0")
	params.Set("per_page", "100")

	body, _, err := d.client.get(ctx, d.datasourceKey, endpoint, params)
	if err != nil {
		return nil, err
	}

	response, err := extractSearchResponse(body, resultKey)
	if err != nil {
		return nil, fmt.Errorf("extract Datadog search counts from %s: %w", endpoint, err)
	}

	log.DefaultLogger.Info("Datadog search counts processed",
		"datasource_key", d.datasourceKey,
		"endpoint", endpoint,
		"metadata_total_count", response.MetadataTotalCount,
		"status_count_rows", len(response.Counts["status"]),
		"type_count_rows", len(response.Counts["type"]),
		"tag_count_rows", len(response.Counts["tag"]),
		"muted_count_rows", len(response.Counts["muted"]),
	)

	return response.Counts, nil
}

func (d *Datasource) fetchPaginatedSearch(ctx context.Context, endpoint string, resultKey string, searchQuery string) ([]map[string]any, error) {
	const perPage = 1000

	allItems := make([]map[string]any, 0)
	totalCount := int64(-1)

	for page := 0; ; page++ {
		params := url.Values{}
		params.Set("query", searchQuery)
		params.Set("page", strconv.Itoa(page))
		params.Set("per_page", strconv.Itoa(perPage))

		body, _, err := d.client.get(ctx, d.datasourceKey, endpoint, params)
		if err != nil {
			return nil, err
		}

		response, err := extractSearchResponse(body, resultKey)
		if err != nil {
			return nil, fmt.Errorf("extract Datadog search response from %s: %w", endpoint, err)
		}
		if response.MetadataTotalCount >= 0 {
			totalCount = response.MetadataTotalCount
		}

		allItems = append(allItems, response.Items...)

		log.DefaultLogger.Info("Datadog search page processed",
			"datasource_key", d.datasourceKey,
			"endpoint", endpoint,
			"page", page,
			"per_page", perPage,
			"page_items", len(response.Items),
			"total_items_collected", len(allItems),
			"metadata_total_count", totalCount,
		)

		if len(response.Items) == 0 {
			break
		}
		if totalCount >= 0 && int64(len(allItems)) >= totalCount {
			break
		}
		if len(response.Items) < perPage {
			break
		}
	}

	return allItems, nil
}

func extractSearchResponse(body []byte, resultKey string) (*datadogSearchResponse, error) {
	var root any
	if err := json.Unmarshal(body, &root); err != nil {
		return nil, err
	}

	if arr, ok := root.([]any); ok {
		return &datadogSearchResponse{
			Items:              anyArrayToMapArray(arr),
			Counts:             map[string][]countRow{},
			MetadataTotalCount: -1,
		}, nil
	}

	obj, ok := root.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("unexpected response type")
	}

	items := make([]map[string]any, 0)
	if arr, ok := obj[resultKey].([]any); ok {
		items = anyArrayToMapArray(arr)
	} else if resultKey == "groups" {
		if arr, ok := obj["group_monitors"].([]any); ok {
			items = anyArrayToMapArray(arr)
		}
	}

	totalCount := int64(-1)
	if metadata, ok := obj["metadata"].(map[string]any); ok {
		totalCount = firstInt64(metadata, nil, "total_count", "total")
	} else {
		totalCount = firstInt64(obj, nil, "total_count", "total")
	}

	return &datadogSearchResponse{
		Items:              items,
		Counts:             extractCounts(obj),
		MetadataTotalCount: totalCount,
	}, nil
}

func extractCounts(obj map[string]any) map[string][]countRow {
	counts := make(map[string][]countRow)

	countsObj, ok := obj["counts"].(map[string]any)
	if !ok {
		return counts
	}

	for countName, rawRows := range countsObj {
		items, ok := rawRows.([]any)
		if !ok {
			continue
		}

		rows := make([]countRow, 0, len(items))
		for _, item := range items {
			itemObj, ok := item.(map[string]any)
			if !ok {
				continue
			}

			name := asString(itemObj["name"])
			count := asInt64(itemObj["count"])
			if name == "" {
				continue
			}

			rows = append(rows, countRow{Name: name, Count: count})
		}

		counts[countName] = rows
	}

	return counts
}

func anyArrayToMapArray(items []any) []map[string]any {
	result := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if obj, ok := item.(map[string]any); ok {
			result = append(result, obj)
		}
	}
	return result
}

func (d *Datasource) normalizeMonitorPayload(raw map[string]any, cache map[string]any, source string) normalizedMonitorRow {
	id := normalizedMonitorID(raw, cache, source)
	tags := d.normalizedTags(raw, cache, source, id)

	row := normalizedMonitorRow{
		OrgURL:          d.settings.OrgURL,
		ID:              id,
		Type:            firstString(raw, cache, "type"),
		Name:            firstString(raw, cache, "name"),
		Message:         firstString(raw, cache, "message"),
		Query:           firstString(raw, cache, "query"),
		Multi:           firstBool(raw, cache, "multi"),
		Priority:        firstPriority(raw, cache),
		Tags:            encodeStringArray(tags),
		Status:          firstString(raw, cache, "status", "overall_state", "state"),
		LastTriggeredTS: firstInt64(raw, cache, "last_triggered_ts", "last_triggered", "last_triggered_timestamp"),
		MutedUntilTS:    firstMutedUntil(raw, cache),
		MonitorURL:      d.monitorURL(id),
		Source:          source,
		RawJSON:         encodeRawJSON(raw),
	}

	return row
}

func normalizedMonitorID(raw map[string]any, cache map[string]any, source string) int64 {
	if source == "group_monitor" {
		return firstInt64(raw, cache, "monitor_id", "id")
	}
	return firstInt64(raw, cache, "id", "monitor_id")
}

func (d *Datasource) normalizedTags(raw map[string]any, cache map[string]any, source string, monitorID int64) []string {
	if source != "group_monitor" {
		return firstStringArray(raw, cache, "tags", "monitor_tags", "group_tags")
	}

	tags := mergeStringArrays(
		asStringArray(raw["all_tags"]),
		asStringArray(raw["group_tags"]),
		asStringArray(cacheValue(cache, "tags")),
	)

	log.DefaultLogger.Debug("Open Datadog group monitor tags normalized",
		"datasource_key", d.datasourceKey,
		"monitor_id", monitorID,
		"all_tags", len(asStringArray(raw["all_tags"])),
		"group_tags", len(asStringArray(raw["group_tags"])),
		"cached_monitor_tags", len(asStringArray(cacheValue(cache, "tags"))),
		"normalized_tags", len(tags),
	)

	return tags
}

func normalizedRowsToFrame(name string, rows []normalizedMonitorRow) *data.Frame {
	orgURL := make([]string, 0, len(rows))
	ids := make([]int64, 0, len(rows))
	types := make([]string, 0, len(rows))
	names := make([]string, 0, len(rows))
	messages := make([]string, 0, len(rows))
	queries := make([]string, 0, len(rows))
	multi := make([]bool, 0, len(rows))
	priorities := make([]string, 0, len(rows))
	tags := make([]string, 0, len(rows))
	status := make([]string, 0, len(rows))
	lastTriggered := make([]int64, 0, len(rows))
	mutedUntil := make([]int64, 0, len(rows))
	monitorURL := make([]string, 0, len(rows))
	source := make([]string, 0, len(rows))
	rawJSON := make([]string, 0, len(rows))

	for _, row := range rows {
		orgURL = append(orgURL, row.OrgURL)
		ids = append(ids, row.ID)
		types = append(types, row.Type)
		names = append(names, row.Name)
		messages = append(messages, row.Message)
		queries = append(queries, row.Query)
		multi = append(multi, row.Multi)
		priorities = append(priorities, row.Priority)
		tags = append(tags, row.Tags)
		status = append(status, row.Status)
		lastTriggered = append(lastTriggered, row.LastTriggeredTS)
		mutedUntil = append(mutedUntil, row.MutedUntilTS)
		monitorURL = append(monitorURL, row.MonitorURL)
		source = append(source, row.Source)
		rawJSON = append(rawJSON, row.RawJSON)
	}

	return data.NewFrame(name,
		data.NewField("org_url", nil, orgURL),
		data.NewField("id", nil, ids),
		data.NewField("type", nil, types),
		data.NewField("name", nil, names),
		data.NewField("message", nil, messages),
		data.NewField("query", nil, queries),
		data.NewField("multi", nil, multi),
		data.NewField("priority", nil, priorities),
		data.NewField("tags", nil, tags),
		data.NewField("status", nil, status),
		data.NewField("last_triggered_ts", nil, lastTriggered),
		data.NewField("muted_until_ts", nil, mutedUntil),
		data.NewField("monitor_url", nil, monitorURL),
		data.NewField("source", nil, source),
		data.NewField("raw_json", nil, rawJSON),
	)
}


func normalizedRowsToZabbixProblemsFrame(name string, rows []normalizedMonitorRow) *data.Frame {
	problems := make([]json.RawMessage, 0, len(rows))

	for _, row := range rows {
		problem := map[string]any{
			"org_url":           row.OrgURL,
			"id":                row.ID,
			"type":              row.Type,
			"name":              row.Name,
			"message":           row.Message,
			"query":             row.Query,
			"multi":             row.Multi,
			"priority":          row.Priority,
			"tags":              decodeStringArray(row.Tags),
			"status":            row.Status,
			"last_triggered_ts": row.LastTriggeredTS,
			"muted_until_ts":    row.MutedUntilTS,
			"monitor_url":       row.MonitorURL,
			"source":            row.Source,
			"raw_json":          decodeRawJSON(row.RawJSON),
		}

		body, err := json.Marshal(problem)
		if err != nil {
			body = []byte("{}")
		}

		problems = append(problems, json.RawMessage(body))
	}

	return data.NewFrame(name, data.NewField("Problems", nil, problems))
}

func countRowsToFrame(resultType string, rows []countRow) *data.Frame {
	dimension := countDimensionLabel(resultType)
	frameName := countFrameName(resultType)

	names := make([]string, 0, len(rows))
	counts := make([]int64, 0, len(rows))
	for _, row := range rows {
		names = append(names, row.Name)
		counts = append(counts, row.Count)
	}

	return data.NewFrame(frameName,
		data.NewField(dimension, nil, names),
		data.NewField("Count", nil, counts),
	)
}

func countDimensionLabel(resultType string) string {
	switch resultType {
	case resultTypeCountByStatus:
		return "Count By Status"
	case resultTypeCountByType:
		return "Count By Type"
	case resultTypeCountByTag:
		return "Count By Tag"
	case resultTypeCountByMuteStatus:
		return "Count By Muted state"
	default:
		return "Name"
	}
}

func countFrameName(resultType string) string {
	switch resultType {
	case resultTypeCountByStatus:
		return "datadog_monitors_count_by_status"
	case resultTypeCountByType:
		return "datadog_monitors_count_by_type"
	case resultTypeCountByTag:
		return "datadog_monitors_count_by_tag"
	case resultTypeCountByMuteStatus:
		return "datadog_monitors_count_by_muted_state"
	default:
		return "datadog_monitors_count"
	}
}

func (d *Datasource) monitorURL(id int64) string {
	if d.settings.OrgURL == "" || id == 0 {
		return ""
	}
	return strings.TrimRight(d.settings.OrgURL, "/") + "/monitor/" + strconv.FormatInt(id, 10)
}

func firstString(raw map[string]any, cache map[string]any, keys ...string) string {
	for _, key := range keys {
		if value := asString(raw[key]); value != "" {
			return value
		}
	}
	if cache != nil {
		for _, key := range keys {
			if value := asString(cache[key]); value != "" {
				return value
			}
		}
	}
	return ""
}

func firstInt64(raw map[string]any, cache map[string]any, keys ...string) int64 {
	for _, key := range keys {
		if value := asInt64(raw[key]); value != 0 {
			return value
		}
	}
	if cache != nil {
		for _, key := range keys {
			if value := asInt64(cache[key]); value != 0 {
				return value
			}
		}
	}
	return 0
}

func firstBool(raw map[string]any, cache map[string]any, keys ...string) bool {
	for _, key := range keys {
		if value, ok := asBool(raw[key]); ok {
			return value
		}
	}
	if cache != nil {
		for _, key := range keys {
			if value, ok := asBool(cache[key]); ok {
				return value
			}
		}
	}
	return false
}

func firstStringArray(raw map[string]any, cache map[string]any, keys ...string) []string {
	for _, key := range keys {
		if values := asStringArray(raw[key]); len(values) > 0 {
			return values
		}
	}
	if cache != nil {
		for _, key := range keys {
			if values := asStringArray(cache[key]); len(values) > 0 {
				return values
			}
		}
	}
	return nil
}

func firstPriority(raw map[string]any, cache map[string]any) string {
	value := firstString(raw, cache, "priority")
	if value != "" {
		return value
	}
	if value := firstInt64(raw, cache, "priority"); value != 0 {
		return strconv.FormatInt(value, 10)
	}
	return ""
}

func firstMutedUntil(raw map[string]any, cache map[string]any) int64 {
	if value := firstInt64(raw, cache, "muted_until_ts", "muted_until"); value != 0 {
		return value
	}
	if value := mutedUntilFromMap(raw); value != 0 {
		return value
	}
	if cache != nil {
		return mutedUntilFromMap(cache)
	}
	return 0
}

func mutedUntilFromMap(payload map[string]any) int64 {
	if payload == nil {
		return 0
	}

	if value := maxSilencedValue(payload["silenced"]); value != 0 {
		return value
	}

	if options, ok := payload["options"].(map[string]any); ok {
		return maxSilencedValue(options["silenced"])
	}

	return 0
}

func maxSilencedValue(value any) int64 {
	silenced, ok := value.(map[string]any)
	if !ok {
		return 0
	}

	var max int64
	for _, item := range silenced {
		itemValue := asInt64(item)
		if itemValue > max || itemValue == -1 {
			max = itemValue
		}
	}
	return max
}

func asString(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case fmt.Stringer:
		return typed.String()
	case json.Number:
		return typed.String()
	case float64:
		if typed == float64(int64(typed)) {
			return strconv.FormatInt(int64(typed), 10)
		}
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case int:
		return strconv.Itoa(typed)
	case int64:
		return strconv.FormatInt(typed, 10)
	case bool:
		return strconv.FormatBool(typed)
	default:
		return ""
	}
}

func asInt64(value any) int64 {
	switch typed := value.(type) {
	case int:
		return int64(typed)
	case int64:
		return typed
	case float64:
		return int64(typed)
	case json.Number:
		parsed, _ := typed.Int64()
		return parsed
	case string:
		parsed, _ := strconv.ParseInt(strings.TrimSpace(typed), 10, 64)
		return parsed
	default:
		return 0
	}
}

func asBool(value any) (bool, bool) {
	switch typed := value.(type) {
	case bool:
		return typed, true
	case string:
		parsed, err := strconv.ParseBool(strings.TrimSpace(typed))
		return parsed, err == nil
	default:
		return false, false
	}
}

func asStringArray(value any) []string {
	switch typed := value.(type) {
	case []string:
		return typed
	case []any:
		result := make([]string, 0, len(typed))
		for _, item := range typed {
			if str := asString(item); str != "" {
				result = append(result, str)
			}
		}
		return result
	case string:
		if typed == "" {
			return nil
		}
		return []string{typed}
	default:
		return nil
	}
}

func cacheValue(cache map[string]any, key string) any {
	if cache == nil {
		return nil
	}
	return cache[key]
}

func mergeStringArrays(arrays ...[]string) []string {
	merged := make([]string, 0)
	seen := make(map[string]struct{})

	for _, values := range arrays {
		for _, value := range values {
			value = strings.TrimSpace(value)
			if value == "" {
				continue
			}
			if _, exists := seen[value]; exists {
				continue
			}

			seen[value] = struct{}{}
			merged = append(merged, value)
		}
	}

	return merged
}


func decodeStringArray(value string) []string {
	var values []string
	if err := json.Unmarshal([]byte(value), &values); err != nil {
		return []string{}
	}
	return values
}

func decodeRawJSON(value string) any {
	var payload any
	if err := json.Unmarshal([]byte(value), &payload); err != nil {
		return map[string]any{}
	}
	return payload
}

func encodeStringArray(values []string) string {
	if len(values) == 0 {
		return "[]"
	}
	body, err := json.Marshal(values)
	if err != nil {
		return "[]"
	}
	return string(body)
}

func encodeRawJSON(value any) string {
	body, err := json.Marshal(value)
	if err != nil {
		return "{}"
	}
	return string(body)
}
