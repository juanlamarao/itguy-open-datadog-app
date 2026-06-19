package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/backend/instancemgmt"
	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
	"github.com/grafana/grafana-plugin-sdk-go/data"
	"github.com/itguy/open-datadog-datasource/pkg/models"
)

var (
	_ backend.QueryDataHandler      = (*Datasource)(nil)
	_ backend.CheckHealthHandler    = (*Datasource)(nil)
	_ instancemgmt.InstanceDisposer = (*Datasource)(nil)
)

func NewDatasource(_ context.Context, settings backend.DataSourceInstanceSettings) (instancemgmt.Instance, error) {
	cfg, err := models.LoadPluginSettings(settings)
	if err != nil {
		return nil, err
	}

	datasourceKey := settings.UID
	if datasourceKey == "" {
		datasourceKey = strconv.FormatInt(settings.ID, 10)
	}

	d := &Datasource{
		settings:      cfg,
		datasourceKey: datasourceKey,
		client:        newDatadogClient(cfg),
		monitorCache:  make(map[string]map[string]any),
	}

	log.DefaultLogger.Info("Open Datadog datasource instance created",
		"datasource_key", d.datasourceKey,
		"api_url", cfg.APIURL,
		"org_url", cfg.OrgURL,
		"cache_ttl_seconds", cfg.CacheTTL,
		"api_timeout_seconds", cfg.APITimeout,
		"debug", cfg.Debug,
	)

	return d, nil
}

type Datasource struct {
	settings      *models.PluginSettings
	datasourceKey string
	client        *datadogClient

	cacheMu        sync.RWMutex
	monitorCache   map[string]map[string]any
	cacheUpdatedAt time.Time
}

func (d *Datasource) Dispose() {
	log.DefaultLogger.Info("Open Datadog datasource instance disposed", "datasource_key", d.datasourceKey)
}

func (d *Datasource) QueryData(ctx context.Context, req *backend.QueryDataRequest) (*backend.QueryDataResponse, error) {
	response := backend.NewQueryDataResponse()

	for _, q := range req.Queries {
		response.Responses[q.RefID] = d.query(ctx, q)
	}

	return response, nil
}

type queryModel struct {
	DatadogQueryType string `json:"datadogQueryType"`
	SearchType       string `json:"searchType"`
	ResultType       string `json:"resultType"`
	OutputType       string `json:"outputType"`
	SearchQuery      string `json:"searchQuery"`

	// QueryType is a legacy field used by the first phase of the plugin.
	// Keep parsing it so existing dashboard JSON remains compatible.
	QueryType string `json:"queryType"`
}

func (qm *queryModel) normalize() {
	if qm.DatadogQueryType == "" {
		qm.DatadogQueryType = topQueryTypeMonitor
	}
	if qm.SearchType == "" {
		qm.SearchType = qm.QueryType
	}
	if qm.SearchType == "" {
		qm.SearchType = queryTypeMonitors
	}
	if qm.ResultType == "" {
		qm.ResultType = resultTypeMonitorsList
	}
	if qm.OutputType == "" {
		qm.OutputType = outputTypeDefault
	}
	if qm.SearchQuery == "" {
		qm.SearchQuery = "muted:false"
	}
}

