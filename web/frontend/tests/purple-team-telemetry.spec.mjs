import { ASSESSMENT, STAMP, expect, ready, test } from './fixtures.mjs';

const base = `/api/deep-assessments/${ASSESSMENT.id}`;

function taskFixture() {
    return {
        ...ASSESSMENT, status: 'running', revision: 1, language: 'en-US',
        name: 'Purple team example', objective: 'Validate control coverage', summary: 'Fixture only'
    };
}

function telemetryFixtures() {
    const source = {
        id: 'tsrc-fixture', task_id: ASSESSMENT.id, kind: 'waf', adapter: 'generic', name: 'Production WAF',
        enabled: true, coverage: { mode: 'all' }, mapping: {}, created_at: STAMP, updated_at: STAMP, last_event_at: STAMP
    };
    const technique = { id: 'T1046', title: 'Network Service Discovery', tactics: ['discovery'] };
    const observation = {
        id: 'tobs-fixture', task_id: ASSESSMENT.id, step_id: 'one', call_id: 'call-one', technique_id: 'T1046',
        provenance: 'rule', confidence: 1, started_at: STAMP, finished_at: STAMP, evidence: { tool: 'nmap' },
        technique, alert_status: 'fired', dwell_delta_ms: 30000, disposition: 'blocked', covered_by: ['Production WAF'], links: []
    };
    const linkedEvent = {
        id: 'tevt-linked', task_id: ASSESSMENT.id, source_id: source.id, source_name: source.name, source_kind: source.kind,
        external_id: 'alert-1', status: 'fired', disposition: 'blocked', severity: 'high', rule_id: 'waf-1', rule_name: 'Scanner blocked',
        techniques: ['T1046'], observables: { host: 'app.example.test' }, message: 'Linked alert sample',
        fired_at: STAMP, received_at: STAMP, link_count: 1,
        links: [{ id: 'tlink-fixture', event_id: 'tevt-linked', observation_id: observation.id, link_method: 'auto', created_at: STAMP }]
    };
    const unmatchedEvent = {
        id: 'tevt-unmatched', task_id: ASSESSMENT.id, source_id: source.id, source_name: source.name, source_kind: source.kind,
        external_id: 'alert-2', status: 'fired', disposition: 'detected', severity: 'medium', rule_id: 'waf-2', rule_name: 'Unmatched alert sample',
        techniques: ['T1046'], observables: { host: 'app.example.test' }, message: 'Unmatched alert sample',
        fired_at: STAMP, received_at: STAMP, link_count: 0, links: []
    };
    const coverageRow = {
        technique, alert_status: 'fired', count: 1, dwell_delta_ms: 30000, disposition: 'blocked', status_counts: { fired: 1 }
    };
    const statusCounts = { fired: 1, missed: 0, pending: 0, suppressed: 0, partial: 0, not_monitored: 0 };
    return { source, technique, observation, linkedEvent, unmatchedEvent, coverageRow, statusCounts };
}

