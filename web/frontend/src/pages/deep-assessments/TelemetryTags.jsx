/** Localized tags and badges for purple-team telemetry states. */
import { Tag } from '@douyinfe/semi-ui';
import { useT } from '../../lib/i18n';
import {
    telemetryDispositionColor, telemetryDispositionText,
    telemetryEventStatusColor, telemetryEventStatusText,
    telemetryLinkMethodColor, telemetryLinkMethodText,
    telemetryProvenanceColor, telemetryProvenanceText,
    telemetrySourceKindColor, telemetrySourceKindText,
    telemetryStatusColor, telemetryStatusText
} from './labels';

export function TelemetryStatusTag({ status, size = 'small' }) {
    const t = useT();
    if (!status) return null;
    return <Tag size={size} color={telemetryStatusColor(status)}>{telemetryStatusText(t, status)}</Tag>;
}

export function TelemetryEventStatusTag({ status, size = 'small' }) {
    const t = useT();
    if (!status) return null;
    return <Tag size={size} color={telemetryEventStatusColor(status)}>{telemetryEventStatusText(t, status)}</Tag>;
}

export function TelemetryDispositionTag({ disposition, size = 'small' }) {
    const t = useT();
    if (!disposition) return null;
    return <Tag size={size} color={telemetryDispositionColor(disposition)}>{telemetryDispositionText(t, disposition)}</Tag>;
}

export function TelemetryProvenanceTag({ provenance, size = 'small' }) {
    const t = useT();
    if (!provenance) return null;
    return <Tag size={size} color={telemetryProvenanceColor(provenance)}>{telemetryProvenanceText(t, provenance)}</Tag>;
}

export function TelemetrySourceKindTag({ kind, size = 'small' }) {
    const t = useT();
    if (!kind) return null;
    return <Tag size={size} color={telemetrySourceKindColor(kind)}>{telemetrySourceKindText(t, kind)}</Tag>;
}

export function TelemetryLinkMethodTag({ method, size = 'small' }) {
    const t = useT();
    if (!method) return null;
    return <Tag size={size} color={telemetryLinkMethodColor(method)}>{telemetryLinkMethodText(t, method)}</Tag>;
}
