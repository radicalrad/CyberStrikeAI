/** Control efficacy: purple-team telemetry sources, ATT&CK coverage, alert inbox, and observations. */
import { useCallback, useMemo, useState } from 'react';
import {
    Banner, Button, Input, Modal, RadioGroup, Select, Space, Switch, Tag, TextArea, Typography
} from '@douyinfe/semi-ui';
import { IconDelete, IconLink, IconPlus, IconRefresh } from '@douyinfe/semi-icons';
import { api } from '../../lib/http';
import { useT } from '../../lib/i18n';
import { useResource } from '../../components/hooks';
import {
    CopyButton, DataTable, Drawer, ErrorBanner, JsonViewer, SectionCard, StatGrid,
    confirmAction, toastError, toastSuccess, toastWarning
} from '../../components/ui';
import { formatDateTime, formatNumber } from '../../lib/format';
import {
    PAGE_SIZE, TELEMETRY_STATUS_ORDER, formatDwellDelta,
    telemetryEventStatusText, telemetrySourceKindText, telemetryStatusColor, telemetryStatusText, truncateText
} from './labels';
import {
    TelemetryDispositionTag, TelemetryEventStatusTag, TelemetryLinkMethodTag,
    TelemetryProvenanceTag, TelemetrySourceKindTag, TelemetryStatusTag
} from './TelemetryTags';

const { Text, Paragraph } = Typography;

const SOURCE_KINDS = ['siem', 'edr', 'waf'];
const EVENT_STATUSES = ['fired', 'resolved', 'suppressed'];

function parseAssetIds(value) {
    const ids = String(value || '')
        .split(/[\s,;]+/)
        .map(item => item.trim())
        .filter(Boolean);
    return [...new Set(ids)];
}

function emptySourceDraft() {
    return { name: '', kind: 'siem', coverageMode: 'all', assetIdsText: '' };
}

function emptyObservationDraft() {
    return { step_id: '', call_id: '', technique_id: '' };
}

