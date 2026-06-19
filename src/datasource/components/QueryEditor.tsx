import React, { CSSProperties, FormEvent } from 'react';
import { QueryEditorProps, SelectableValue } from '@grafana/data';
import { Button, Icon, Input, Select, Tooltip } from '@grafana/ui';
import { DataSource } from '../datasource';
import {
  DatadogMonitorResultType,
  DatadogMonitorSearchType,
  DatadogOutputType,
  DatadogQuery,
  DatadogQueryType,
  OpenDatadogDataSourceOptions,
} from '../types';

type Props = QueryEditorProps<DataSource, DatadogQuery, OpenDatadogDataSourceOptions>;

type QueryTypeOption = {
  label: string;
  value: DatadogQueryType;
};

type SearchTypeOption = {
  label: string;
  value: DatadogMonitorSearchType;
};

type OutputTypeOption = {
  label: string;
  value: DatadogOutputType;
};

const TITLE_COLOR = '#CCCCDC';
const DESCRIPTION_COLOR = '#8E8E9A';
const ATTENTION_COLOR = '#FFB357';

const QUERY_TYPE_OPTIONS: QueryTypeOption[] = [
  { label: 'Monitors', value: 'monitor' },
  { label: 'Metrics', value: 'query' },
  // { label: 'Raw Query', value: 'raw_query' },
  // { label: 'Arithmetic', value: 'arithmetic' },
  // { label: 'RUM', value: 'rum' },
  // { label: 'Logs', value: 'logs' },
  // { label: 'APM Spans', value: 'apm_spans' },
  // { label: 'Events', value: 'events' },
  // { label: 'SLO', value: 'slo' },
];

const SEARCH_TYPE_OPTIONS: SearchTypeOption[] = [
  { label: 'Individual', value: 'monitors' },
  { label: 'Group', value: 'group_monitors' },
  { label: 'All', value: 'all' },
];

const RESULT_TYPE_OPTIONS: Array<SelectableValue<DatadogMonitorResultType>> = [
  { label: 'Monitors list', value: 'monitors_list' },
  { label: 'Count by Status', value: 'count_by_status' },
  { label: 'Count by Type', value: 'count_by_type' },
  { label: 'Count by Tag', value: 'count_by_tag' },
  { label: 'Count by Mute status', value: 'count_by_mute_status' },
];

const OUTPUT_TYPE_OPTIONS: OutputTypeOption[] = [
  { label: 'Default', value: 'default' },
  { label: 'Zabbix Problems', value: 'zabbix_problems' },
];

const OUTPUT_TOOLTIP =
  'Default returns a table. Zabbix Problems returns a data structure that can be consolidated with a Zabbix query.';

const rowStyle: CSSProperties = {
  display: 'grid',
  gridTemplateColumns: '180px minmax(0, 1fr)',
  gap: 4,
  alignItems: 'center',
  width: '100%',
};

const labelStyle: CSSProperties = {
  alignSelf: 'stretch',
  display: 'flex',
  alignItems: 'center',
  justifyContent: 'space-between',
  gap: 8,
  height: 32,
  minHeight: 32,
  padding: '0 8px',
  borderRadius: 6,
  background: 'rgba(204, 204, 220, 0.08)',
  color: TITLE_COLOR,
  fontWeight: 500,
};

const labelTextStyle: CSSProperties = {
  overflow: 'hidden',
  textOverflow: 'ellipsis',
  whiteSpace: 'nowrap',
};

const labelTooltipIconStyle: CSSProperties = {
  display: 'inline-flex',
  alignItems: 'center',
  color: DESCRIPTION_COLOR,
  flex: '0 0 auto',
};

const tabsContainerStyle: CSSProperties = {
  display: 'inline-flex',
  alignItems: 'center',
  gap: 0,
  height: 32,
  minHeight: 32,
  padding: 2,
  border: '1px solid rgba(204, 204, 220, 0.25)',
  borderRadius: 6,
  overflow: 'visible',
  maxWidth: '100%',
};

const baseTabStyle: CSSProperties = {
  height: 26,
  minHeight: 26,
  padding: 0,
  border: 0,
  borderRadius: 4,
  background: 'transparent',
  color: DESCRIPTION_COLOR,
  cursor: 'pointer',
  fontSize: 14,
  fontWeight: 400,
};

