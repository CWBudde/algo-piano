import assert from 'node:assert/strict';
import test from 'node:test';
import { createDynamics, plotCurve } from './dynamics.js';

test('curve covers velocities 1 to 127 and includes boosted and soft notes', () => {
    const { points, ticks } = plotCurve(Array.from({ length: 127 }, (_, i) => i - 117));
    assert.deepEqual(ticks, [12, -54, -120]);
    assert.equal(points[0][0], 40);
    assert.equal(points[126][0], 348);
    assert.ok(points[0][1] < 132);
    assert.ok(points[126][1] > 12);
    assert.deepEqual(plotCurve(Array(127).fill(0)).ticks, [0, -24, -48]);
});

test('dynamics wait for audio and reapply current controls when voices switch', t => {
    const els = new Map();
    function element(id) {
        if (!els.has(id)) els.set(id, {
            addEventListener(event, fn) { this[event] = fn; },
            setAttribute(key, value) { this[key] = value; },
            querySelector: element, querySelectorAll: () => []
        });
        return els.get(id);
    }
    globalThis.document = { getElementById: element };
    t.after(() => { delete globalThis.document; });
    function slider(group, id, label, min, max, step, value, format, change) {
        const input = element(id);
        input.valueAsNumber = value;
        input.change = change;
        return { input, display(v) { input.valueAsNumber = v; input.output = format(v); } };
    }
    const calls = [];
    element('dynamics-mode').value = 'balanced';
    let ready = false, sound = 'steinway';
    const controls = createDynamics(slider, () => ready, () => sound,
        (...args) => { calls.push(args); return true; },
        n => Array.from({ length: 127 }, (_, i) => n + i - 200));
    const mode = element('dynamics-mode');
    controls.sync();
    assert.equal(calls.length, 0);
    ready = true;
    controls.sync();
    assert.deepEqual(calls.pop(), ['balanced', 1, 1, 1, 1, 0]);
    mode.value = 'balanced';
    mode.change();
    assert.equal(calls.pop()[0], 'balanced');
    for (sound of ['salamander', 'yamaha-c3', 'kawai-grand', 'meta-upright']) {
        controls.sync();
        assert.equal(element('balanced-option').disabled, false);
        assert.equal(calls.pop()[0], 'balanced');
    }
    sound = 'rhodes';
    controls.sync();
    assert.equal(element('balanced-option').disabled, true);
    assert.equal(calls.pop()[0], 'measured');
    sound = 'steinway';
    controls.sync();
    assert.equal(calls.pop()[0], 'balanced');
    mode.value = 'custom';
    mode.change();
    assert.equal(element('dynamics-controls').hidden, false);
    element('dynamics-tilt').valueAsNumber = -1;
    element('dynamics-tilt').change();
    assert.deepEqual(calls.pop(), ['custom', 1, 1, 1, 1, -1]);
    sound = 'rhodes';
    controls.sync();
    assert.deepEqual(calls.pop(), ['custom', 1, 1, 1, 1, -1]);
    assert.equal(element('dynamics-individuality').disabled, true);
    element('dynamics').open = true;
    controls.preview(72, 127);
    assert.equal(element('preview-note').output, 'C5');
    assert.equal(element('preview-velocity').output, '127 · -2.0 dB');
    assert.equal(element('circle').cx, 348);
});
