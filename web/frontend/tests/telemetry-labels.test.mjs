import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { createTranslator } from '../src/lib/messages.js';
import {
    TELEMETRY_STATUS_ORDER,
    formatDwellDelta,
    telemetryDispositionText,
    telemetryEdgeSummary,
    telemetryEventStatusText,
    telemetryLinkMethodText,
    telemetryProvenanceText,
    telemetrySourceKindText,
    telemetryStatusHexColor,
    telemetryStatusText
} from '../src/pages/deep-assessments/labels.js';
import { buildGraphSvg } from '../src/pages/graph/graphExport.js';

const languages = ['zh-CN', 'en-US', 'ru-RU', 'ar-SA'];
const catalogs = Object.fromEntries(languages.map(language => [
    language,
    JSON.parse(readFileSync(new URL(`../../static/i18n/${language}.json`, import.meta.url), 'utf8'))
]));

test('telemetry labels resolve in all four locales without key fallbacks', () => {
    for (const language of languages) {
        const t = createTranslator(catalogs[language]);
        for (const status of TELEMETRY_STATUS_ORDER) {
            const label = telemetryStatusText(t, status);
            assert.ok(label && label !== `deepAssessments.controlEfficacy.status.${status}`, `${language} ${status}`);
            assert.ok(telemetryStatusHexColor(status).startsWith('#'));
            if (language !== 'zh-CN') assert.doesNotMatch(label, /\p{Script=Han}/u);
        }
        for (const value of ['fired', 'resolved', 'suppressed']) {
            assert.ok(telemetryEventStatusText(t, value));
        }
        for (const value of ['blocked', 'detected', 'allowed', 'unknown']) {
            assert.ok(telemetryDispositionText(t, value));
        }
        for (const value of ['rule', 'agent', 'manual', 'alert']) {
            assert.ok(telemetryProvenanceText(t, value));
        }
        for (const value of ['siem', 'edr', 'waf']) {
            assert.ok(telemetrySourceKindText(t, value));
        }
        for (const value of ['auto', 'manual']) {
            assert.ok(telemetryLinkMethodText(t, value));
        }
    }
});

test('dwell delta formatting and edge summaries localize values', () => {
    for (const language of languages) {
        const t = createTranslator(catalogs[language]);
        assert.equal(formatDwellDelta(t, null), '—');
        assert.equal(formatDwellDelta(t, 850), t('deepAssessments.controlEfficacy.dwellMs', { value: 850 }));
        assert.equal(formatDwellDelta(t, -850), `-${t('deepAssessments.controlEfficacy.dwellMs', { value: 850 })}`);
        assert.equal(formatDwellDelta(t, 1250), t('deepAssessments.controlEfficacy.dwellSeconds', { value: '1.3' }));
        assert.equal(formatDwellDelta(t, 61500), t('deepAssessments.controlEfficacy.dwellMinutes', { minutes: 1, seconds: 2 }));
        const summary = telemetryEdgeSummary(t, {
            alert_status: 'fired',
            techniques: [{ id: 'T1046' }, { id: 'T1190' }, { id: 'T1110' }, { id: 'T1003' }]
        });
        assert.ok(summary.includes('T1046, T1190, T1110 +1'));
        assert.ok(summary.includes(telemetryStatusText(t, 'fired')));
    }
});

test('graph export renders forced telemetry labels even with many edges', () => {
    const nodes = [
        { id: 'goal', x: 20, y: 20, width: 216, height: 98, category: 'Goal', title: 'Goal' },
        { id: 'step:1', x: 320, y: 20, width: 216, height: 98, category: 'Intent', title: 'Step' }
    ];
    const edges = Array.from({ length: 29 }, (_, index) => ({
        source: 'goal',
        target: 'step:1',
        label: `edge-${index}`,
        forceLabel: index === 0,
        dashed: index === 0
    }));
    edges[0].label = 'T1046 · Fired';
    const { xml } = buildGraphSvg({ nodes, edges, label: 'Exploration graph' });
    assert.ok(xml.includes('T1046 · Fired'));
    assert.ok(xml.includes('stroke-dasharray="6 4"'));
    assert.ok(!xml.includes('>edge-1</text>'));
    assert.ok(!xml.includes('>edge-2</text>'));
});
