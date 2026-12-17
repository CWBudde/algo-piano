import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import test from 'node:test';
import { createDemo, readTrack } from './demo.js';

const file = await readFile(new URL('./groove.mid', import.meta.url));
const midi = Uint8Array.from(file).buffer;
const bass = Uint8Array.from(await readFile(new URL('./groove-bass.mid', import.meta.url))).buffer;

test('the bass part stays in the extra octave and ends within the original score', () => {
    const notes = new Set();
    const events = readTrack(bass, true);
    assert.ok(events.length > 0);
    for (const { type, key } of events) {
        assert.ok(key >= 48 && key < 60);
        if (type === 144) {
            assert.ok(!notes.has(key));
            notes.add(key);
        } else {
            assert.ok(notes.delete(key));
        }
    }
    assert.equal(notes.size, 0);
    assert.ok(events.at(-1).time <= readTrack(midi).at(-1).time);
});

test('all MIDI strikes and pedal changes are paired within the playable range', () => {
    const notes = new Set();
    let pedal = false;
    const events = readTrack(midi);
    assert.ok(events.length > 0);
    for (const { type, key, value } of events) {
        if (type === 176) {
            assert.notEqual(pedal, value >= 64);
            pedal = value >= 64;
        } else if (type === 144 && value) {
            assert.ok(key >= 60 && key <= 83 && !notes.has(key));
            notes.add(key);
        } else {
            assert.ok(notes.delete(key));
        }
    }
    assert.equal(notes.size, 0);
    assert.equal(pedal, false);
    assert.throws(() => readTrack(midi.slice(0, -1)));
});

test('stop and end release the demo, and replay restarts the score', async t => {
    t.mock.method(globalThis, 'fetch', async url => new Response(url.pathname.endsWith('groove-bass.mid') ? bass : midi));
    let click, running, down;
    const notes = new Set();
    const demo = createDemo({
        button: {
            addEventListener(_, fn) { click = fn; },
            setAttribute(_, value) { running = value === 'true'; }
        },
        startAudio() {}, status() {},
        press(id) { notes.add(id); },
        release(id) { notes.delete(id); },
        pedal(value) { down = value; }
    });
    for (const rate of [44100, 48000]) {
        demo.setWide(rate === 48000);
        await click();
        demo.advance(128, rate);
        // The tune opens on an E minor ninth chord over a low E.
        const chord = ['demo-64', 'demo-67', 'demo-71', 'demo-74', 'demo-78'];
        assert.equal(notes.has('demo-52'), rate === 48000);
        demo.setWide(false);
        assert.deepEqual([...notes].sort(), chord);
        if (rate === 44100) {
            // The pedal first goes down in the bridge, about 17.6 seconds in.
            for (let i = 0; i < 18 * rate; i += 128) demo.advance(128, rate);
            assert.ok(down);
            await click();
        } else {
            demo.setWide(true);
            for (let i = 0; i < 1.4 * rate; i += 128) demo.advance(128, rate);
            assert.ok(notes.has('demo-55'));
            for (let i = 0; i < 40 * rate; i += 128) demo.advance(128, rate);
        }
        assert.equal(notes.size, 0);
        assert.equal(down, false);
        assert.equal(running, false);
    }
});
