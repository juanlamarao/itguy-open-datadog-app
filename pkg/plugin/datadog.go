package plugin

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
	"github.com/itguy/open-datadog-datasource/pkg/models"
)

type datadogClient struct {
	settings   *models.PluginSettings
	httpClient *http.Client
}

func newDatadogClient(settings *models.PluginSettings) *datadogClient {
	return &datadogClient{
		settings: settings,
		httpClient: &http.Client{
			Timeout: time.Duration(settings.APITimeout) * time.Second,
		},
	}
}

func (c *datadogClient) get(ctx context.Context, datasourceKey string, endpoint string, params url.Values) ([]byte, int, error) {
	apiURL := strings.TrimRight(c.settings.APIURL, "/")
	requestURL := apiURL + endpoint
	if len(params) > 0 {
		requestURL += "?" + params.Encode()
	}

	log.DefaultLogger.Info("Datadog API request",
		"datasource_key", datasourceKey,
		"method", http.MethodGet,
		"url", requestURL,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("create Datadog request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("DD-API-KEY", c.settings.Secrets.APIKey)
	req.Header.Set("DD-APPLICATION-KEY", c.settings.Secrets.APPKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("execute Datadog request %s: %w", endpoint, err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("read Datadog response %s: %w", endpoint, err)
	}

	previewLimit := 2048
	if c.settings.Debug {
		previewLimit = 16384
	}

	log.DefaultLogger.Info("Datadog API response",
		"datasource_key", datasourceKey,
		"method", http.MethodGet,
		"url", requestURL,
		"status", resp.StatusCode,
		"bytes", len(body),
		"body_preview", previewBody(body, previewLimit),
	)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return body, resp.StatusCode, fmt.Errorf("Datadog API returned status %d for %s: %s", resp.StatusCode, endpoint, previewBody(body, 512))
	}

	return body, resp.StatusCode, nil
}

func previewBody(body []byte, limit int) string {
	text := strings.TrimSpace(string(body))
	if limit <= 0 || len(text) <= limit {
		return text
	}
	return text[:limit] + "...<truncated>"
}
