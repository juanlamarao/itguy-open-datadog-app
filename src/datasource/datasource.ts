import { CoreApp, DataSourceInstanceSettings, ScopedVars } from '@grafana/data';
import { DataSourceWithBackend, getTemplateSrv } from '@grafana/runtime';

import { DatadogQuery, DEFAULT_QUERY, OpenDatadogDataSourceOptions } from './types';

export class DataSource extends DataSourceWithBackend<DatadogQuery, OpenDatadogDataSourceOptions> {
  constructor(instanceSettings: DataSourceInstanceSettings<OpenDatadogDataSourceOptions>) {
    super(instanceSettings);
  }

  getDefaultQuery(_: CoreApp): Partial<DatadogQuery> {
    return DEFAULT_QUERY;
  }

  applyTemplateVariables(query: DatadogQuery, scopedVars: ScopedVars): DatadogQuery {
    return {
      ...query,
      searchQuery: getTemplateSrv().replace(query.searchQuery || '', scopedVars),
    };
  }

  filterQuery(query: DatadogQuery): boolean {
    return Boolean(query.datadogQueryType || query.searchType || query.queryType || query.searchQuery);
  }
}
