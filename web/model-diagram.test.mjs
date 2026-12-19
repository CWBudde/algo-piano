import assert from 'node:assert/strict';
import test from 'node:test';
import { modelStages } from './model-diagram.js';

const base = {
    model: 'compact', rhodes: false, bridge: 'parallel', coupling: 'static',
    resonance: true, modes: 96, partials: 7, reverb: false, limiter: true
};
const stages = change => modelStages({ ...base, ...change });
const titles = change => stages(change).map(s => s.boxes.map(b => b.title));
const text = change => JSON.stringify(stages(change));

test('every voice has its own chain and ends at the output', () => {
    for (const rhodes of [false, true]) {
        for (const model of ['compact', 'dwg', 'modal']) {
            const result = stages({ model, rhodes });
            assert.deepEqual(result.at(-1).boxes.map(b => b.title), ['Output']);
            assert.ok(!JSON.stringify(result).includes('undefined'));
        }
    }
    assert.deepEqual(titles({})[1], ['Partials', 'Diffuse noise']);
    assert.deepEqual(titles({ model: 'dwg' })[1], ['String waveguides']);
    assert.deepEqual(titles({ model: 'dwg', rhodes: true })[1], ['Tine waveguides']);
    assert.deepEqual(titles({ model: 'modal' })[1], ['String modes']);
    assert.deepEqual(titles({ model: 'modal', rhodes: true }).flat(),
        ['Strike', 'Tine modes', 'Envelope', 'Tone', 'Output']);
});

test('live counts appear in the chain', () => {
    assert.match(text({}), /7 of 12/);
    assert.match(text({ model: 'modal' }), /96 of 144/);
    assert.match(text({ model: 'modal', rhodes: true }), /96 of 144/);
});

test('the bridge follows its selector for acoustic pianos only', () => {
    for (const model of ['dwg', 'modal']) {
        assert.deepEqual(titles({ model })[2], ['Bridge', 'Sympathetic ring']);
        assert.deepEqual(titles({ model, bridge: 'uncoupled' })[2], ['Sum']);
        assert.deepEqual(titles({ model, bridge: 'passive' })[2], ['Soundboard']);
        assert.ok(stages({ model, bridge: 'passive' })[2].exchange);
        assert.ok(!stages({ model })[2].exchange);
        assert.match(text({ model, coupling: 'off' }), /without interval coupling/);
        assert.match(text({ model, coupling: 'physical' }), /Physical interval coupling/);
        assert.ok(stages({ model, resonance: false })[2].boxes[1].off);
    }
    for (const bridge of ['parallel', 'uncoupled', 'passive']) {
        assert.deepEqual(titles({ model: 'dwg', rhodes: true, bridge })[2], ['Coupling', 'Sympathetic ring']);
    }
});

test('disabled output effects are marked in processing order', () => {
    const off = change => stages(change).at(-1).boxes[0].chain.map(p => [p.text, Boolean(p.off)]);
    assert.deepEqual(off({}), [['Reverb', true], ['Volume', false], ['Limiter', false]]);
    assert.deepEqual(off({ reverb: true, limiter: false }), [['Reverb', false], ['Volume', false], ['Limiter', true]]);
});

test('Resonator Hybrid keeps the streaming and Combined selection IDs', () => {
    for (const mkII of [false, true]) {
        assert.deepEqual(titles({ model: 'dwg-hybrid', mkII })[1], ['Resonator Hybrid']);
    }
    assert.deepEqual(titles({ model: 'dwg', study: true, harp: true })[1], ['Resonator Hybrid']);
    assert.deepEqual(titles({ model: 'dwg', study: true, harp: false })[1], ['DWG']);
});
