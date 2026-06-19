import { DataSourceJsonData } from '@grafana/data';
import { DataQuery } from '@grafana/schema';

export type DatadogQueryType =
  | 'query'
  | 'raw_query'
  | 'arithmetic'
  | 'rum'
  | 'logs'
  | 'apm_spans'
  | 'monitor'
  | 'events'
  | 'slo';

export type DatadogMonitorSearchType = 'monitors' | 'group_monitors' | 'all';

export type DatadogOutputType = 'default' | 'zabbix_problems';

export type DatadogMonitorResultType =
  | 'monitors_list'
  | 'count_by_status'
  | 'count_by_type'
  | 'count_by_tag'
  | 'count_by_mute_status';

export interface DatadogQuery extends DataQuery {
  datadogQueryType: DatadogQueryType;
  searchType: DatadogMonitorSearchType;
  resultType: DatadogMonitorResultType;
  outputType: DatadogOutputType;
  searchQuery: string;

  /**
   * Legacy field kept so existing dashboard JSON created during phase 1 keeps working.
   */
  queryType?: DatadogMonitorSearchType;
}

export const DEFAULT_QUERY: Partial<DatadogQuery> = {
  datadogQueryType: 'monitor',
  searchType: 'monitors',
  resultType: 'monitors_list',
  outputType: 'default',
  searchQuery: 'muted:false',
};

/**
 * Options configured for each DataSource instance.
 */
export interface OpenDatadogDataSourceOptions extends DataSourceJsonData {
  apiUrl?: string;
  orgUrl?: string;
  debug?: boolean;
}

/**
 * Values used in the backend, but never sent over HTTP to the frontend.
 */
export interface OpenDatadogSecureJsonData {
  apiKey?: string;
  appKey?: string;
}