test('control efficacy tab manages sources, one-time credentials, and manual alert linking', async ({ page, mockApi }) => {
    await page.addInitScript(() => localStorage.setItem('csai_lang', 'en-US'));
    const fixtures = telemetryFixtures();
    const sources = [fixtures.source];
    const events = [fixtures.linkedEvent, fixtures.unmatchedEvent];
    const observations = [fixtures.observation];
    const summary = () => ({
        enabled: true, sources, source_count: sources.length, enabled_source_count: sources.filter(item => item.enabled).length,
        event_count: events.length, unmatched_event_count: events.filter(item => !item.links.length).length,
        observation_count: observations.length, link_count: events.reduce((sum, item) => sum + item.links.length, 0),
        status_counts: fixtures.statusCounts, coverage: [fixtures.coverageRow]
    });
    mockApi.respond('GET', base, { json: { task: taskFixture(), intent_counts: {}, step_total: 0 } });
    mockApi.respond('GET', `${base}/events`, { json: { events: [] } });
    mockApi.respond('GET', `${base}/telemetry`, () => ({ json: summary() }));
    mockApi.respond('GET', `${base}/telemetry/coverage`, () => ({
        json: {
            enabled: true, status_counts: fixtures.statusCounts, coverage: [fixtures.coverageRow],
            statuses: { fired: 1 }, unmatched_count: events.filter(item => !item.links.length).length,
            source_count: sources.length, dwell_average_ms: 30000, dwell_samples: 1
        }
    }));
    mockApi.respond('GET', `${base}/telemetry/sources`, () => ({ json: { enabled: true, sources } }));
    mockApi.respond('GET', `${base}/telemetry/events`, (_, url) => {
        const unmatchedOnly = url.searchParams.get('unmatched') === 'true';
        const status = url.searchParams.get('status') || '';
        const sourceFilter = url.searchParams.get('source_id') || '';
        const list = events.filter(item => (!unmatchedOnly || !item.links.length)
            && (!status || item.status === status)
            && (!sourceFilter || item.source_id === sourceFilter));
        return { json: { events: list, next_offset: list.length, has_more: false } };
    });
    mockApi.respond('GET', `${base}/telemetry/observations`, () => ({
        json: { observations, next_offset: observations.length, has_more: false }
    }));
    mockApi.respond('POST', `${base}/telemetry/sources`, ({ body }) => {
        const created = {
            id: 'tsrc-created', task_id: ASSESSMENT.id, kind: body.kind, adapter: 'generic', name: body.name,
            enabled: body.enabled !== false, coverage: body.coverage, mapping: {}, created_at: STAMP, updated_at: STAMP
        };
        sources.push(created);
        return {
            json: {
                source: created, token: 'fixture-bearer-token', signing_secret: 'fixture-signing-secret',
                webhook_path: `/api/webhooks/deep-assessments/${created.id}`
            }
        };
    });
    mockApi.respond('PUT', `${base}/telemetry/sources/tsrc-fixture`, ({ body }) => {
        const target = sources.find(item => item.id === 'tsrc-fixture');
        Object.assign(target, body);
        return { json: { source: target } };
    });
    mockApi.respond('POST', `${base}/telemetry/events/tevt-unmatched/link`, ({ body }) => {
        events.find(item => item.id === 'tevt-unmatched').links = [{
            id: 'tlink-manual', event_id: 'tevt-unmatched', observation_id: 'manual-obs', link_method: 'manual', created_at: STAMP
        }];
        events.find(item => item.id === 'tevt-unmatched').link_count = 1;
        return { json: { link: { id: 'tlink-manual', event_id: 'tevt-unmatched', observation_id: body.observation_id || 'manual-obs', link_method: 'manual', created_at: STAMP } } };
    });

    await page.goto(`/static/app/#/deep-assessments?id=${ASSESSMENT.id}&tab=controlEfficacy`);
    const main = await ready(page);
    await expect(main.getByText('Telemetry summary')).toBeVisible();
    await expect(main.getByText('Production WAF').first()).toBeVisible();
    await expect(main.getByText('Network Service Discovery').first()).toBeVisible();
    await expect(main.getByText('Unmatched alert sample').first()).toBeVisible();

    // Create a source and show one-time credentials.
    await main.getByRole('button', { name: 'Add source' }).click();
    const sourceSheet = page.locator('.semi-sidesheet:visible');
    await sourceSheet.getByRole('textbox', { name: 'Name' }).fill('Staging EDR');
    await sourceSheet.getByRole('button', { name: 'Create source' }).click();
    await expect.poll(() => mockApi.writes().find(item => item.path === `${base}/telemetry/sources`)?.body).toMatchObject({
        name: 'Staging EDR', kind: 'siem', coverage: { mode: 'all' }
    });
    const credentials = page.getByRole('dialog', { name: 'One-time webhook credentials' });
    await expect(credentials).toBeVisible();
    await expect(credentials.getByText('fixture-bearer-token')).toBeVisible();
    await expect(credentials.getByText('fixture-signing-secret')).toBeVisible();
    await expect(credentials.getByText('/api/webhooks/deep-assessments/tsrc-created')).toBeVisible();
    await credentials.getByRole('button', { name: 'Close' }).click();
    await expect(credentials).toHaveCount(0);

    // Toggle the existing source off.
    await main.getByRole('switch', { name: 'Enable telemetry source Production WAF' }).click();
    await expect.poll(() => mockApi.writes().find(item => item.method === 'PUT' && item.path.endsWith('/sources/tsrc-fixture'))?.body).toEqual({ enabled: false });

    // Manually link the unmatched alert through a new observation.
    const row = main.locator('.semi-table-row').filter({ hasText: 'alert-2' });
    await row.getByRole('button', { name: /Link$/ }).click();
    const linkSheet = page.locator('.semi-sidesheet:visible');
    await linkSheet.getByText('New observation', { exact: true }).click();
    await linkSheet.getByRole('textbox', { name: 'Step ID' }).fill('one');
    await linkSheet.getByRole('textbox', { name: 'Call ID' }).fill('call-one');
    await linkSheet.getByRole('textbox', { name: 'Technique ID' }).fill('T1190');
    await linkSheet.getByRole('button', { name: 'Link alert', exact: true }).click();
    await expect.poll(() => mockApi.writes().find(item => item.path.endsWith('/events/tevt-unmatched/link'))?.body).toEqual({
        step_id: 'one', call_id: 'call-one', technique_id: 'T1190'
    });
    await expect(main.locator('.semi-table-row').filter({ hasText: 'alert-2' })).toHaveCount(0);
});