const activeTabStyle: CSSProperties = {
  ...baseTabStyle,
  color: TITLE_COLOR,
  fontWeight: 400,
};

const tabValueStyle: CSSProperties = {
  display: 'flex',
  alignItems: 'center',
  height: 26,
  minHeight: 26,
  padding: '0 16px',
  borderRadius: 4,
};

const activeTabValueStyle: CSSProperties = {
  ...tabValueStyle,
  background: 'rgba(204, 204, 220, 0.12)',
};

const fieldWrapperStyle: CSSProperties = {
  minHeight: 32,
  height: 32,
  borderRadius: 6,
  width: '100%',
};

const inputStyle: CSSProperties = {
  height: 32,
  minHeight: 32,
  borderRadius: 6,
  padding: '0px 0px 0px 8px',
  width: '100%',
};

const noteStyle: CSSProperties = {
  minHeight: 32,
  height: 32,
  display: 'flex',
  alignItems: 'center',
  color: ATTENTION_COLOR,
  fontWeight: 500,
  padding: '0 8px',
  border: '1px solid rgba(255, 179, 87, 0.35)',
  background: 'rgba(255, 179, 87, 0.08)',
  borderRadius: 6,
};

function getDatadogQueryType(query: DatadogQuery): DatadogQueryType {
  return query.datadogQueryType || 'monitor';
}

function getMonitorSearchType(query: DatadogQuery): DatadogMonitorSearchType {
  return query.searchType || query.queryType || 'monitors';
}

function getMonitorResultType(query: DatadogQuery): DatadogMonitorResultType {
  return query.resultType || 'monitors_list';
}

function getOutputType(query: DatadogQuery): DatadogOutputType {
  return query.outputType || 'default';
}

function getQueryTypeLabel(value: DatadogQueryType): string {
  return QUERY_TYPE_OPTIONS.find((option) => option.value === value)?.label ?? value;
}

function getSelectedResultType(value?: DatadogMonitorResultType): SelectableValue<DatadogMonitorResultType> {
  return RESULT_TYPE_OPTIONS.find((option) => option.value === value) ?? RESULT_TYPE_OPTIONS[0];
}

function EditorRow({ label, tooltip, children }: { label: string; tooltip?: string; children: React.ReactNode }) {
  return (
    <div style={rowStyle}>
      <div style={labelStyle}>
        <span style={labelTextStyle}>{label}</span>
        {tooltip && (
          <Tooltip content={tooltip} placement="top">
            <span style={labelTooltipIconStyle}>
              <Icon name="info-circle" size="sm" />
            </span>
          </Tooltip>
        )}
      </div>
      <div>{children}</div>
    </div>
  );
}

function QueryTypeTabs({ value, onChange }: { value: DatadogQueryType; onChange: (value: DatadogQueryType) => void }) {
  return (
    <div style={tabsContainerStyle}>
      {QUERY_TYPE_OPTIONS.map((option) => {
        const isActive = option.value === value;
        return (
          <button
            key={option.value}
            type="button"
            style={isActive ? activeTabStyle : baseTabStyle}
            onClick={() => onChange(option.value)}
          >
            <span style={isActive ? activeTabValueStyle : tabValueStyle}>{option.label}</span>
          </button>
        );
      })}
    </div>
  );
}

function SearchTypeTabs({ value, onChange }: { value: DatadogMonitorSearchType; onChange: (value: DatadogMonitorSearchType) => void }) {
  return (
    <div style={tabsContainerStyle}>
      {SEARCH_TYPE_OPTIONS.map((option) => {
        const isActive = option.value === value;
        return (
          <button
            key={option.value}
            type="button"
            style={isActive ? activeTabStyle : baseTabStyle}
            onClick={() => onChange(option.value)}
          >
            <span style={isActive ? activeTabValueStyle : tabValueStyle}>{option.label}</span>
          </button>
        );
      })}
    </div>
  );
}

function OutputTypeTabs({ value, onChange }: { value: DatadogOutputType; onChange: (value: DatadogOutputType) => void }) {
  return (
    <div style={tabsContainerStyle}>
      {OUTPUT_TYPE_OPTIONS.map((option) => {
        const isActive = option.value === value;
        return (
          <button
            key={option.value}
            type="button"
            style={isActive ? activeTabStyle : baseTabStyle}
            onClick={() => onChange(option.value)}
          >
            <span style={isActive ? activeTabValueStyle : tabValueStyle}>{option.label}</span>
          </button>
        );
      })}
    </div>
  );
}

