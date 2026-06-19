# Open Datadog

Open Datadog is a Grafana App Plugin focused on bringing Datadog observability data into Grafana through a backend datasource.

This first version is focused on **Datadog monitors**. The app currently provides a datasource that connects to a single Datadog organization, queries monitor APIs, normalizes the response into Grafana DataFrames, and prepares the data for dashboards, tables, and future app panels.

## Current capabilities

### Datadog datasource

The datasource connects to one Datadog organization using:

- Datadog API URL / Region
- Datadog Organization URL
- Datadog API key
- Datadog Application key

Credentials are stored using Grafana secure fields.

### Health check and cache

When the datasource is saved and tested, Open Datadog validates the Datadog connection and preloads the monitor cache using:

```text
GET /api/v1/monitor
```

The cache stores the full monitor payload for the configured datasource instance. It is used to enrich monitor group responses and reduce unnecessary API calls.

Current fixed settings:

| Setting | Value |
| --- | ---: |
| Cache TTL | 7200 seconds |
| API Timeout | 120 seconds |

### Monitor query editor

The query editor currently supports the **Monitors** query type.

Other query types may appear in the editor as placeholders for future phases. When selected, they display a note informing that the query type is not available yet.

Available monitor search types:

| Search type | Datadog endpoint | Description |
| --- | --- | --- |
| Individual | `/api/v1/monitor/search` | Searches individual monitors. |
| Group | `/api/v1/monitor/groups/search` | Searches monitor groups. |
| All | Both search endpoints | Consolidates individual monitors and monitor groups. |

The query field accepts Datadog monitor search syntax, for example:

```text
muted:false
```

or:

```text
status:(alert OR ok OR "no data" OR warn)
```

### Result types

The datasource can return monitor data as a list or as aggregated counters.

Available result types:

| Result type | Behavior |
| --- | --- |
| Monitors list | Returns normalized monitor rows. |
| Count by Status | Uses the `counts.status` block returned by Datadog. |
| Count by Type | Uses the `counts.type` block returned by Datadog. |
| Count by Tag | Uses the `counts.tag` block returned by Datadog. |
| Count by Mute status | Uses the `counts.muted` block returned by Datadog. |

For `All` with a count result type, Open Datadog sums the aggregated counts returned by both Datadog search endpoints.

### Output modes

For monitor list queries, Open Datadog supports two output modes:

| Output | Description |
| --- | --- |
| Default | Returns a table-friendly normalized DataFrame. |
| Zabbix Problems | Returns a single `Problems` JSON field that can be consolidated with a Zabbix query. |

The `Zabbix Problems` output is intended for dashboards that need to combine Datadog monitor data with Zabbix problem data using a common JSON-like structure.

## Normalized monitor fields

The default monitor list output returns the following fields:

| Field | Description |
| --- | --- |
| `org_url` | Datadog organization URL configured in the datasource. |
| `id` | Monitor ID. |
| `type` | Datadog monitor type. |
| `name` | Monitor name. |
| `message` | Monitor message. |
| `query` | Datadog monitor query. |
| `multi` | Indicates whether the monitor is a multi-alert monitor. |
| `priority` | Datadog monitor priority. |
| `tags` | Normalized tags. |
| `status` | Monitor status returned by Datadog. |
| `last_triggered_ts` | Last triggered timestamp. |
| `muted_until_ts` | Mute expiration timestamp, when available. |
| `monitor_url` | Direct link to the Datadog monitor. |
| `source` | `monitor` or `group_monitor`. |
| `raw_json` | Original Datadog payload for troubleshooting and advanced use cases. |

## Important behavior and peculiarities

### Organization URL

The Organization URL is not used for API calls. It is used to build direct monitor links in the `monitor_url` field.

Example:

```text
https://company_name.datadoghq.com/monitor/123456
```

### Monitor cache enrichment

Monitor groups are enriched using the monitor cache when the group payload contains a `monitor_id` matching a cached monitor `id`.

If the cached monitor is not available, Open Datadog still returns the group monitor row without forcing a cache refresh during the query execution.

### Tags for monitor groups

For monitor list output, group monitor tags are normalized by combining group-related tags with cached monitor tags when available.

For `Count by Tag`, Open Datadog does not recalculate tags from normalized rows. It uses the aggregated `counts.tag` values returned directly by the Datadog search APIs.

### Search type `All`

When using `All` with `Monitors list`, Open Datadog consolidates individual monitors and monitor groups while avoiding duplicate representation of multi-alert monitors.

Current behavior:

| Source | Condition | Returned in `All` list |
| --- | --- | --- |
| `monitor` | `multi = false` | Yes |
| `monitor` | `multi = true` | No |
| `group_monitor` | Any | Yes |

This keeps standalone monitors visible while relying on group monitor rows to represent multi-alert monitor groups.

## Roadmap

Planned next phases:

1. Add a React-based monitor visualization panel/widget.
2. Add Datadog metrics query support to the datasource.
3. Prepare the app for additional Datadog observability data sources in future phases.

## Documentation

Project repository:

```text
https://github.com/juanlamarao/itguy-open-datadog-app
```
