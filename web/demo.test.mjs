import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import test from 'node:test';
import { createDemo, readPrelude } from './demo.js';

const file = await readFile(new URL('./prelude.mid', import.meta.url));
const midi = Uint8Array.from(file).buffer;
const bass = Uint8Array.from(await readFile(new URL('./prelude-bass.mid', import.meta.url))).buffer;

test('the bass part stays in the extra octave and ends within the original score', () => {
    const notes = new Set();
    const events = readPrelude(bass, true);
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
    assert.ok(events.at(-1).time <= readPrelude(midi).at(-1).time);
});

test('all MIDI strikes and pedal changes are paired within the playable range', () => {
    const notes = new Set();
    let pedal = false;
    const events = readPrelude(midi);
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
    assert.throws(() => readPrelude(midi.slice(0, -1)));
});

test('stop and end release the demo, and replay restarts the score', async t => {
    t.mock.method(globalThis, 'fetch', async url => new Response(url.pathname.endsWith('prelude-bass.mid') ? bass : midi));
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
        assert.ok(notes.has('demo-69'));
        assert.equal(notes.has('demo-57'), rate === 48000);
        demo.setWide(false);
        assert.deepEqual([...notes], ['demo-69']);
        for (let i = 0; i < 50; i++) demo.advance(128, rate);
        assert.ok(down);
        if (rate === 44100) await click();
        else {
            demo.setWide(true);
            for (let i = 0; i < 1.2 * rate; i += 128) demo.advance(128, rate);
            assert.ok(notes.has('demo-56'));
            for (let i = 0; i < 40 * rate; i += 128) demo.advance(128, rate);
        }
        assert.equal(notes.size, 0);
        assert.equal(down, false);
        assert.equal(running, false);
    }
});
