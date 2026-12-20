/** Orchestration profiles (main agents): used by project, batch task, and other forms. */
import { api } from './http';
import { useAuth } from './auth';
import { useResource } from '../components/hooks';

export function useAgentProfiles() {
    const { hasPermission } = useAuth();
    const enabled = hasPermission('agent:execute');
    const resource = useResource(({ signal } = {}) => api.get('/multi-agent/profiles', null, { signal }), [enabled], { skip: !enabled });
    const profiles = Array.isArray(resource.data?.profiles) ? resource.data.profiles : [];
    return { profiles, ready: Boolean(resource.data), loading: resource.loading, enabled };
}

export function agentProfileModeLabel(mode, t) {
    switch (mode) {
        case 'plan_execute': return t('chat.agentModePlanExecuteLabel', null, 'Plan-Execute');
        case 'supervisor': return t('agentProfiles.modeSupervisor', null, 'Supervisor');
        default: return t('agentProfiles.modeDeep', null, 'Deep');
    }
}

/** Options: the first entry is "Use default", followed by all orchestration profiles (name · mode), optionally filtered by mode. */
export function agentProfileOptions(profiles, t, { currentId = '', mode = '' } = {}) {
    const list = (Array.isArray(profiles) ? profiles : []).filter(item => item?.id && (!mode || item.mode === mode));
    const options = [
        { value: '', label: t('agentProfiles.default', null, 'Default orchestrator') },
        ...list.map(item => ({
            value: item.id,
            label: `${item.name || item.id} · ${agentProfileModeLabel(item.mode, t)}${item.is_default ? ` · ${t('agentsPage.catalog.defaultTag', null, 'Default')}` : ''}`
        }))
    ];
    if (currentId && !options.some(option => option.value === currentId)) {
        options.push({ value: currentId, label: t('agentProfiles.missing', { id: currentId }, `${currentId} (unavailable)`) });
    }
    return options;
}