export default function PurpleTeamTab({ id, task, reloadToken, canWrite }) {
    const t = useT();
    const [refreshTick, setRefreshTick] = useState(0);
    const [busy, setBusy] = useState('');
    const [sourceFormOpen, setSourceFormOpen] = useState(false);
    const [sourceDraft, setSourceDraft] = useState(emptySourceDraft);
    const [credentials, setCredentials] = useState(null);
    const [testResult, setTestResult] = useState(null);
    const [observationFormOpen, setObservationFormOpen] = useState(false);
    const [observationDraft, setObservationDraft] = useState(emptyObservationDraft);
    const [observationOffset, setObservationOffset] = useState(0);
    const [unmatchedOnly, setUnmatchedOnly] = useState(true);
    const [statusFilter, setStatusFilter] = useState('');
    const [sourceFilter, setSourceFilter] = useState('');
    const [eventsOffset, setEventsOffset] = useState(0);
    const [linkTarget, setLinkTarget] = useState(null);
    const [linkMode, setLinkMode] = useState('observation');
    const [linkObservationId, setLinkObservationId] = useState('');
    const [linkStepId, setLinkStepId] = useState('');
    const [linkCallId, setLinkCallId] = useState('');
    const [linkTechniqueId, setLinkTechniqueId] = useState('');
    const [pickerObservations, setPickerObservations] = useState([]);
    const [pickerLoading, setPickerLoading] = useState(false);

    const canManage = Boolean(canWrite) && !task?.archived;
    const refreshAll = useCallback(() => setRefreshTick(value => value + 1), []);

    const summaryRes = useResource(
        () => api.get(`/deep-assessments/${id}/telemetry`),
        [id, reloadToken, refreshTick]
    );
    const coverageRes = useResource(
        () => api.get(`/deep-assessments/${id}/telemetry/coverage`),
        [id, reloadToken, refreshTick]
    );
    const sourcesRes = useResource(
        () => api.get(`/deep-assessments/${id}/telemetry/sources`),
        [id, reloadToken, refreshTick]
    );
    const eventsRes = useResource(
        () => api.get(`/deep-assessments/${id}/telemetry/events`, {
            unmatched: unmatchedOnly ? 'true' : undefined,
            status: statusFilter || undefined,
            source_id: sourceFilter || undefined,
            offset: eventsOffset,
            limit: PAGE_SIZE
        }),
        [id, reloadToken, refreshTick, unmatchedOnly, statusFilter, sourceFilter, eventsOffset]
    );
    const observationsRes = useResource(
        () => api.get(`/deep-assessments/${id}/telemetry/observations`, {
            offset: observationOffset,
            limit: PAGE_SIZE
        }),
        [id, reloadToken, refreshTick, observationOffset]
    );

    const summary = summaryRes.data;
    const coverageReport = coverageRes.data;
    const enabled = summary?.enabled === true;
    const sources = useMemo(
        () => sourcesRes.data?.sources || summary?.sources || [],
        [sourcesRes.data, summary]
    );
    const coverageRows = useMemo(
        () => coverageReport?.coverage || summary?.coverage || [],
        [coverageReport, summary]
    );
    const statusCounts = summary?.status_counts || coverageReport?.status_counts || {};
    const dwellAverage = coverageReport?.dwell_average_ms;
    const dwellSamples = Number(coverageReport?.dwell_samples) || 0;
    const unmatchedCount = coverageReport?.unmatched_count ?? summary?.unmatched_event_count ?? 0;
    const observations = observationsRes.data?.observations || [];
    const events = eventsRes.data?.events || [];

    const coverageSummaryText = source => {
        const coverage = source?.coverage || {};
        if (coverage.mode === 'all') return t('deepAssessments.controlEfficacy.coverageSummaryAll', null, "All assets");
        const ids = Array.isArray(coverage.asset_ids) ? coverage.asset_ids : [];
        return t('deepAssessments.controlEfficacy.coverageSummaryAssets', { count: ids.length }, "{{count}} assets");
    };

    const sourceAdapterText = source => (
        source?.adapter === 'generic' || !source?.adapter
            ? t('deepAssessments.controlEfficacy.sourceAdapterGeneric', null, "Generic webhook")
            : source.adapter
    );

    const openSourceForm = () => {
        setSourceDraft(emptySourceDraft());
        setSourceFormOpen(true);
    };

    const createSource = async () => {
        const name = sourceDraft.name.trim();
        if (!name) {
            toastWarning(t('deepAssessments.controlEfficacy.sourceNameRequired', null, "Enter a source name"));
            return;
        }
        const assetIds = parseAssetIds(sourceDraft.assetIdsText);
        if (sourceDraft.coverageMode === 'assets' && assetIds.length === 0) {
            toastWarning(t('deepAssessments.controlEfficacy.coverageAssetsRequired', null, "Enter at least one asset ID or choose all assets"));
            return;
        }
        setBusy('create-source');
        try {
            const data = await api.post(`/deep-assessments/${id}/telemetry/sources`, {
                name,
                kind: sourceDraft.kind,
                adapter: 'generic',
                enabled: true,
                coverage: sourceDraft.coverageMode === 'all'
                    ? { mode: 'all' }
                    : { mode: 'assets', asset_ids: assetIds }
            });
            setSourceFormOpen(false);
            setCredentials({
                sourceName: data?.source?.name || name,
                token: data?.token || '',
                signing_secret: data?.signing_secret || '',
                webhook_path: data?.webhook_path || ''
            });
            toastSuccess(t('deepAssessments.controlEfficacy.sourceCreated', null, "Telemetry source created"));
            refreshAll();
        } catch (error) {
            toastError(error, t('deepAssessments.controlEfficacy.sourceCreateFailed', null, "Failed to create telemetry source"));
        } finally {
            setBusy('');
        }
    };

    const toggleSource = async (source, enabledValue) => {
        setBusy(`toggle:${source.id}`);
        try {
            await api.put(`/deep-assessments/${id}/telemetry/sources/${source.id}`, { enabled: Boolean(enabledValue) });
            refreshAll();
        } catch (error) {
            toastError(error, t('deepAssessments.controlEfficacy.sourceUpdateFailed', null, "Failed to update telemetry source"));
        } finally {
            setBusy('');
        }
    };

    const rotateSource = source => {
        confirmAction({
            title: t('deepAssessments.controlEfficacy.sourceRotateTitle', null, "Rotate webhook credentials"),
            content: t('deepAssessments.controlEfficacy.sourceRotateConfirm', { name: source.name }, "Rotate the token and signing secret for {{name}}? The previous credentials stop working immediately."),
            okText: t('deepAssessments.controlEfficacy.sourceRotate', null, "Rotate credentials"),
            danger: false,
            onOk: async () => {
                setBusy(`rotate:${source.id}`);
                try {
                    const data = await api.post(`/deep-assessments/${id}/telemetry/sources/${source.id}/rotate`, {});
                    setCredentials({
                        sourceName: data?.source?.name || source.name,
                        token: data?.token || '',
                        signing_secret: data?.signing_secret || '',
                        webhook_path: data?.webhook_path || ''
                    });
                    toastSuccess(t('deepAssessments.controlEfficacy.sourceRotated', null, "Telemetry source credentials rotated"));
                    refreshAll();
                } catch (error) {
                    toastError(error, t('deepAssessments.controlEfficacy.sourceRotateFailed', null, "Failed to rotate telemetry source credentials"));
                } finally {
                    setBusy('');
                }
            }
        });
    };

    const deleteSource = source => {
        confirmAction({
            title: t('deepAssessments.controlEfficacy.sourceDeleteTitle', null, "Delete telemetry source"),
            content: t('deepAssessments.controlEfficacy.sourceDeleteConfirm', { name: source.name }, "Delete source {{name}}? Alert events from this source will also be removed, and its webhook credentials stop working immediately."),
            okText: t('deepAssessments.controlEfficacy.sourceDelete', null, "Delete"),
            onOk: async () => {
                setBusy(`delete:${source.id}`);
                try {
                    await api.del(`/deep-assessments/${id}/telemetry/sources/${source.id}`);
                    toastSuccess(t('deepAssessments.controlEfficacy.sourceDeleted', null, "Telemetry source deleted"));
                    refreshAll();
                } catch (error) {
                    toastError(error, t('deepAssessments.controlEfficacy.sourceDeleteFailed', null, "Failed to delete telemetry source"));
                } finally {
                    setBusy('');
                }
            }
        });
    };

    const testSource = async source => {
        setBusy(`test:${source.id}`);
        try {
            const data = await api.post(`/deep-assessments/${id}/telemetry/sources/${source.id}/test`, {});
            setTestResult({ sourceName: source.name, data: data || {} });
        } catch (error) {
            toastError(error, t('deepAssessments.controlEfficacy.sourceTestFailed', null, "Failed to validate source"));
        } finally {
            setBusy('');
        }
    };

    const submitObservation = async () => {
        const body = {
            step_id: observationDraft.step_id.trim(),
            call_id: observationDraft.call_id.trim(),
            technique_id: observationDraft.technique_id.trim()
        };
        if (!body.step_id || !body.call_id || !body.technique_id) {
            toastWarning(t('deepAssessments.controlEfficacy.observationRequired', null, "Step ID, call ID, and technique ID are required"));
            return;
        }
        setBusy('observation');
        try {
            await api.post(`/deep-assessments/${id}/telemetry/observations`, body);
            setObservationFormOpen(false);
            setObservationDraft(emptyObservationDraft());
            toastSuccess(t('deepAssessments.controlEfficacy.observationAdded', null, "Technique observation added"));
            refreshAll();
        } catch (error) {
            toastError(error, t('deepAssessments.controlEfficacy.observationAddFailed', null, "Failed to add technique observation"));
        } finally {
            setBusy('');
        }
    };

    const loadPickerObservations = useCallback(async () => {
        setPickerLoading(true);
        try {
            const data = await api.get(`/deep-assessments/${id}/telemetry/observations`, { offset: 0, limit: 100 });
            setPickerObservations(Array.isArray(data?.observations) ? data.observations : []);
        } catch (error) {
            setPickerObservations([]);
        } finally {
            setPickerLoading(false);
        }
    }, [id]);

    const openLinkDrawer = event => {
        const existing = observations || [];
        setLinkTarget(event);
        setLinkMode(existing.length ? 'observation' : 'manual');
        setLinkObservationId('');
        setLinkStepId('');
        setLinkCallId('');
        setLinkTechniqueId('');
        loadPickerObservations();
    };

    const pickerOptions = useMemo(() => {
        const byId = new Map();
        [...observations, ...pickerObservations].forEach(obs => {
            if (obs?.id && !byId.has(obs.id)) byId.set(obs.id, obs);
        });
        return [...byId.values()].map(obs => ({
            value: obs.id,
            label: [
                obs.technique_id,
                obs.technique?.title || '',
                obs.step_id || '—',
                obs.call_id || '—',
                telemetryStatusText(t, obs.alert_status || 'not_monitored'),
                truncateText(obs.id || '', 18)
            ].filter(Boolean).join(' · ')
        }));
    }, [observations, pickerObservations, t]);

    const submitLink = async () => {
        if (!linkTarget) return;
        let body;
        if (linkMode === 'observation') {
            if (!linkObservationId) {
                toastWarning(t('deepAssessments.controlEfficacy.eventLinkObservationRequired', null, "Select an observation"));
                return;
            }
            body = { observation_id: linkObservationId };
        } else {
            body = {
                step_id: linkStepId.trim(),
                call_id: linkCallId.trim(),
                technique_id: linkTechniqueId.trim()
            };
            if (!body.step_id || !body.call_id || !body.technique_id) {
                toastWarning(t('deepAssessments.controlEfficacy.eventLinkRequired', null, "Step ID, call ID, and technique ID are required"));
                return;
            }
        }
        setBusy('link');
        try {
            await api.post(`/deep-assessments/${id}/telemetry/events/${linkTarget.id}/link`, body);
            setLinkTarget(null);
            toastSuccess(t('deepAssessments.controlEfficacy.eventLinkSuccess', null, "Alert linked to observation"));
            refreshAll();
        } catch (error) {
            toastError(error, t('deepAssessments.controlEfficacy.eventLinkFailed', null, "Failed to link alert"));
        } finally {
            setBusy('');
        }
    };

    const unlinkAlert = link => {
        confirmAction({
            title: t('deepAssessments.controlEfficacy.eventUnlinkTitle', null, "Unlink alert"),
            content: t('deepAssessments.controlEfficacy.eventUnlinkConfirm', null, "Remove this alert correlation? The event will return to the unmatched inbox if no other links remain."),
            okText: t('deepAssessments.controlEfficacy.eventUnlink', null, "Unlink"),
            onOk: async () => {
                setBusy(`unlink:${link.id}`);
                try {
                    await api.del(`/deep-assessments/${id}/telemetry/links/${link.id}`);
                    toastSuccess(t('deepAssessments.controlEfficacy.eventUnlinkedToast', null, "Alert correlation removed"));
                    refreshAll();
                } catch (error) {
                    toastError(error, t('deepAssessments.controlEfficacy.eventUnlinkFailed', null, "Failed to unlink alert"));
                } finally {
                    setBusy('');
                }
            }
        });
    };

    const sourceColumns = useMemo(() => [
        {
            title: t('deepAssessments.controlEfficacy.sourceName', null, "Name"),
            dataIndex: 'name',
            render: (value, record) => (
                <div className="assessment-list-name">
                    <Space wrap spacing={4}>
                        <Text strong>{value || record.id}</Text>
                        <TelemetrySourceKindTag kind={record.kind} />
                        <Tag size="small" color={record.enabled ? 'green' : 'grey'}>
                            {record.enabled
                                ? t('deepAssessments.enabled', null, "Enabled")
                                : t('deepAssessments.disabled', null, "Disabled")}
                        </Tag>
                    </Space>
                    <Text type="tertiary" size="small" className="assessment-cell-ellipsis" title={record.id}>{record.id}</Text>
                </div>
            )
        },
        {
            title: t('deepAssessments.controlEfficacy.sourceAdapter', null, "Adapter"),
            dataIndex: 'adapter',
            width: 140,
            render: (_, record) => sourceAdapterText(record)
        },
        {
            title: t('deepAssessments.controlEfficacy.sourceCoverage', null, "Coverage"),
            dataIndex: 'coverage',
            width: 150,
            render: (_, record) => coverageSummaryText(record)
        },
        {
            title: t('deepAssessments.controlEfficacy.sourceLastEvent', null, "Last event"),
            dataIndex: 'last_event_at',
            width: 170,
            render: (_, record) => (
                <div className="assessment-list-name">
                    <Text size="small">{formatDateTime(record.last_event_at)}</Text>
                    {record.last_error ? (
                        <Text type="danger" size="small" ellipsis={{ showTooltip: true }}>
                            {t('deepAssessments.controlEfficacy.sourceLastError', null, "Last error")}: {record.last_error}
                        </Text>
                    ) : null}
                </div>
            )
        },
        {
            title: t('common.actions'),
            width: 260,
            render: (_, record) => (
                <Space wrap spacing={4}>
                    {canManage ? (
                        <Switch
                            size="small"
                            checked={Boolean(record.enabled)}
                            disabled={Boolean(busy)}
                            aria-label={t('deepAssessments.controlEfficacy.sourceToggleAria', { name: record.name }, "Enable telemetry source {{name}}")}
                            onChange={value => toggleSource(record, value)}
                        />
                    ) : null}
                    <Button
                        size="small"
                        disabled={!canManage || Boolean(busy)}
                        loading={busy === `test:${record.id}`}
                        onClick={() => testSource(record)}
                    >
                        {t('deepAssessments.controlEfficacy.sourceTest', null, "Local test")}
                    </Button>
                    {canManage ? (
                        <>
                            <Button
                                size="small"
                                disabled={Boolean(busy)}
                                loading={busy === `rotate:${record.id}`}
                                onClick={() => rotateSource(record)}
                            >
                                {t('deepAssessments.controlEfficacy.sourceRotate', null, "Rotate credentials")}
                            </Button>
                            <Button
                                size="small"
                                type="danger"
                                theme="borderless"
                                icon={<IconDelete />}
                                aria-label={t('deepAssessments.controlEfficacy.sourceDeleteAria', { name: record.name }, "Delete telemetry source {{name}}")}
                                disabled={Boolean(busy)}
                                loading={busy === `delete:${record.id}`}
                                onClick={() => deleteSource(record)}
                            >
                                {t('deepAssessments.controlEfficacy.sourceDelete', null, "Delete")}
                            </Button>
                        </>
                    ) : null}
                </Space>
            )
        }
    ], [busy, canManage, t]);

    const coverageColumns = useMemo(() => [
        {
            title: t('deepAssessments.controlEfficacy.colTechnique', null, "Technique"),
            dataIndex: 'technique',
            width: 240,
            render: (_, record) => (
                <div className="assessment-list-name">
                    <Text strong>{record.technique?.id || '—'}</Text>
                    {record.technique?.title ? <Text type="tertiary" size="small">{record.technique.title}</Text> : null}
                </div>
            )
        },
        {
            title: t('deepAssessments.controlEfficacy.colTactics', null, "Tactics"),
            dataIndex: 'tactics',
            width: 200,
            render: (_, record) => {
                const tactics = Array.isArray(record.technique?.tactics) ? record.technique.tactics : [];
                if (!tactics.length) return '—';
                return (
                    <Space wrap spacing={4}>
                        {tactics.map(tactic => <Tag key={tactic} size="small" color="grey">{tactic}</Tag>)}
                    </Space>
                );
            }
        },
        {
            title: t('deepAssessments.controlEfficacy.colStatus', null, "Alert status"),
            dataIndex: 'alert_status',
            width: 135,
            render: value => <TelemetryStatusTag status={value} />
        },
        {
            title: t('deepAssessments.controlEfficacy.colCount', null, "Count"),
            dataIndex: 'count',
            width: 80,
            render: value => formatNumber(value || 0)
        },
        {
            title: t('deepAssessments.controlEfficacy.colDwell', null, "Dwell delta"),
            dataIndex: 'dwell_delta_ms',
            width: 120,
            render: value => formatDwellDelta(t, value)
        },
        {
            title: t('deepAssessments.controlEfficacy.colDisposition', null, "Disposition"),
            dataIndex: 'disposition',
            width: 120,
            render: value => value ? <TelemetryDispositionTag disposition={value} /> : '—'
        },
        {
            title: t('deepAssessments.controlEfficacy.colBreakdown', null, "Status breakdown"),
            dataIndex: 'status_counts',
            width: 240,
            render: (value, record) => {
                const counts = value || {};
                const parts = TELEMETRY_STATUS_ORDER
                    .filter(status => Number(counts[status]) > 0)
                    .map(status => (
                        <Tag key={status} size="small" color={telemetryStatusColor(status)}>
                            {`${telemetryStatusText(t, status)} · ${formatNumber(counts[status])}`}
                        </Tag>
                    ));
                if (parts.length) return <Space wrap spacing={4}>{parts}</Space>;
                return record.alert_status
                    ? <TelemetryStatusTag status={record.alert_status} />
                    : '—';
            }
        }
    ], [t]);

    const eventColumns = useMemo(() => [
        {
            title: t('deepAssessments.controlEfficacy.colSource', null, "Source"),
            dataIndex: 'source_name',
            width: 180,
            render: (value, record) => (
                <div className="assessment-list-name">
                    <Space wrap spacing={4}>
                        <Text strong>{value || record.source_id || '—'}</Text>
                        <TelemetrySourceKindTag kind={record.source_kind} />
                    </Space>
                    {record.external_id ? <Text type="tertiary" size="small" className="assessment-cell-ellipsis" title={record.external_id}>{record.external_id}</Text> : null}
                </div>
            )
        },
        {
            title: t('deepAssessments.controlEfficacy.colRule', null, "Rule"),
            dataIndex: 'rule_name',
            width: 190,
            render: (value, record) => (
                <div className="assessment-list-name">
                    <Text ellipsis={{ showTooltip: true }}>{value || record.rule_id || '—'}</Text>
                    {value && record.rule_id ? <Text type="tertiary" size="small">{record.rule_id}</Text> : null}
                </div>
            )
        },
        {
            title: t('deepAssessments.controlEfficacy.colTechnique', null, "Technique"),
            dataIndex: 'techniques',
            width: 120,
            render: value => {
                const ids = Array.isArray(value) ? value : [];
                if (!ids.length) return '—';
                return <Space wrap spacing={4}>{ids.map(id => <Tag key={id} size="small" color="blue">{id}</Tag>)}</Space>;
            }
        },
        {
            title: t('deepAssessments.controlEfficacy.colEventStatus', null, "Event status"),
            dataIndex: 'status',
            width: 165,
            render: (value, record) => (
                <Space wrap spacing={4}>
                    <TelemetryEventStatusTag status={value} />
                    <TelemetryDispositionTag disposition={record.disposition} />
                </Space>
            )
        },
        {
            title: t('deepAssessments.controlEfficacy.colFiredAt', null, "Fired at"),
            dataIndex: 'fired_at',
            width: 165,
            render: value => formatDateTime(value)
        },
        {
            title: t('deepAssessments.controlEfficacy.colMessage', null, "Message"),
            dataIndex: 'message',
            width: 220,
            render: value => (
                <Text size="small" ellipsis={{ showTooltip: true }}>{value || '—'}</Text>
            )
        },
        {
            title: t('deepAssessments.controlEfficacy.colLinks', null, "Linked alerts"),
            dataIndex: 'links',
            width: 220,
            render: (value, record) => {
                const links = Array.isArray(value) ? value : [];
                if (!links.length) {
                    return <Tag size="small" color="grey">{t('deepAssessments.controlEfficacy.eventUnlinked', null, "Unlinked")}</Tag>;
                }
                return (
                    <div className="assessment-link-list">
                        {links.map(link => (
                            <div key={link.id} className="assessment-link-item">
                                <Space wrap spacing={4}>
                                    <TelemetryLinkMethodTag method={link.link_method} />
                                    <Text type="tertiary" size="small" title={link.observation_id}>{truncateText(link.observation_id || '', 16)}</Text>
                                    {canManage ? (
                                        <Button
                                            size="small"
                                            type="danger"
                                            theme="borderless"
                                            disabled={Boolean(busy)}
                                            loading={busy === `unlink:${link.id}`}
                                            onClick={() => unlinkAlert(link)}
                                        >
                                            {t('deepAssessments.controlEfficacy.eventUnlink', null, "Unlink")}
                                        </Button>
                                    ) : null}
                                </Space>
                            </div>
                        ))}
                        {record.link_count > links.length ? (
                            <Text type="tertiary" size="small">{t('deepAssessments.controlEfficacy.eventLinkCount', { count: record.link_count }, "{{count}} links")}</Text>
                        ) : null}
                    </div>
                );
            }
        },
        {
            title: t('common.actions'),
            width: 120,
            render: (_, record) => canManage ? (
                <Button
                    size="small"
                    theme="light"
                    type="primary"
                    icon={<IconLink />}
                    disabled={Boolean(busy)}
                    onClick={() => openLinkDrawer(record)}
                >
                    {t('deepAssessments.controlEfficacy.eventLink', null, "Link")}
                </Button>
            ) : '—'
        }
    ], [busy, canManage, observations, t]);

    const observationColumns = useMemo(() => [
        {
            title: t('deepAssessments.controlEfficacy.colTechnique', null, "Technique"),
            dataIndex: 'technique_id',
            width: 200,
            render: (value, record) => (
                <div className="assessment-list-name">
                    <Text strong>{value || record.technique?.id || '—'}</Text>
                    {record.technique?.title ? <Text type="tertiary" size="small">{record.technique.title}</Text> : null}
                </div>
            )
        },
        {
            title: t('deepAssessments.controlEfficacy.colStepCall', null, "Step / call"),
            dataIndex: 'step_id',
            width: 190,
            render: (value, record) => (
                <div className="assessment-list-name">
                    <Text size="small">{value || '—'}</Text>
                    <Text type="tertiary" size="small" title={record.call_id}>{record.call_id || '—'}</Text>
                </div>
            )
        },
        {
            title: t('deepAssessments.controlEfficacy.colProvenance', null, "Provenance"),
            dataIndex: 'provenance',
            width: 135,
            render: value => <TelemetryProvenanceTag provenance={value} />
        },
        {
            title: t('deepAssessments.controlEfficacy.colStatus', null, "Alert status"),
            dataIndex: 'alert_status',
            width: 135,
            render: value => <TelemetryStatusTag status={value} />
        },
        {
            title: t('deepAssessments.controlEfficacy.colDwell', null, "Dwell delta"),
            dataIndex: 'dwell_delta_ms',
            width: 120,
            render: value => formatDwellDelta(t, value)
        },
        {
            title: t('deepAssessments.controlEfficacy.colCoveredBy', null, "Covered by"),
            dataIndex: 'covered_by',
            width: 170,
            render: value => {
                const names = Array.isArray(value) ? value : [];
                if (!names.length) {
                    return <Text type="tertiary" size="small">{t('deepAssessments.controlEfficacy.coverageNone', null, "No explicit coverage")}</Text>;
                }
                return <Space wrap spacing={4}>{names.map(name => <Tag key={name} size="small" color="blue">{name}</Tag>)}</Space>;
            }
        },
        {
            title: t('deepAssessments.controlEfficacy.colLinks', null, "Linked alerts"),
            dataIndex: 'links',
            render: (value) => {
                const links = Array.isArray(value) ? value : [];
                if (!links.length) {
                    return <Text type="tertiary" size="small">{t('deepAssessments.controlEfficacy.observationLinksEmpty', null, "No linked alerts")}</Text>;
                }
                return (
                    <div className="assessment-link-list">
                        {links.map(link => {
                            const alert = link.event || {};
                            return (
                                <div key={link.id} className="assessment-link-item">
                                    <Space wrap spacing={4}>
                                        <TelemetryLinkMethodTag method={link.link_method} />
                                        <TelemetryEventStatusTag status={alert.status} />
                                        <Text size="small" ellipsis={{ showTooltip: true }}>
                                            {alert.rule_name || alert.rule_id || alert.external_id || alert.id || link.event_id || t('deepAssessments.controlEfficacy.alertFallback', null, "Alert")}
                                        </Text>
                                        {canManage ? (
                                            <Button
                                                size="small"
                                                type="danger"
                                                theme="borderless"
                                                disabled={Boolean(busy)}
                                                loading={busy === `unlink:${link.id}`}
                                                onClick={() => unlinkAlert(link)}
                                            >
                                                {t('deepAssessments.controlEfficacy.eventUnlink', null, "Unlink")}
                                            </Button>
                                        ) : null}
                                    </Space>
                                </div>
                            );
                        })}
                    </div>
                );
            }
        }
    ], [busy, canManage, t]);

    const metrics = summary ? [
        {
            id: 'sources',
            label: t('deepAssessments.controlEfficacy.statSources', null, "Telemetry sources"),
            value: `${formatNumber(summary.enabled_source_count || 0)} / ${formatNumber(summary.source_count || sources.length)}`,
            detail: t('deepAssessments.controlEfficacy.statSourcesDetail', {
                enabled: summary.enabled_source_count || 0,
                total: summary.source_count || 0
            }, "{{enabled}} of {{total}} enabled")
        },
        {
            id: 'events',
            label: t('deepAssessments.controlEfficacy.statEvents', null, "Alert events"),
            value: formatNumber(summary.event_count || 0)
        },
        {
            id: 'unmatched',
            label: t('deepAssessments.controlEfficacy.statUnmatched', null, "Unmatched alerts"),
            value: formatNumber(unmatchedCount)
        },
        {
            id: 'observations',
            label: t('deepAssessments.controlEfficacy.statObservations', null, "Technique observations"),
            value: formatNumber(summary.observation_count || 0)
        },
        {
            id: 'links',
            label: t('deepAssessments.controlEfficacy.statLinks', null, "Alert links"),
            value: formatNumber(summary.link_count || 0)
        },
        {
            id: 'dwell',
            label: t('deepAssessments.controlEfficacy.statDwell', null, "Average dwell delta"),
            value: formatDwellDelta(t, dwellAverage),
            detail: dwellSamples > 0
                ? t('deepAssessments.controlEfficacy.dwellSamples', { count: dwellSamples }, "{{count}} dwell samples")
                : t('deepAssessments.controlEfficacy.noDwell', null, "No dwell samples")
        }
    ] : [];

    const eventsHasMore = Boolean(eventsRes.data?.has_more);
    const observationsHasMore = Boolean(observationsRes.data?.has_more);

    if (!summary && summaryRes.loading) {
        return (
            <div className="assessment-tab">
                <Text type="tertiary">{t('deepAssessments.controlEfficacy.loading', null, "Loading control efficacy…")}</Text>
            </div>
        );
    }

    return (
        <div className="assessment-tab">
            <ErrorBanner error={summaryRes.error} onRetry={refreshAll} />

            {summary && !enabled ? (
                <SectionCard
                    title={t('deepAssessments.controlEfficacy.title', null, "Control efficacy & ATT&CK coverage")}
                    description={t('deepAssessments.controlEfficacy.disabledTitle', null, "Telemetry correlation is disabled")}
                >
                    <Banner
                        type="warning"
                        bordered
                        closeIcon={null}
                        description={t('deepAssessments.controlEfficacy.disabledDescription', null, "The global purple_team.enabled switch is off. Source management, webhook ingestion, and graph telemetry enrichment are unavailable.")}
                    />
                </SectionCard>
            ) : null}

            {summary && enabled ? (
                <>
                    <SectionCard
                        title={t('deepAssessments.controlEfficacy.summaryTitle', null, "Telemetry summary")}
                        description={t('deepAssessments.controlEfficacy.summaryDescription', null, "Read-only overview of purple-team alert correlation for this assessment.")}
                        extra={(
                            <Space wrap spacing={8}>
                                {!canWrite ? <Text type="tertiary" size="small">{t('deepAssessments.controlEfficacy.readOnlyHint', null, "Read-only: the assessments:write permission is required to manage sources or link alerts.")}</Text> : null}
                                {canWrite && task?.archived ? <Text type="tertiary" size="small">{t('deepAssessments.controlEfficacy.archivedHint', null, "This assessment is archived; telemetry settings are read-only.")}</Text> : null}
                                <Button size="small" icon={<IconRefresh />} onClick={refreshAll} loading={summaryRes.loading}>
                                    {t('deepAssessments.refresh', null, "Refresh")}
                                </Button>
                            </Space>
                        )}
                    >
                        <StatGrid metrics={metrics} columns={6} />
                        <div className="assessment-telemetry-status-strip" role="group" aria-label={t('deepAssessments.controlEfficacy.statusDistribution', null, "Observation alert status")}>
                            <Text type="tertiary" size="small">{t('deepAssessments.controlEfficacy.statusDistribution', null, "Observation alert status")}</Text>
                            {TELEMETRY_STATUS_ORDER.map(status => (
                                <Tag key={status} size="small" color={telemetryStatusColor(status)}>
                                    {`${telemetryStatusText(t, status)} · ${formatNumber(statusCounts[status] || 0)}`}
                                </Tag>
                            ))}
                        </div>
                    </SectionCard>

                    <SectionCard
                        title={t('deepAssessments.controlEfficacy.sourceTitle', null, "Telemetry sources")}
                        description={t('deepAssessments.controlEfficacy.sourceDescription', null, "Register SIEM, EDR, or WAF webhook sources with explicit asset coverage. Credentials are returned only once at creation or rotation.")}
                        extra={canManage ? (
                            <Button size="small" theme="solid" type="primary" icon={<IconPlus />} onClick={openSourceForm}>
                                {t('deepAssessments.controlEfficacy.sourceAdd', null, "Add source")}
                            </Button>
                        ) : null}
                    >
                        <ErrorBanner error={sourcesRes.error} onRetry={refreshAll} />
                        <DataTable
                            columns={sourceColumns}
                            dataSource={sources}
                            rowKey="id"
                            loading={sourcesRes.loading && !sourcesRes.data}
                            pagination={false}
                            scroll={{ x: 960 }}
                            emptyText={t('deepAssessments.controlEfficacy.sourceEmpty', null, "No telemetry sources configured.")}
                        />
                    </SectionCard>

                    <SectionCard
                        title={t('deepAssessments.controlEfficacy.coverageTitle', null, "ATT&CK coverage")}
                        description={t('deepAssessments.controlEfficacy.coverageDescription', null, "Technique observations rolled up with derived alert status, disposition, and dwell delta. A missed status requires an enabled source with explicit coverage.")}
                    >
                        <ErrorBanner error={coverageRes.error} onRetry={refreshAll} />
                        <DataTable
                            columns={coverageColumns}
                            dataSource={coverageRows}
                            rowKey={record => record.technique?.id || record.technique?.title || 'technique'}
                            loading={coverageRes.loading && !coverageRes.data}
                            pagination={false}
                            scroll={{ x: 1120 }}
                            emptyText={t('deepAssessments.controlEfficacy.coverageEmpty', null, "No ATT&CK technique coverage yet.")}
                        />
                    </SectionCard>

                    <SectionCard
                        title={t('deepAssessments.controlEfficacy.eventsTitle', null, "Alert events")}
                        description={t('deepAssessments.controlEfficacy.eventsDescription', null, "Inbound SIEM, EDR, and WAF alerts. Link unmatched alerts to an observation or unlink incorrect correlations.")}
                    >
                        <ErrorBanner error={eventsRes.error} onRetry={refreshAll} />
                        <div className="assessment-toolbar">
                            <Space spacing={6}>
                                <Text size="small" type="tertiary">{t('deepAssessments.controlEfficacy.eventsUnmatchedOnly', null, "Unmatched only")}</Text>
                                <Switch
                                    size="small"
                                    checked={unmatchedOnly}
                                    aria-label={t('deepAssessments.controlEfficacy.eventsUnmatchedOnly', null, "Unmatched only")}
                                    onChange={value => {
                                        setUnmatchedOnly(Boolean(value));
                                        setEventsOffset(0);
                                    }}
                                />
                            </Space>
                            <Select
                                aria-label={t('deepAssessments.controlEfficacy.colEventStatus', null, "Event status")}
                                value={statusFilter || 'all'}
                                style={{ width: 170 }}
                                optionList={[
                                    { value: 'all', label: t('deepAssessments.controlEfficacy.eventsAllStatuses', null, "All statuses") },
                                    ...EVENT_STATUSES.map(status => ({
                                        value: status,
                                        label: telemetryEventStatusText(t, status)
                                    }))
                                ]}
                                onChange={value => {
                                    setStatusFilter(!value || value === 'all' ? '' : String(value));
                                    setEventsOffset(0);
                                }}
                            />
                            <Select
                                aria-label={t('deepAssessments.controlEfficacy.colSource', null, "Source")}
                                value={sourceFilter || 'all'}
                                style={{ width: 200 }}
                                optionList={[
                                    { value: 'all', label: t('deepAssessments.controlEfficacy.eventsAllSources', null, "All sources") },
                                    ...sources.map(source => ({ value: source.id, label: source.name || source.id }))
                                ]}
                                onChange={value => {
                                    setSourceFilter(!value || value === 'all' ? '' : String(value));
                                    setEventsOffset(0);
                                }}
                            />
                            <Button size="small" icon={<IconRefresh />} onClick={refreshAll} loading={eventsRes.loading}>
                                {t('deepAssessments.refresh', null, "Refresh")}
                            </Button>
                        </div>
                        <DataTable
                            columns={eventColumns}
                            dataSource={events}
                            rowKey="id"
                            loading={eventsRes.loading && !eventsRes.data}
                            pagination={false}
                            scroll={{ x: 1400 }}
                            emptyText={unmatchedOnly
                                ? t('deepAssessments.controlEfficacy.eventsEmptyUnmatched', null, "No unmatched alerts; all stored alerts are linked.")
                                : t('deepAssessments.controlEfficacy.eventsEmptyAll', null, "No alert events received yet.")}
                        />
                        <div className="assessment-pager">
                            <Space>
                                <Button
                                    size="small"
                                    disabled={eventsOffset === 0 || eventsRes.loading}
                                    onClick={() => setEventsOffset(value => Math.max(0, value - PAGE_SIZE))}
                                >
                                    {t('deepAssessments.previous', null, "Previous")}
                                </Button>
                                <Text type="tertiary">{t('deepAssessments.page', { number: Math.floor(eventsOffset / PAGE_SIZE) + 1 }, "Page {{number}}")}</Text>
                                <Button
                                    size="small"
                                    disabled={!eventsHasMore || eventsRes.loading}
                                    onClick={() => setEventsOffset(value => value + PAGE_SIZE)}
                                >
                                    {t('deepAssessments.next', null, "Next")}
                                </Button>
                            </Space>
                        </div>
                    </SectionCard>

                    <SectionCard
                        title={t('deepAssessments.controlEfficacy.observationsTitle', null, "Technique observations")}
                        description={t('deepAssessments.controlEfficacy.observationsDescription', null, "Observed MITRE ATT&CK techniques from rules, agents, manual entries, or linked alerts with derived alert status and dwell delta.")}
                        extra={canManage ? (
                            <Button size="small" icon={<IconPlus />} onClick={() => { setObservationDraft(emptyObservationDraft()); setObservationFormOpen(true); }}>
                                {t('deepAssessments.controlEfficacy.observationAdd', null, "Add observation")}
                            </Button>
                        ) : null}
                    >
                        <ErrorBanner error={observationsRes.error} onRetry={refreshAll} />
                        <DataTable
                            columns={observationColumns}
                            dataSource={observations}
                            rowKey="id"
                            loading={observationsRes.loading && !observationsRes.data}
                            pagination={false}
                            scroll={{ x: 1240 }}
                            emptyText={t('deepAssessments.controlEfficacy.observationEmpty', null, "No technique observations yet. Rules can add them from receipts or you can add one manually.")}
                        />
                        <div className="assessment-pager">
                            <Space>
                                <Button
                                    size="small"
                                    disabled={observationOffset === 0 || observationsRes.loading}
                                    onClick={() => setObservationOffset(value => Math.max(0, value - PAGE_SIZE))}
                                >
                                    {t('deepAssessments.previous', null, "Previous")}
                                </Button>
                                <Text type="tertiary">{t('deepAssessments.page', { number: Math.floor(observationOffset / PAGE_SIZE) + 1 }, "Page {{number}}")}</Text>
                                <Button
                                    size="small"
                                    disabled={!observationsHasMore || observationsRes.loading}
                                    onClick={() => setObservationOffset(value => value + PAGE_SIZE)}
                                >
                                    {t('deepAssessments.next', null, "Next")}
                                </Button>
                            </Space>
                        </div>
                    </SectionCard>
                </>
            ) : null}

            <Drawer
                visible={sourceFormOpen}
                title={t('deepAssessments.controlEfficacy.sourceAdd', null, "Add source")}
                aria-label={t('deepAssessments.controlEfficacy.sourceAdd', null, "Add source")}
                onCancel={() => setSourceFormOpen(false)}
                width={520}
                closable={busy !== 'create-source'}
                closeOnEsc={busy !== 'create-source'}
                maskClosable={busy !== 'create-source'}
                footer={(
                    <div className="assessment-form-actions">
                        <Button onClick={() => setSourceFormOpen(false)} disabled={busy === 'create-source'}>{t('common.cancel', null, "Cancel")}</Button>
                        <Button theme="solid" type="primary" onClick={createSource} loading={busy === 'create-source'} disabled={busy === 'create-source'}>
                            {t('deepAssessments.controlEfficacy.sourceSave', null, "Create source")}
                        </Button>
                    </div>
                )}
            >
                <div className="assessment-drawer">
                    <div className="assessment-field">
                        <Text strong>{t('deepAssessments.controlEfficacy.sourceName', null, "Name")}</Text>
                        <Input
                            value={sourceDraft.name}
                            onChange={value => setSourceDraft(prev => ({ ...prev, name: value }))}
                            placeholder={t('deepAssessments.controlEfficacy.sourceNamePlaceholder', null, "Example: Production WAF")}
                            aria-label={t('deepAssessments.controlEfficacy.sourceName', null, "Name")}
                            maxLength={120}
                        />
                    </div>
                    <div className="assessment-field">
                        <Text strong>{t('deepAssessments.controlEfficacy.sourceKind', null, "Source kind")}</Text>
                        <Select
                            aria-label={t('deepAssessments.controlEfficacy.sourceKind', null, "Source kind")}
                            value={sourceDraft.kind}
                            style={{ width: '100%' }}
                            optionList={SOURCE_KINDS.map(kind => ({
                                value: kind,
                                label: telemetrySourceKindText(t, kind)
                            }))}
                            onChange={value => setSourceDraft(prev => ({ ...prev, kind: String(value || 'siem') }))}
                        />
                    </div>
                    <div className="assessment-field">
                        <Text strong>{t('deepAssessments.controlEfficacy.sourceCoverage', null, "Coverage")}</Text>
                        <Select
                            aria-label={t('deepAssessments.controlEfficacy.sourceCoverage', null, "Coverage")}
                            value={sourceDraft.coverageMode}
                            style={{ width: '100%' }}
                            optionList={[
                                { value: 'all', label: t('deepAssessments.controlEfficacy.coverageAll', null, "All assessment assets") },
                                { value: 'assets', label: t('deepAssessments.controlEfficacy.coverageAssets', null, "Specific assets") }
                            ]}
                            onChange={value => setSourceDraft(prev => ({ ...prev, coverageMode: String(value || 'all') }))}
                        />
                    </div>
                    {sourceDraft.coverageMode === 'assets' ? (
                        <div className="assessment-field">
                            <Text strong>{t('deepAssessments.controlEfficacy.coverageAssetIds', null, "Asset IDs")}</Text>
                            <TextArea
                                value={sourceDraft.assetIdsText}
                                onChange={value => setSourceDraft(prev => ({ ...prev, assetIdsText: value }))}
                                placeholder={t('deepAssessments.controlEfficacy.coverageAssetsPlaceholder', null, "Enter asset IDs separated by commas or new lines")}
                                aria-label={t('deepAssessments.controlEfficacy.coverageAssetIds', null, "Asset IDs")}
                                rows={3}
                            />
                        </div>
                    ) : null}
                    <Paragraph type="tertiary" className="assessment-hint">
                        {t('deepAssessments.controlEfficacy.sourceFormHint', null, "The generic webhook adapter accepts the normalized alert envelope. Credentials are generated once and shown after creation.")}
                    </Paragraph>
                </div>
            </Drawer>

            <Drawer
                visible={Boolean(linkTarget)}
                title={t('deepAssessments.controlEfficacy.eventLinkTitle', null, "Link alert to observation")}
                aria-label={t('deepAssessments.controlEfficacy.eventLinkTitle', null, "Link alert to observation")}
                onCancel={() => setLinkTarget(null)}
                width={560}
                closable={busy !== 'link'}
                closeOnEsc={busy !== 'link'}
                maskClosable={busy !== 'link'}
                footer={(
                    <div className="assessment-form-actions">
                        <Button onClick={() => setLinkTarget(null)} disabled={busy === 'link'}>{t('common.cancel', null, "Cancel")}</Button>
                        <Button theme="solid" type="primary" onClick={submitLink} loading={busy === 'link'} disabled={busy === 'link'}>
                            {t('deepAssessments.controlEfficacy.eventLinkSubmit', null, "Link alert")}
                        </Button>
                    </div>
                )}
            >
                <div className="assessment-drawer">
                    {linkTarget ? (
                        <Text type="tertiary">
                            {linkTarget.rule_name || linkTarget.rule_id || linkTarget.external_id || linkTarget.id}
                        </Text>
                    ) : null}
                    <RadioGroup
                        type="button"
                        value={linkMode}
                        onChange={event => setLinkMode(event.target.value)}
                        options={[
                            { value: 'observation', label: t('deepAssessments.controlEfficacy.eventLinkExisting', null, "Existing observation") },
                            { value: 'manual', label: t('deepAssessments.controlEfficacy.eventLinkManual', null, "New observation") }
                        ]}
                    />
                    {linkMode === 'observation' ? (
                        <div className="assessment-field">
                            <Text strong>{t('deepAssessments.controlEfficacy.eventLinkObservation', null, "Observation")}</Text>
                            {pickerLoading && !pickerOptions.length ? (
                                <Text type="tertiary">{t('deepAssessments.controlEfficacy.eventLinkPickerLoading', null, "Loading observations…")}</Text>
                            ) : pickerOptions.length ? (
                                <Select
                                    aria-label={t('deepAssessments.controlEfficacy.eventLinkObservation', null, "Observation")}
                                    value={linkObservationId || undefined}
                                    placeholder={t('deepAssessments.controlEfficacy.eventLinkObservationPlaceholder', null, "Select an observation")}
                                    style={{ width: '100%' }}
                                    optionList={pickerOptions}
                                    filter
                                    onChange={value => setLinkObservationId(String(value || ''))}
                                />
                            ) : (
                                <Text type="tertiary">{t('deepAssessments.controlEfficacy.eventLinkNoObservations', null, "No observations yet; create one from a step, call, and technique.")}</Text>
                            )}
                        </div>
                    ) : (
                        <>
                            <div className="assessment-field">
                                <Text strong>{t('deepAssessments.controlEfficacy.eventLinkStepId', null, "Step ID")}</Text>
                                <Input
                                    value={linkStepId}
                                    onChange={setLinkStepId}
                                    placeholder={t('deepAssessments.controlEfficacy.observationStepPlaceholder', null, "Step ID from the intent queue")}
                                    aria-label={t('deepAssessments.controlEfficacy.eventLinkStepId', null, "Step ID")}
                                />
                            </div>
                            <div className="assessment-field">
                                <Text strong>{t('deepAssessments.controlEfficacy.eventLinkCallId', null, "Call ID")}</Text>
                                <Input
                                    value={linkCallId}
                                    onChange={setLinkCallId}
                                    placeholder={t('deepAssessments.controlEfficacy.observationCallPlaceholder', null, "Call ID from the receipt")}
                                    aria-label={t('deepAssessments.controlEfficacy.eventLinkCallId', null, "Call ID")}
                                />
                            </div>
                            <div className="assessment-field">
                                <Text strong>{t('deepAssessments.controlEfficacy.eventLinkTechniqueId', null, "Technique ID")}</Text>
                                <Input
                                    value={linkTechniqueId}
                                    onChange={setLinkTechniqueId}
                                    placeholder={t('deepAssessments.controlEfficacy.observationTechniquePlaceholder', null, "Example: T1046")}
                                    aria-label={t('deepAssessments.controlEfficacy.eventLinkTechniqueId', null, "Technique ID")}
                                />
                            </div>
                        </>
                    )}
                </div>
            </Drawer>

            <Drawer
                visible={observationFormOpen}
                title={t('deepAssessments.controlEfficacy.observationAdd', null, "Add observation")}
                aria-label={t('deepAssessments.controlEfficacy.observationAdd', null, "Add observation")}
                onCancel={() => setObservationFormOpen(false)}
                width={520}
                closable={busy !== 'observation'}
                closeOnEsc={busy !== 'observation'}
                maskClosable={busy !== 'observation'}
                footer={(
                    <div className="assessment-form-actions">
                        <Button onClick={() => setObservationFormOpen(false)} disabled={busy === 'observation'}>{t('common.cancel', null, "Cancel")}</Button>
                        <Button theme="solid" type="primary" onClick={submitObservation} loading={busy === 'observation'} disabled={busy === 'observation'}>
                            {t('deepAssessments.controlEfficacy.observationSave', null, "Save observation")}
                        </Button>
                    </div>
                )}
            >
                <div className="assessment-drawer">
                    <div className="assessment-field">
                        <Text strong>{t('deepAssessments.controlEfficacy.observationStepId', null, "Intent step ID")}</Text>
                        <Input
                            value={observationDraft.step_id}
                            onChange={value => setObservationDraft(prev => ({ ...prev, step_id: value }))}
                            placeholder={t('deepAssessments.controlEfficacy.observationStepPlaceholder', null, "Step ID from the intent queue")}
                            aria-label={t('deepAssessments.controlEfficacy.observationStepId', null, "Intent step ID")}
                        />
                    </div>
                    <div className="assessment-field">
                        <Text strong>{t('deepAssessments.controlEfficacy.observationCallId', null, "Tool call / receipt ID")}</Text>
                        <Input
                            value={observationDraft.call_id}
                            onChange={value => setObservationDraft(prev => ({ ...prev, call_id: value }))}
                            placeholder={t('deepAssessments.controlEfficacy.observationCallPlaceholder', null, "Call ID from the receipt")}
                            aria-label={t('deepAssessments.controlEfficacy.observationCallId', null, "Tool call / receipt ID")}
                        />
                    </div>
                    <div className="assessment-field">
                        <Text strong>{t('deepAssessments.controlEfficacy.observationTechniqueId', null, "ATT&CK technique ID")}</Text>
                        <Input
                            value={observationDraft.technique_id}
                            onChange={value => setObservationDraft(prev => ({ ...prev, technique_id: value }))}
                            placeholder={t('deepAssessments.controlEfficacy.observationTechniquePlaceholder', null, "Example: T1046")}
                            aria-label={t('deepAssessments.controlEfficacy.observationTechniqueId', null, "ATT&CK technique ID")}
                        />
                    </div>
                </div>
            </Drawer>

            <Modal
                visible={Boolean(credentials)}
                title={t('deepAssessments.controlEfficacy.credentialsTitle', null, "One-time webhook credentials")}
                width={680}
                maskClosable={false}
                closable={false}
                footer={(
                    <Button theme="solid" type="primary" onClick={() => setCredentials(null)}>
                        {t('common.close', null, "Close")}
                    </Button>
                )}
                onCancel={() => setCredentials(null)}
            >
                {credentials ? (
                    <div className="assessment-drawer">
                        <Banner
                            type="warning"
                            bordered
                            closeIcon={null}
                            description={t('deepAssessments.controlEfficacy.credentialsWarning', null, "Copy these credentials now. They are shown only once and will not be returned again; rotate the source to generate new credentials.")}
                        />
                        {credentials.sourceName ? (
                            <Text type="tertiary">{t('deepAssessments.controlEfficacy.sourceNameLabel', { name: credentials.sourceName }, "Source: {{name}}")}</Text>
                        ) : null}
                        <div className="assessment-credential-list">
                            {[
                                { key: 'token', label: t('deepAssessments.controlEfficacy.credentialsToken', null, "Bearer token"), value: credentials.token },
                                { key: 'signing_secret', label: t('deepAssessments.controlEfficacy.credentialsSecret', null, "Signing secret"), value: credentials.signing_secret },
                                { key: 'webhook_path', label: t('deepAssessments.controlEfficacy.credentialsPath', null, "Webhook path"), value: credentials.webhook_path }
                            ].map(item => (
                                <div key={item.key} className="assessment-credential-row">
                                    <Text strong>{item.label}</Text>
                                    <div className="assessment-credential-value">
                                        <code>{item.value || '—'}</code>
                                        <CopyButton
                                            size="small"
                                            text={item.value || ''}
                                            label={t('deepAssessments.controlEfficacy.copyField', { field: item.label }, "Copy {{field}}")}
                                        />
                                    </div>
                                </div>
                            ))}
                        </div>
                    </div>
                ) : null}
            </Modal>

            <Modal
                visible={Boolean(testResult)}
                title={t('deepAssessments.controlEfficacy.sourceTestTitle', null, "Local validation result")}
                width={680}
                footer={(
                    <Button theme="solid" type="primary" onClick={() => setTestResult(null)}>
                        {t('common.close', null, "Close")}
                    </Button>
                )}
                onCancel={() => setTestResult(null)}
            >
                {testResult ? (
                    <div className="assessment-drawer">
                        {testResult.sourceName ? (
                            <Text type="tertiary">{t('deepAssessments.controlEfficacy.sourceNameLabel', { name: testResult.sourceName }, "Source: {{name}}")}</Text>
                        ) : null}
                        <Space wrap spacing={8}>
                            <Tag size="small" color={testResult.data?.valid ? 'green' : 'red'}>
                                {testResult.data?.valid
                                    ? t('deepAssessments.controlEfficacy.sourceTestValid', null, "Valid payload")
                                    : t('deepAssessments.controlEfficacy.sourceTestInvalid', null, "Invalid payload")}
                            </Tag>
                            <Tag size="small" color="grey">
                                {t('deepAssessments.controlEfficacy.sourceTestNotStored', null, "No event stored")}
                            </Tag>
                        </Space>
                        {testResult.data?.note ? (
                            <Paragraph className="assessment-pre">{testResult.data.note}</Paragraph>
                        ) : null}
                        <JsonViewer
                            title={t('deepAssessments.controlEfficacy.sourceTestSample', null, "Sample payload")}
                            value={testResult.data?.sample || {}}
                            collapsed={false}
                        />
                    </div>
                ) : null}
            </Modal>
        </div>
    );
}