export function QueryEditor({ query, onChange, onRunQuery }: Props) {
  const datadogQueryType = getDatadogQueryType(query);
  const searchType = getMonitorSearchType(query);
  const resultType = getMonitorResultType(query);
  const outputType = getOutputType(query);

  const onDatadogQueryTypeChange = (value: DatadogQueryType) => {
    onChange({
      ...query,
      datadogQueryType: value,
      searchType: query.searchType || query.queryType || 'monitors',
      resultType: query.resultType || 'monitors_list',
      outputType: query.outputType || 'default',
      searchQuery: query.searchQuery || 'muted:false',
    });
  };

  const onSearchTypeChange = (value: DatadogMonitorSearchType) => {
    onChange({ ...query, datadogQueryType: 'monitor', searchType: value, queryType: value });
  };

  const onResultTypeChange = (value: SelectableValue<DatadogMonitorResultType>) => {
    const nextResultType = value.value || 'monitors_list';
    onChange({
      ...query,
      datadogQueryType: 'monitor',
      resultType: nextResultType,
      outputType: nextResultType === 'monitors_list' ? outputType : 'default',
    });
  };

  const onOutputTypeChange = (value: DatadogOutputType) => {
    onChange({
      ...query,
      datadogQueryType: 'monitor',
      outputType: value,
      resultType: value === 'zabbix_problems' ? 'monitors_list' : resultType,
    });
  };

  const onSearchQueryChange = (event: FormEvent<HTMLInputElement>) => {
    onChange({ ...query, searchQuery: event.currentTarget.value });
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 4, width: '100%' }}>
      <style>
        {`
          .open-datadog-query-select [class$="-control"],
          .open-datadog-query-select [class*="-control"] {
            min-height: 32px;
            border-radius: 6px;
          }

          .open-datadog-query-select [class$="-ValueContainer"],
          .open-datadog-query-select [class*="-ValueContainer"] {
            min-height: 32px;
            padding: 0 0 0 8px;
          }

          .open-datadog-query-select,
          .open-datadog-query-input,
          .open-datadog-query-select > div {
            width: 100%;
          }

          .open-datadog-query-select [class$="-control"],
          .open-datadog-query-select [class*="-control"] {
            width: 100%;
          }

          .open-datadog-query-select [class$="-Input"],
          .open-datadog-query-select [class*="-Input"] {
            min-height: 32px;
            margin: 0;
            padding: 0 0 0 8px;
          }

          .open-datadog-run-query-button {
            border-radius: 6px;
          }
        `}
      </style>
      <EditorRow label="Query type">
        <QueryTypeTabs value={datadogQueryType} onChange={onDatadogQueryTypeChange} />
      </EditorRow>

      {datadogQueryType !== 'monitor' ? (
        <EditorRow label="Status">
          <div style={noteStyle}>Note: &quot;{getQueryTypeLabel(datadogQueryType)}&quot; query type is not available yet.</div>
        </EditorRow>
      ) : (
        <>
          <EditorRow label="Search type">
            <SearchTypeTabs value={searchType} onChange={onSearchTypeChange} />
          </EditorRow>

          <EditorRow label="Result type">
            <div className="open-datadog-query-select" style={fieldWrapperStyle}>
              <Select
                options={RESULT_TYPE_OPTIONS}
                value={getSelectedResultType(resultType)}
                onChange={onResultTypeChange}
              />
            </div>
          </EditorRow>

          <EditorRow label="Query">
            <Input
              id="query-editor-search-query"
              className="open-datadog-query-input"
              onChange={onSearchQueryChange}
              value={query.searchQuery || ''}
              placeholder={'Optional. Datadog monitor filter query. Example : status:(alert OR ok OR "no data" OR warn)'}
              style={inputStyle}
            />
          </EditorRow>

          {resultType === 'monitors_list' && (
            <EditorRow label="Output" tooltip={OUTPUT_TOOLTIP}>
              <OutputTypeTabs value={outputType} onChange={onOutputTypeChange} />
            </EditorRow>
          )}

          <div style={{ marginTop: 4 }}>
            <Button type="button" icon="play" className="open-datadog-run-query-button" onClick={onRunQuery}>
              Run query
            </Button>
          </div>
        </>
      )}
    </div>
  );
}