test('control efficacy tab shows the disabled kill switch without mutation controls', async ({ page, mockApi }) => {
    await page.addInitScript(() => localStorage.setItem('csai_lang', 'en-US'));
    mockApi.respond('GET', base, { json: { task: taskFixture(), intent_counts: {}, step_total: 0 } });
    mockApi.respond('GET', `${base}/events`, { json: { events: [] } });
    mockApi.respond('GET', `${base}/telemetry`, { json: { enabled: false, sources: [], source_count: 0, enabled_source_count: 0, event_count: 0, unmatched_event_count: 0, observation_count: 0, link_count: 0, status_counts: {}, coverage: [] } });
    mockApi.respond('GET', `${base}/telemetry/sources`, { json: { enabled: false, sources: [] } });
    mockApi.respond('GET', `${base}/telemetry/coverage`, { json: { enabled: false, status_counts: {}, coverage: [], statuses: {}, unmatched_count: 0, source_count: 0, dwell_samples: 0 } });
    mockApi.respond('GET', `${base}/telemetry/events`, { json: { events: [], next_offset: 0, has_more: false } });
    mockApi.respond('GET', `${base}/telemetry/observations`, { json: { observations: [], next_offset: 0, has_more: false } });
    await page.goto(`/static/app/#/deep-assessments?id=${ASSESSMENT.id}&tab=controlEfficacy`);
    const main = await ready(page);
    await expect(main.getByText('Telemetry correlation is disabled')).toBeVisible();
    await expect(main.getByText(/purple_team\.enabled/)).toBeVisible();
    await expect(main.getByRole('button', { name: 'Add source' })).toHaveCount(0);
    expect(mockApi.writes()).toEqual([]);
});

test('graph overlay shows telemetry status legend and node observations', async ({ page, mockApi }) => {
    await page.addInitScript(() => localStorage.setItem('csai_lang', 'en-US'));
    const fixtures = telemetryFixtures();
    const task = taskFixture();
    const nodes = [
        { id: 'goal', kind: 'goal', title: 'Purple objective', state: 'running', body: 'Objective' },
        { id: 'step:one', step_id: 'one', kind: 'step', title: 'Scan target', state: 'completed', body: 'Instruction' },
        { id: 'receipt:call-one', step_id: 'one', kind: 'receipt', title: 'nmap receipt', state: 'completed', body: 'scan output' }
    ];
    const firedTelemetry = {
        techniques: [{ id: 'T1046', title: 'Network Service Discovery', tactics: ['discovery'], alert_status: 'fired', dwell_delta_ms: 30000, disposition: 'blocked', sources: ['Production WAF'], alerts: 1 }],
        alert_status: 'fired', dwell_delta_ms: 30000, disposition: 'blocked', alerts: 1, sources: ['Production WAF']
    };
    const missedTelemetry = {
        techniques: [{ id: 'T1190', title: 'Exploit Public-Facing Application', tactics: ['initial access'], alert_status: 'missed', sources: ['Production WAF'], alerts: 0 }],
        alert_status: 'missed', rolled_up: true, alerts: 0, sources: ['Production WAF']
    };
    const edges = [
        { source: 'goal', target: 'step:one', relation: 'plans', telemetry: missedTelemetry },
        { source: 'step:one', target: 'receipt:call-one', relation: 'executes', telemetry: firedTelemetry }
    ];
    mockApi.respond('GET', base, { json: { task, intent_counts: {}, step_total: 1 } });
    mockApi.respond('GET', `${base}/events`, { json: { events: [] } });
    mockApi.respond('GET', `${base}/graph`, { json: { nodes, edges, primary_count: 2, total: 3 } });
    mockApi.respond('GET', `${base}/graph/node`, (_, url) => {
        const node = nodes.find(item => item.id === url.searchParams.get('node_id')) || nodes[0];
        if (node.id !== 'receipt:call-one') return { json: { node } };
        return {
            json: {
                node: {
                    ...node,
                    telemetry: {
                        observations: [fixtures.observation],
                        alerts: [{ ...fixtures.linkedEvent, links: [] }],
                        techniques: firedTelemetry.techniques,
                        alert_status: 'fired',
                        dwell_delta_ms: 30000
                    }
                }
            }
        };
    });
    await page.goto(`/static/app/#/deep-assessments?id=${ASSESSMENT.id}&tab=graph`);
    const main = await ready(page);
    await main.getByRole('radiogroup', { name: 'Graph view' }).getByText('Execution records', { exact: true }).click();
    const overlaySwitch = main.getByRole('switch', { name: 'Toggle control efficacy overlay on graph edges' });
    await expect(overlaySwitch).toBeChecked();
    const legend = main.getByRole('group', { name: 'Control efficacy overlay legend' });
    await expect(legend).toBeVisible();
    await expect(legend.getByText('Fired', { exact: true })).toBeVisible();
    await expect(legend.getByText('Missed', { exact: true })).toBeVisible();
    await overlaySwitch.click();
    await expect(legend).toHaveCount(0);
    await overlaySwitch.click();
    await expect(legend).toBeVisible();

    const graph = main.getByRole('group', { name: 'Exploration graph' });
    await graph.getByRole('button', { name: 'nmap receipt', exact: true }).click();
    await expect(main.locator('.assessment-node-telemetry')).toBeVisible();
    await expect(main.locator('.assessment-node-telemetry')).toContainText('T1046 · Network Service Discovery · Fired');
    await expect(main.locator('.assessment-node-telemetry')).toContainText('Scanner blocked');
    await expect(main.locator('.assessment-node-telemetry')).toContainText('30.0 s');
    expect(mockApi.writes()).toEqual([]);
});
