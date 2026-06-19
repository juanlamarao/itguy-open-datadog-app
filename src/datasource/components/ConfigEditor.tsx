import React, { CSSProperties, FormEvent } from 'react';
import { DataSourcePluginOptionsEditorProps, SelectableValue } from '@grafana/data';
import { Icon, Input, SecretInput, Select, Switch, Tooltip } from '@grafana/ui';
import { OpenDatadogDataSourceOptions, OpenDatadogSecureJsonData } from '../types';

interface Props extends DataSourcePluginOptionsEditorProps<OpenDatadogDataSourceOptions, OpenDatadogSecureJsonData> {}

const TITLE_COLOR = '#CCCCDC';
const DESCRIPTION_COLOR = '#8E8E9A';
const CONTENT_WIDTH = 860;

const API_URL_OPTIONS: Array<SelectableValue<string>> = [
  { label: 'US1 / Default', value: 'https://api.datadoghq.com' },
  { label: 'US3', value: 'https://api.us3.datadoghq.com' },
  { label: 'US5', value: 'https://api.us5.datadoghq.com' },
  { label: 'EU', value: 'https://api.datadoghq.eu' },
  { label: 'US1-FED', value: 'https://api.ddog-gov.com' },
];

const containerStyle: CSSProperties = {
  maxWidth: CONTENT_WIDTH,
  width: '100%',
};

const introDescriptionStyle: CSSProperties = {
  color: DESCRIPTION_COLOR,
  fontSize: '1rem',
  lineHeight: 1.45,
  margin: 0,
};

const sectionTitleStyle: CSSProperties = {
  color: TITLE_COLOR,
  fontSize: '1.57143rem',
  fontWeight: 600,
  lineHeight: 1.2,
  margin: 0,
};

const sectionSubtitleStyle: CSSProperties = {
  color: TITLE_COLOR,
  fontSize: '1rem',
  fontWeight: 500,
  lineHeight: 1.35,
  marginTop: 12,
};

const sectionDescriptionStyle: CSSProperties = {
  color: DESCRIPTION_COLOR,
  fontSize: '0.857143rem',
  lineHeight: 1.45,
  marginTop: 4,
};

const dividerStyle: CSSProperties = {
  border: 0,
  borderTop: '1px solid rgba(204, 204, 220, 0.18)',
  margin: '28px 0',
};

const fieldsStackStyle: CSSProperties = {
  display: 'flex',
  flexDirection: 'column',
  gap: 4,
  marginTop: 18,
};

const fieldRowStyle: CSSProperties = {
  display: 'grid',
  gridTemplateColumns: '260px minmax(0, 1fr)',
  gap: 4,
  alignItems: 'center',
  width: '100%',
};

const fieldInfoStyle: CSSProperties = {
  display: 'flex',
  alignItems: 'center',
  justifyContent: 'space-between',
  gap: 8,
  height: 32,
  padding: '0 8px',
  borderRadius: 6,
  background: 'rgba(204, 204, 220, 0.08)',
};

const fieldLabelStyle: CSSProperties = {
  color: TITLE_COLOR,
  fontSize: 12,
  fontWeight: 500,
  lineHeight: 1.25,
  flex: '1 1 auto',
  minWidth: 0,
  overflow: 'hidden',
  textOverflow: 'ellipsis',
  whiteSpace: 'nowrap',
};

const fieldLabelContentStyle: CSSProperties = {
  display: 'block',
  flex: '1 1 auto',
  minWidth: 0,
  overflow: 'hidden',
  textOverflow: 'ellipsis',
  whiteSpace: 'nowrap',
};

const fieldTooltipIconStyle: CSSProperties = {
  display: 'inline-flex',
  alignItems: 'center',
  justifyContent: 'center',
  flex: '0 0 auto',
  color: DESCRIPTION_COLOR,
  cursor: 'help',
};

const fieldValueStyle: CSSProperties = {
  minWidth: 0,
  width: '100%',
  height: 32,
  display: 'flex',
  alignItems: 'center',
};

const inputStyle: CSSProperties = {
  width: '100%',
  height: 32,
  borderRadius: 6,
  padding: '0px 0px 0px 8px',
};

