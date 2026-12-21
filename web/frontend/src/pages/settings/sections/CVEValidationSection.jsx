import { useCallback, useEffect, useState } from 'react';
import { Banner, Button, Input, Select, Space, Switch, Tag, Typography } from '@douyinfe/semi-ui';
import { api } from '../../../lib/http';
import { useAuth } from '../../../lib/auth';
import { useT } from '../../../lib/i18n';
import { useResource } from '../../../components/hooks';
import { ErrorBanner, SectionCard, toastSuccess } from '../../../components/ui';
import { Hint, LoadingBlock, PermissionBanner } from './common';

const { Text } = Typography;

const initial = {
    enabled: false,
    ingestion_enabled: false,
    sync_interval_minutes: 60,
    initial_lookback_hours: 72,
    max_items_per_sync: 25,
    request_timeout_seconds: 15,
    llm_matching_enabled: false,
    llm_matching_max_candidates: 12,
    nvd_base_url: 'https://services.nvd.nist.gov/rest/json/cves/2.0',
    cveorg_base_url: 'https://cveawg.mitre.org/api/cve',
    circl_base_url: 'https://cve.circl.lu',
    kev_feed_url: 'https://www.cisa.gov/sites/default/files/feeds/known_exploited_vulnerabilities.json',
    epss_base_url: 'https://api.first.org/data/v1/epss',
    auto_queue_enabled: false,
    auto_queue_max_tier: 1,
    processing_delay_seconds: 300,
    allowed_window_start_hour_utc: 0,
    allowed_window_end_hour_utc: 24,
    attribution_header: 'X-CSAI-Validation',
    attribution_prefix: 'CyberStrikeAI-Validation',
    max_actions_per_run: 4,
    max_targets_per_cve: 10,
    max_response_body_bytes: 65536,
    webhook_max_body_bytes: 262144,
    webhook_rate_limit_per_minute: 120,
    retention_days: 180
};

const NUMBER_FIELDS = Object.keys(initial).filter(key => typeof initial[key] === 'number');

const FALLBACKS = {
    title: "CVE-driven validation",
    description: "Ingest canonical CVE intelligence, match authorized assets, and run governed validations. Disabled by default.",
    enabled: "Enable CVE-driven validation",
    active: "Enabled",
    inactive: "Disabled",
    enabledHint: "When disabled, no ingestion, matching, validation traffic, or webhook correlation occurs.",
    safetyHint: "Validation probes are restricted to authorized asset hosts and ports, GET/HEAD methods, configured time windows, and explicit approval unless auto-queueing is enabled for the selected tier. Baseline runs are always isolated.",
    ingestion_enabled: "Scheduled ingestion",
    ingestionHint: "Polls CVE.org, NVD, CVE.circl.lu, KEV, and EPSS on the configured interval.",
    sync_interval_minutes: "Sync interval (minutes)",
    initial_lookback_hours: "Initial lookback (hours)",
    max_items_per_sync: "Maximum CVEs per sync",
    request_timeout_seconds: "Request timeout (seconds)",
    llm_matching_enabled: "LLM-assisted matching",
    llmMatchingHint: "Uses the default AI model to confirm weak matches and add semantic matches. Deterministic matches are never removed, and model-added matches require human approval unless the auto-queue policy applies.",
    llm_matching_max_candidates: "LLM candidate limit",
    nvd_api_key: "NVD API key",
    keyPlaceholder: "A key is configured; enter a new one to replace it",
    enterKey: "Optional; raises NVD rate limits",
    keySet: "Key configured",
    keyNotSet: "No key",
    undoClear: "Keep key",
    clearKey: "Clear key",
    auto_queue_enabled: "Automatic queueing",
    autoQueueHint: "When disabled, every matched validation waits for explicit human approval.",
    auto_queue_max_tier: "Auto-queue up to tier",
    processing_delay_seconds: "Correlation delay (seconds)",
    allowed_window_start_hour_utc: "Window start (UTC hour)",
    allowed_window_end_hour_utc: "Window end (UTC hour)",
    max_actions_per_run: "Maximum probes per run",
    max_targets_per_cve: "Maximum targets per CVE",
    max_response_body_bytes: "Response body cap (bytes)",
    webhook_max_body_bytes: "Webhook body cap (bytes)",
    webhook_rate_limit_per_minute: "Webhook rate limit (per minute)",
    retention_days: "Retention (days)",
    attribution_header: "Attribution header",
    attribution_prefix: "Attribution marker prefix",
    nvd_base_url: "NVD base URL",
    cveorg_base_url: "CVE.org base URL",
    circl_base_url: "CVE.circl.lu base URL",
    kev_feed_url: "CISA KEV feed URL",
    epss_base_url: "FIRST EPSS base URL",
    save: "Save configuration",
    readOnly: "Read-only: you need config:write to change these settings.",
    retry: "Retry",
    numericError: "Numeric fields must contain a valid number."
};

