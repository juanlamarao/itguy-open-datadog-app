package models

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

const (
	DefaultAPIURL            = "https://api.datadoghq.com"
	DefaultCacheTTLSeconds   = int64(7200)
	DefaultAPITimeoutSeconds = int64(120)
)

type PluginSettings struct {
	APIURL     string                `json:"apiUrl"`
	OrgURL     string                `json:"orgUrl"`
	Debug      bool                  `json:"debug"`
	CacheTTL   int64                 `json:"cacheTTL"`
	APITimeout int64                 `json:"apiTimeout"`
	Secrets    *SecretPluginSettings `json:"-"`
}

type SecretPluginSettings struct {
	APIKey string `json:"apiKey"`
	APPKey string `json:"appKey"`
}

func LoadPluginSettings(source backend.DataSourceInstanceSettings) (*PluginSettings, error) {
	settings := PluginSettings{}
	if len(source.JSONData) > 0 {
		if err := json.Unmarshal(source.JSONData, &settings); err != nil {
			return nil, fmt.Errorf("could not unmarshal PluginSettings json: %w", err)
		}
	}

	settings.APIURL = NormalizeAPIURL(settings.APIURL)
	settings.OrgURL = strings.TrimRight(strings.TrimSpace(settings.OrgURL), "/")
	settings.CacheTTL = DefaultCacheTTLSeconds
	settings.APITimeout = DefaultAPITimeoutSeconds
	settings.Secrets = loadSecretPluginSettings(source.DecryptedSecureJSONData)

	return &settings, nil
}

func NormalizeAPIURL(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return DefaultAPIURL
	}

	switch strings.ToLower(value) {
	case "us1", "us1 / default", "default":
		return "https://api.datadoghq.com"
	case "us3":
		return "https://api.us3.datadoghq.com"
	case "us5":
		return "https://api.us5.datadoghq.com"
	case "eu":
		return "https://api.datadoghq.eu"
	case "us1-fed", "us1_fed", "fed", "gov":
		return "https://api.ddog-gov.com"
	default:
		return strings.TrimRight(value, "/")
	}
}

func loadSecretPluginSettings(source map[string]string) *SecretPluginSettings {
	return &SecretPluginSettings{
		APIKey: source["apiKey"],
		APPKey: source["appKey"],
	}
}