const fixedValueStyle: CSSProperties = {
  width: '100%',
  height: 32,
  display: 'flex',
  alignItems: 'center',
  padding: '0px 0px 0px 8px',
  border: '1px solid rgba(204, 204, 220, 0.25)',
  borderRadius: 6,
  color: DESCRIPTION_COLOR,
  background: 'rgba(204, 204, 220, 0.04)',
  boxSizing: 'border-box',
};

const debugModeStyle: CSSProperties = {
  display: 'flex',
  alignItems: 'center',
  justifyContent: 'space-between',
  gap: 16,
  width: '100%',
  marginTop: 8,
};

function getSelectedApiUrl(apiUrl?: string): SelectableValue<string> | undefined {
  if (!apiUrl) {
    return API_URL_OPTIONS[0];
  }

  return API_URL_OPTIONS.find((option) => option.value === apiUrl) ?? { label: apiUrl, value: apiUrl };
}

function ConfigField({ label, tooltip, children }: { label: string; tooltip?: string; children: React.ReactNode }) {
  return (
    <div style={fieldRowStyle}>
      <div style={fieldInfoStyle}>
        <div style={fieldLabelStyle}>
          <span style={fieldLabelContentStyle}>{label}</span>
        </div>
        {tooltip && (
          <Tooltip content={tooltip} placement="top">
            <span style={fieldTooltipIconStyle}>
              <Icon name="info-circle" size="sm" />
            </span>
          </Tooltip>
        )}
      </div>
      <div style={fieldValueStyle}>{children}</div>
    </div>
  );
}