export default function CVEValidationSection() {
    const t = useT();
    const tr = key => t(`cve.settings.${key}`, null, FALLBACKS[key] || key);
    const { hasPermission } = useAuth();
    const canRead = hasPermission('config:read');
    const canWrite = hasPermission('config:write');
    const loader = useCallback(({ signal } = {}) => api.get('/config/cve-validation', {}, { signal }), []);
    const resource = useResource(loader, [], { skip: !canRead });
    const [form, setForm] = useState(initial);
    const [nvdKey, setNvdKey] = useState('');
    const [clearNvdKey, setClearNvdKey] = useState(false);
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState(null);

    useEffect(() => {
        if (!resource.data) return;
        const next = { ...initial };
        Object.keys(initial).forEach(key => {
            if (resource.data[key] !== undefined && resource.data[key] !== null) next[key] = resource.data[key];
        });
        setForm(next);
        setNvdKey('');
        setClearNvdKey(false);
    }, [resource.data]);

    const locked = !canWrite || busy;
    const update = (key, value) => setForm(previous => ({ ...previous, [key]: value }));

    const save = async () => {
        setError(null);
        setBusy(true);
        try {
            const body = {};
            Object.entries(form).forEach(([key, value]) => {
                if (!NUMBER_FIELDS.includes(key)) {
                    body[key] = value;
                    return;
                }
                const number = Number(value);
                if (!Number.isFinite(number)) throw new Error(tr('numericError'));
                body[key] = number;
            });
            if (nvdKey.trim()) body.nvd_api_key = nvdKey.trim();
            if (clearNvdKey) body.clear_nvd_api_key = true;
            const saved = await api.put('/config/cve-validation', body);
            resource.setData(saved);
            toastSuccess(tr('saved'));
        } catch (saveError) {
            setError(saveError);
        } finally {
            setBusy(false);
        }
    };

    if (!canRead) return <PermissionBanner permission="config:read" />;
    if (resource.loading) return <LoadingBlock />;
    if (resource.error) return <><ErrorBanner error={resource.error} /><Button onClick={() => resource.reload()}>{tr('retry')}</Button></>;

    const numberField = (key, min, max) => (
        <label className="settings-field" key={key}>
            <Text type="tertiary" size="small">{tr(key)}</Text>
            <Input
                value={String(form[key])}
                inputMode="numeric"
                disabled={locked}
                onChange={value => update(key, value)}
                placeholder={`${min}–${max}`}
            />
        </label>
    );

    return (
        <SectionCard title={tr('title')} description={tr('description')}>
            <div className="cve-chip-row" style={{ marginBottom: 16 }}>
                <Switch checked={form.enabled} disabled={locked} onChange={value => update('enabled', value)} aria-label={tr('enabled')} />
                <Text strong>{tr('enabled')}</Text>
                <Tag color={resource.data?.enabled ? 'green' : 'grey'}>{tr(resource.data?.enabled ? 'active' : 'inactive')}</Tag>
                <Hint>{tr('enabledHint')}</Hint>
            </div>
            <Banner type="warning" bordered closeIcon={null} description={tr('safetyHint')} style={{ marginBottom: 16 }} />
            <div className="settings-vision-grid">
                <label className="settings-field">
                    <Text type="tertiary" size="small">{tr('ingestion_enabled')}</Text>
                    <div><Switch checked={form.ingestion_enabled} disabled={locked} onChange={value => update('ingestion_enabled', value)} /></div>
                    <Hint>{tr('ingestionHint')}</Hint>
                </label>
                {numberField('sync_interval_minutes', 5, 1440)}
                {numberField('initial_lookback_hours', 1, 720)}
                {numberField('max_items_per_sync', 1, 500)}
                {numberField('request_timeout_seconds', 5, 120)}
                <label className="settings-field">
                    <Text type="tertiary" size="small">{tr('llm_matching_enabled')}</Text>
                    <div><Switch checked={form.llm_matching_enabled} disabled={locked} onChange={value => update('llm_matching_enabled', value)} /></div>
                    <Hint>{tr('llmMatchingHint')}</Hint>
                </label>
                {numberField('llm_matching_max_candidates', 1, 50)}
                <label className="settings-field">
                    <Text type="tertiary" size="small">{tr('nvd_api_key')}</Text>
                    <Input
                        mode="password"
                        autoComplete="new-password"
                        disabled={locked || clearNvdKey}
                        value={nvdKey}
                        onChange={setNvdKey}
                        placeholder={resource.data?.nvd_api_key_set ? tr('keyPlaceholder') : tr('enterKey')}
                    />
                    <Space>
                        <Tag color={resource.data?.nvd_api_key_set && !clearNvdKey ? 'green' : 'grey'}>
                            {tr(resource.data?.nvd_api_key_set && !clearNvdKey ? 'keySet' : 'keyNotSet')}
                        </Tag>
                        {resource.data?.nvd_api_key_set && (
                            <Button size="small" disabled={locked} onClick={() => { setClearNvdKey(value => !value); setNvdKey(''); }}>
                                {tr(clearNvdKey ? 'undoClear' : 'clearKey')}
                            </Button>
                        )}
                    </Space>
                </label>
                <label className="settings-field">
                    <Text type="tertiary" size="small">{tr('auto_queue_enabled')}</Text>
                    <div><Switch checked={form.auto_queue_enabled} disabled={locked} onChange={value => update('auto_queue_enabled', value)} /></div>
                    <Hint>{tr('autoQueueHint')}</Hint>
                </label>
                <label className="settings-field">
                    <Text type="tertiary" size="small">{tr('auto_queue_max_tier')}</Text>
                    <Select
                        value={form.auto_queue_max_tier}
                        disabled={locked || !form.auto_queue_enabled}
                        onChange={value => update('auto_queue_max_tier', value)}
                        style={{ width: '100%' }}
                        optionList={[
                            { value: 1, label: t('cve.tier.critical', null, "Critical") },
                            { value: 2, label: t('cve.tier.high', null, "High") },
                            { value: 3, label: t('cve.tier.medium', null, "Medium") },
                            { value: 4, label: t('cve.tier.low', null, "Low") }
                        ]}
                    />
                </label>
                {numberField('processing_delay_seconds', 0, 86400)}
                {numberField('allowed_window_start_hour_utc', 0, 23)}
                {numberField('allowed_window_end_hour_utc', 1, 24)}
                {numberField('max_actions_per_run', 1, 20)}
                {numberField('max_targets_per_cve', 1, 100)}
                {numberField('max_response_body_bytes', 1024, 2097152)}
                {numberField('webhook_max_body_bytes', 1024, 2097152)}
                {numberField('webhook_rate_limit_per_minute', 1, 10000)}
                {numberField('retention_days', 1, 3650)}
                <label className="settings-field">
                    <Text type="tertiary" size="small">{tr('attribution_header')}</Text>
                    <Input value={form.attribution_header} disabled={locked} onChange={value => update('attribution_header', value)} />
                </label>
                <label className="settings-field">
                    <Text type="tertiary" size="small">{tr('attribution_prefix')}</Text>
                    <Input value={form.attribution_prefix} disabled={locked} onChange={value => update('attribution_prefix', value)} />
                </label>
                <label className="settings-field settings-field-wide">
                    <Text type="tertiary" size="small">{tr('nvd_base_url')}</Text>
                    <Input value={form.nvd_base_url} disabled={locked} onChange={value => update('nvd_base_url', value)} />
                </label>
                <label className="settings-field settings-field-wide">
                    <Text type="tertiary" size="small">{tr('cveorg_base_url')}</Text>
                    <Input value={form.cveorg_base_url} disabled={locked} onChange={value => update('cveorg_base_url', value)} />
                </label>
                <label className="settings-field settings-field-wide">
                    <Text type="tertiary" size="small">{tr('circl_base_url')}</Text>
                    <Input value={form.circl_base_url} disabled={locked} onChange={value => update('circl_base_url', value)} />
                </label>
                <label className="settings-field settings-field-wide">
                    <Text type="tertiary" size="small">{tr('kev_feed_url')}</Text>
                    <Input value={form.kev_feed_url} disabled={locked} onChange={value => update('kev_feed_url', value)} />
                </label>
                <label className="settings-field settings-field-wide">
                    <Text type="tertiary" size="small">{tr('epss_base_url')}</Text>
                    <Input value={form.epss_base_url} disabled={locked} onChange={value => update('epss_base_url', value)} />
                </label>
            </div>
            <ErrorBanner error={error} />
            <Space wrap style={{ marginTop: 20 }}>
                <Button theme="solid" loading={busy} disabled={locked} onClick={save}>{tr('save')}</Button>
                {!canWrite && <Text type="tertiary">{tr('readOnly')}</Text>}
            </Space>
        </SectionCard>
    );
}
