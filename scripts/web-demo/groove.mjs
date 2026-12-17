// Generates the web demo tune "Dorian Strut", an original funk groove in
// E dorian, as two format-0 MIDI files that web/demo.js can read:
//
//   web/groove.mid       C4–B5 (60–83) plus sustain pedal (CC 64)
//   web/groove-bass.mid  C3–B3 (48–59), played only when that octave shows
//
// The upper track is a complete arrangement on its own: chord voicings keep
// their roots in C4–B4 so the two-octave keyboard never sounds rootless.
//
// Run: node scripts/web-demo/groove.mjs
import { writeFileSync } from 'node:fs';

const DIVISION = 480;          // demo.js assumes 500,000 µs per quarter note
const SIXTEENTH = 132;         // ticks: 0.1375 s, about 109 BPM
const BAR = 16 * SIXTEENTH;
const SWING = 14;              // ticks added to every off-beat sixteenth

// Deterministic humanizing so regenerating gives byte-identical files.
let seed = 0x5eed;
function jitter(range) {
    seed = (seed * 1103515245 + 12345) & 0x7fffffff;
    return Math.round(((seed / 0x7fffffff) * 2 - 1) * range);
}

function at(bar, step) {
    const whole = Math.floor(step);
    return bar * BAR + Math.round(step * SIXTEENTH) + (whole % 2 ? SWING : 0);
}

const upper = [];
const bass = [];
const pedal = [];

// gate < 1 shortens notes for the staccato funk feel.
function hit(track, bar, step, length, keys, velocity, gate = 0.8) {
    const start = at(bar, step);
    const end = at(bar, step + length) - Math.round((1 - gate) * SIXTEENTH * Math.min(length, 2));
    for (const key of [].concat(keys)) {
        track.push({ start, end: Math.max(end, start + 30), key, velocity: velocity + jitter(4) });
    }
}

// Voicings, roots inside C4–B4.
const Em9 = [64, 67, 71, 74, 78];      // E G B D F#
const A13 = [69, 73, 78, 79];          // A C# F# G
const Cmaj7 = [60, 64, 67, 71];        // C E G B
const D6 = [62, 66, 69, 71];           // D F# A B
const B7 = [63, 66, 69, 71];           // B7/D#: D# F# A B
const G6 = [62, 67, 71, 76];           // G6/D: D G B E

// Clavinet-style stab pattern: [step, length, accent]
const stabs = [[0, 2, 1], [3, 1, 0], [6, 2, 1], [10, 1, 0], [11, 2, 1], [14, 1, 0]];

function comp(bar, chord, level = 0) {
    for (const [step, length, accent] of stabs) {
        hit(upper, bar, step, length, chord, (accent ? 78 : 58) + level, 0.7);
    }
}

// Bass riffs for the dorian vamp: [step, length, key, velocity]
const bassEm = [[0, 3, 52, 96], [3, 1, 52, 48], [6, 1, 50, 72], [7, 2, 52, 88],
    [10, 1, 55, 78], [11, 1, 57, 74], [12, 2, 59, 86], [14, 1, 57, 50], [15, 1, 55, 70]];
const bassA = [[0, 3, 57, 96], [3, 1, 57, 48], [6, 1, 55, 72], [7, 2, 57, 88],
    [10, 1, 52, 78], [11, 1, 55, 74], [13, 1, 50, 64], [14, 1, 50, 80], [15, 1, 51, 82]];

function riff(bar, notes) {
    for (const [step, length, key, velocity] of notes) hit(bass, bar, step, length, key, velocity, 0.75);
}

// Melodies: [step, length, key] with velocity per phrase.
function line(bar, notes, velocity = 88, gate = 0.85) {
    for (const [step, length, key] of notes) hit(upper, bar, step, length, key, velocity, gate);
}

const hookEm = [[2, 1, 76], [3, 1, 79], [4, 2, 81], [7, 1, 79], [8, 2, 76],
    [10, 1, 74], [11, 3, 76], [14, 1, 79], [15, 1, 81]];
const hookA = [[0, 3, 83], [3, 1, 81], [4, 2, 78], [7, 1, 76], [8, 3, 78],
    [12, 1, 73], [13, 1, 74], [14, 2, 76]];
const answerA = [[0, 3, 83], [4, 1, 81], [5, 1, 79], [6, 1, 78], [7, 1, 76],
    [8, 1, 74], [9, 3, 76]];
const callEm = [[0, 1, 79], [2, 1, 79], [3, 2, 81], [6, 1, 79], [8, 1, 76],
    [10, 1, 79], [11, 1, 81], [12, 4, 83]];
const runA = [[0, 1, 83], [1, 1, 81], [2, 1, 79], [3, 1, 78], [4, 1, 76],
    [5, 1, 74], [6, 1, 73], [7, 2, 71]];

// Bars 1–2: intro, chords and bass.
comp(0, Em9); riff(0, bassEm);
comp(1, A13); riff(1, bassA);

// Bars 3–8: the hook, its answer and a descending run into the bridge.
for (const bar of [2, 4]) {
    comp(bar, Em9, -8); riff(bar, bassEm); line(bar, hookEm);
    comp(bar + 1, A13, -8); riff(bar + 1, bassA);
    line(bar + 1, bar === 2 ? hookA : answerA);
}
comp(6, Em9, -6); riff(6, bassEm); line(6, callEm, 92);
hit(upper, 7, 0, 2, A13, 82, 0.7);
hit(upper, 7, 10, 1, A13, 70, 0.7);
hit(upper, 7, 11, 2, A13, 84, 0.7);
line(7, runA, 84, 0.9);
riff(7, [[0, 3, 57, 96], [7, 2, 57, 84], [10, 1, 55, 76], [11, 1, 52, 76], [14, 2, 50, 84]]);

