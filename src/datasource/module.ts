import { DataSourcePlugin } from '@grafana/data';
import { DataSource } from './datasource';
import { ConfigEditor } from './components/ConfigEditor';
import { QueryEditor } from './components/QueryEditor';
import { DatadogQuery, OpenDatadogDataSourceOptions } from './types';

export const plugin = new DataSourcePlugin<DataSource, DatadogQuery, OpenDatadogDataSourceOptions>(DataSource)
  .setConfigEditor(ConfigEditor)
  .setQueryEditor(QueryEditor);