export function ConfigEditor(props: Props) {
  const { onOptionsChange, options } = props;
  const { jsonData, secureJsonData } = options;
  const secureJsonFields = options.secureJsonFields ?? {};

  const onJsonDataChange = <T extends keyof OpenDatadogDataSourceOptions>(field: T, value: OpenDatadogDataSourceOptions[T]) => {
    onOptionsChange({
      ...options,
      jsonData: {
        ...jsonData,
        [field]: value,
      },
    });
  };

  const onApiUrlChange = (value: SelectableValue<string>) => {
    onJsonDataChange('apiUrl', value.value || '');
  };

  const onOrgUrlChange = (event: FormEvent<HTMLInputElement>) => {
    onJsonDataChange('orgUrl', event.currentTarget.value);
  };

  const onDebugChange = (event: FormEvent<HTMLInputElement>) => {
    onJsonDataChange('debug', event.currentTarget.checked);
  };

  const onSecureJsonDataChange = <T extends keyof OpenDatadogSecureJsonData>(field: T, value: string) => {
    onOptionsChange({
      ...options,
      secureJsonData: {
        ...secureJsonData,
        [field]: value,
      },
    });
  };

  const onResetSecureField = (field: keyof OpenDatadogSecureJsonData) => {
    onOptionsChange({
      ...options,
      secureJsonFields: {
        ...secureJsonFields,
        [field]: false,
      },
      secureJsonData: {
        ...secureJsonData,
        [field]: '',
      },
    });
  };

  return (
    <div style={containerStyle}>
      <style>
        {`
          .open-datadog-config-value,
          .open-datadog-config-value > div {
            width: 100%;
            border-radius: 6px;
          }

          .open-datadog-config-select [class$="-control"],
          .open-datadog-config-select [class*="-control"] {
            width: 100%;
            height: 32px;
            border-radius: 6px;
          }

          .open-datadog-config-select [class$="-ValueContainer"],
          .open-datadog-config-select [class*="-ValueContainer"] {
            height: 32px;
            padding: 0 0 0 8px;
          }

          .open-datadog-config-select [class$="-Input"],
          .open-datadog-config-select [class*="-Input"] {
            height: 32px;
            margin: 0;
            padding: 0 0 0 8px;
            border-radius: 6px;
          }

          .open-datadog-config-input input,
          .open-datadog-config-secret input {
            width: 100%;
            height: 32px;
            border-radius: 6px;
            padding: 0 0 0 8px;
          }

          .open-datadog-config-secret > div,
          .open-datadog-config-secret label {
            width: 100%;
          }

          .open-datadog-config-secret button {
            border-radius: 6px;
          }
        `}
      </style>

      <p style={introDescriptionStyle}>
        Before you can use the Datadog data source, you must configure it below or in the config file. For detailed
        instructions, view the{' '}
        <a href="https://github.com/juanlamarao/itguy-open-datadog-app" target="_blank" rel="noreferrer">
          documentation
        </a>
        .
      </p>
      <p style={{ ...introDescriptionStyle, fontStyle: 'italic', marginTop: 8 }}>Fields marked with * are required</p>

      <hr style={dividerStyle} />

      <section>
        <h3 style={sectionTitleStyle}>Connection</h3>
        <div style={sectionDescriptionStyle}>Provide information to connect to this datasource</div>

        <div style={fieldsStackStyle}>
          <ConfigField label="API URL / Region *" tooltip="A URL to the Datadog API (e.g.: https://api.datadoghq.com)">
            <div className="open-datadog-config-value open-datadog-config-select">
              <Select
                allowCustomValue
                options={API_URL_OPTIONS}
                value={getSelectedApiUrl(jsonData.apiUrl)}
                onChange={onApiUrlChange}
                placeholder="https://api.datadoghq.com"
              />
            </div>
          </ConfigField>

          <ConfigField
            label="Organization URL *"
            tooltip="The same url used in the browser to login into the datadog organization. This will be used to generate the monitor link"
          >
            <div className="open-datadog-config-value open-datadog-config-input">
              <Input
                id="config-editor-org-url"
                onChange={onOrgUrlChange}
                value={jsonData.orgUrl || ''}
                placeholder="https://company_name.datadoghq.com"
                style={inputStyle}
              />
            </div>
          </ConfigField>
        </div>
      </section>

      <hr style={dividerStyle} />

      <section>
        <h3 style={sectionTitleStyle}>Authentication</h3>
        <div style={sectionSubtitleStyle}>Datadog authentication</div>
        <div style={sectionDescriptionStyle}>Authenticate with API key and Application key</div>

        <div style={fieldsStackStyle}>
          <ConfigField label="API key *">
            <div className="open-datadog-config-value open-datadog-config-secret">
              <SecretInput
                id="config-editor-api-key"
                isConfigured={secureJsonFields.apiKey}
                value={secureJsonData?.apiKey || ''}
                placeholder="Datadog API key"
                onReset={() => onResetSecureField('apiKey')}
                onChange={(event) => onSecureJsonDataChange('apiKey', event.currentTarget.value)}
              />
            </div>
          </ConfigField>

          <ConfigField label="APP key *">
            <div className="open-datadog-config-value open-datadog-config-secret">
              <SecretInput
                id="config-editor-app-key"
                isConfigured={secureJsonFields.appKey}
                value={secureJsonData?.appKey || ''}
                placeholder="Datadog APP key"
                onReset={() => onResetSecureField('appKey')}
                onChange={(event) => onSecureJsonDataChange('appKey', event.currentTarget.value)}
              />
            </div>
          </ConfigField>
        </div>
      </section>

      <hr style={dividerStyle} />

      <details>
        <summary style={{ ...sectionTitleStyle, cursor: 'pointer' }}>Additional settings</summary>

        <div style={fieldsStackStyle}>
          <ConfigField label="Cache TTL" tooltip="Fixed cache TTL in seconds">
            <div className="open-datadog-config-value">
              <div style={fixedValueStyle}>7200</div>
            </div>
          </ConfigField>

          <ConfigField label="API Timeout" tooltip="Fixed API timeout in seconds">
            <div className="open-datadog-config-value">
              <div style={fixedValueStyle}>120</div>
            </div>
          </ConfigField>

          <div style={debugModeStyle}>
            <div>
              <div style={sectionSubtitleStyle}>Debug mode</div>
              <div style={sectionDescriptionStyle}>Enable verbose backend logs for Datadog requests and cache operations</div>
            </div>
            <Switch value={Boolean(jsonData.debug)} onChange={onDebugChange} />
          </div>
        </div>
      </details>
    </div>
  );
}