func (d *Datasource) query(ctx context.Context, query backend.DataQuery) backend.DataResponse {
	var qm queryModel
	if err := json.Unmarshal(query.JSON, &qm); err != nil {
		return backend.ErrDataResponse(backend.StatusBadRequest, fmt.Sprintf("json unmarshal: %v", err.Error()))
	}
	qm.normalize()

	log.DefaultLogger.Info("Open Datadog query started",
		"datasource_key", d.datasourceKey,
		"ref_id", query.RefID,
		"datadog_query_type", qm.DatadogQueryType,
		"search_type", qm.SearchType,
		"result_type", qm.ResultType,
		"output_type", qm.OutputType,
		"search_query", qm.SearchQuery,
	)

	if qm.DatadogQueryType != topQueryTypeMonitor {
		note := fmt.Sprintf("Note: %s query type is not available yet.", queryTypeDisplayName(qm.DatadogQueryType))
		log.DefaultLogger.Info("Open Datadog query type is not available yet",
			"datasource_key", d.datasourceKey,
			"ref_id", query.RefID,
			"datadog_query_type", qm.DatadogQueryType,
			"note", note,
		)
		return backend.DataResponse{Frames: data.Frames{unavailableQueryTypeFrame(note)}}
	}

	if d.isCacheExpired() {
		log.DefaultLogger.Info("Open Datadog monitor cache expired or empty; refreshing before query",
			"datasource_key", d.datasourceKey,
			"cache_ttl_seconds", d.settings.CacheTTL,
		)
		if err := d.refreshMonitorCache(ctx); err != nil {
			log.DefaultLogger.Error("Open Datadog monitor cache refresh failed before query",
				"datasource_key", d.datasourceKey,
				"error", err,
			)
		}
	} else {
		log.DefaultLogger.Info("Open Datadog monitor cache is valid",
			"datasource_key", d.datasourceKey,
			"cache_items", d.cacheSize(),
			"cache_updated_at", d.cacheUpdatedAt.Format(time.RFC3339),
		)
	}

	if qm.OutputType == outputTypeZabbixProblems {
		rows, err := d.executeMonitorQuery(ctx, qm)
		if err != nil {
			return backend.ErrDataResponse(backend.StatusInternal, err.Error())
		}

		frame := normalizedRowsToZabbixProblemsFrame("datadog_zabbix_problems", rows)
		log.DefaultLogger.Info("Open Datadog zabbix problems output query finished",
			"datasource_key", d.datasourceKey,
			"ref_id", query.RefID,
			"search_type", qm.SearchType,
			"result_type", qm.ResultType,
			"output_type", qm.OutputType,
			"rows", len(rows),
		)

		return backend.DataResponse{Frames: data.Frames{frame}}
	}

	if qm.ResultType != resultTypeMonitorsList {
		rows, err := d.executeMonitorCountQuery(ctx, qm)
		if err != nil {
			return backend.ErrDataResponse(backend.StatusInternal, err.Error())
		}

		frame := countRowsToFrame(qm.ResultType, rows)
		log.DefaultLogger.Info("Open Datadog count query finished",
			"datasource_key", d.datasourceKey,
			"ref_id", query.RefID,
			"search_type", qm.SearchType,
			"result_type", qm.ResultType,
			"rows", len(rows),
		)

		return backend.DataResponse{Frames: data.Frames{frame}}
	}

	rows, err := d.executeMonitorQuery(ctx, qm)
	if err != nil {
		return backend.ErrDataResponse(backend.StatusInternal, err.Error())
	}

	frame := normalizedRowsToFrame("datadog_monitors", rows)
	log.DefaultLogger.Info("Open Datadog query finished",
		"datasource_key", d.datasourceKey,
		"ref_id", query.RefID,
		"search_type", qm.SearchType,
		"result_type", qm.ResultType,
		"output_type", qm.OutputType,
		"rows", len(rows),
	)

	return backend.DataResponse{Frames: data.Frames{frame}}
}

func unavailableQueryTypeFrame(note string) *data.Frame {
	return data.NewFrame("query_type_unavailable", data.NewField("note", nil, []string{note}))
}

func queryTypeDisplayName(value string) string {
	switch value {
	case "query":
		return "Query"
	case "raw_query":
		return "Raw Query"
	case "arithmetic":
		return "Arithmetic"
	case "rum":
		return "RUM"
	case "logs":
		return "Logs"
	case "apm_spans":
		return "APM Spans"
	case "monitor":
		return "Monitor"
	case "events":
		return "Events"
	case "slo":
		return "SLO"
	default:
		value = strings.TrimSpace(value)
		if value == "" {
			return "Unknown"
		}
		return value
	}
}

func (d *Datasource) CheckHealth(ctx context.Context, req *backend.CheckHealthRequest) (*backend.CheckHealthResult, error) {
	if req.PluginContext.DataSourceInstanceSettings != nil {
		settings, err := models.LoadPluginSettings(*req.PluginContext.DataSourceInstanceSettings)
		if err != nil {
			return &backend.CheckHealthResult{Status: backend.HealthStatusError, Message: "Unable to load settings"}, nil
		}
		d.settings = settings
		d.client = newDatadogClient(settings)
	}

	if d.settings.APIURL == "" {
		return &backend.CheckHealthResult{Status: backend.HealthStatusError, Message: "API URL / Region is missing"}, nil
	}
	if d.settings.OrgURL == "" {
		return &backend.CheckHealthResult{Status: backend.HealthStatusError, Message: "Organization URL is missing"}, nil
	}
	if d.settings.Secrets == nil || d.settings.Secrets.APIKey == "" {
		return &backend.CheckHealthResult{Status: backend.HealthStatusError, Message: "API key is missing"}, nil
	}
	if d.settings.Secrets == nil || d.settings.Secrets.APPKey == "" {
		return &backend.CheckHealthResult{Status: backend.HealthStatusError, Message: "APP key is missing"}, nil
	}

	log.DefaultLogger.Info("Open Datadog health check started",
		"datasource_key", d.datasourceKey,
		"api_url", d.settings.APIURL,
		"org_url", d.settings.OrgURL,
	)

	if err := d.refreshMonitorCache(ctx); err != nil {
		log.DefaultLogger.Error("Open Datadog health check failed", "datasource_key", d.datasourceKey, "error", err)
		return &backend.CheckHealthResult{Status: backend.HealthStatusError, Message: err.Error()}, nil
	}

	message := fmt.Sprintf("Connected successfully. Monitor cache loaded with %d monitors.", d.cacheSize())
	log.DefaultLogger.Info("Open Datadog health check finished", "datasource_key", d.datasourceKey, "message", message)

	return &backend.CheckHealthResult{Status: backend.HealthStatusOk, Message: message}, nil
}