// Bars 9–12: pop bridge over a chromatic bass climb C–D–D#–E, with pedal.
const bridge = [
    [Cmaj7, 48, [[0, 6, 79], [6, 2, 78], [8, 4, 76], [12, 2, 74], [14, 2, 76]]],
    [D6, 50, [[0, 6, 78], [6, 2, 76], [8, 2, 74], [10, 2, 76], [12, 2, 78], [14, 2, 81]]],
    [B7, 51, [[0, 6, 83], [6, 2, 81], [8, 4, 78], [12, 4, 75]]],
];
bridge.forEach(([chord, root, melody], i) => {
    const bar = 8 + i;
    if (i) pedal.push([at(bar, 0), false]);
    pedal.push([at(bar, 0) + 30, true]);
    for (let step = 0; step < 16; step += 2) {
        const accent = step === 0 || step === 6 || step === 10;
        hit(upper, bar, step, 2, chord, accent ? 74 : 54, 0.6);
    }
    hit(bass, bar, 0, 6, root, 92, 0.9);
    hit(bass, bar, 6, 4, root, 74, 0.9);
    hit(bass, bar, 10, 6, root, 82, 0.9);
    line(bar, melody, 86, 0.95);
});
pedal.push([at(11, 0), false], [at(11, 0) + 30, true]);
hit(upper, 11, 0, 7, Em9, 80, 0.95);
hit(bass, 11, 0, 7, 52, 96, 0.95);
line(11, [[0, 6, 76]], 84, 0.95);
pedal.push([at(11, 8), false]);
// Pickup break: bass and piano answer each other, then a run into the reprise.
hit(upper, 11, 8, 1, G6, 82, 0.6);
hit(bass, 11, 8, 1, 55, 90, 0.6);
hit(bass, 11, 9, 1, 57, 80, 0.6);
line(11, [[10, 1, 76], [11, 1, 78], [12, 1, 79], [13, 1, 81], [14, 2, 83]], 90, 0.9);

// Bars 13–15: reprise of the hook with the full band.
comp(12, Em9, -4); riff(12, bassEm); line(12, hookEm, 92);
comp(13, A13, -4); riff(13, bassA); line(13, hookA, 92);
comp(14, Em9, -2); riff(14, bassEm); line(14, callEm, 96);

// Bar 16: three A13 stabs and a held Em9 that rings under the pedal.
for (const [step, velocity] of [[0, 92], [3, 76], [6, 96]]) {
    hit(upper, 15, step, 1, A13, velocity, 0.6);
}
riff(15, [[0, 1, 57, 96], [3, 1, 57, 80], [6, 1, 57, 98]]);
const final = at(15, 10);
const ring = final + 5 * 4 * SIXTEENTH;
pedal.push([final + 30, true], [ring + 300, false]);
for (const key of [...Em9, 83]) upper.push({ start: final, end: ring, key, velocity: 96 + jitter(4) });
bass.push({ start: final, end: ring - 60, key: 52, velocity: 104 });

// A key cannot be struck again while held: merge simultaneous strikes and end
// each note just before the next strike of the same key.
function settle(notes) {
    const byKey = new Map();
    for (const note of notes) {
        if (!byKey.has(note.key)) byKey.set(note.key, []);
        byKey.get(note.key).push(note);
    }
    const settled = [];
    for (const list of byKey.values()) {
        list.sort((a, b) => a.start - b.start || b.end - a.end);
        for (const note of list) {
            const last = settled.length && settled.at(-1).key === note.key ? settled.at(-1) : null;
            if (last && last.start === note.start) {
                last.velocity = Math.max(last.velocity, note.velocity);
                last.end = Math.max(last.end, note.end);
                continue;
            }
            if (last && last.end >= note.start) last.end = note.start - 1;
            settled.push({ ...note });
        }
    }
    return settled;
}

function variable(value) {
    const bytes = [value & 127];
    while ((value >>= 7)) bytes.unshift((value & 127) | 128);
    return bytes;
}

function smf(notes, pedalEvents) {
    const events = [];
    for (const { start, end, key, velocity } of settle(notes)) {
        const v = Math.min(127, Math.max(1, velocity));
        events.push({ tick: start, order: 2, bytes: [0x90, key, v] });
        events.push({ tick: end, order: 0, bytes: [0x80, key, 64] });
    }
    for (const [tick, down] of pedalEvents) {
        events.push({ tick, order: 1, bytes: [0xb0, 64, down ? 127 : 0] });
    }
    // Note-offs, then pedal, then note-ons at equal ticks.
    events.sort((a, b) => a.tick - b.tick || a.order - b.order || a.bytes[1] - b.bytes[1]);
    const track = [];
    let previous = 0;
    for (const { tick, bytes } of events) {
        track.push(...variable(tick - previous), ...bytes);
        previous = tick;
    }
    track.push(0, 0xff, 0x2f, 0);
    const header = [0x4d, 0x54, 0x68, 0x64, 0, 0, 0, 6, 0, 0, 0, 1, DIVISION >> 8, DIVISION & 255];
    const length = track.length;
    return Uint8Array.from([...header, 0x4d, 0x54, 0x72, 0x6b,
        length >>> 24, (length >> 16) & 255, (length >> 8) & 255, length & 255, ...track]);
}

const web = new URL('../../web/', import.meta.url);
writeFileSync(new URL('groove.mid', web), smf(upper, pedal));
writeFileSync(new URL('groove-bass.mid', web), smf(bass, []));
