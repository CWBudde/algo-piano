// Both bundled format-0 tracks use explicit channel-1 messages and the
// standard default tempo (500,000 microseconds per quarter note).
export function readPrelude(buffer, bass = false) {
    const data = new DataView(buffer);
    const division = data.getUint16(12);
    if (data.getUint32(0) !== 0x4d546864 || data.getUint32(4) !== 6 ||
        data.getUint16(8) !== 0 || data.getUint16(10) !== 1 || !division ||
        division >= 32768 || data.getUint32(14) !== 0x4d54726b ||
        data.getUint32(18) !== buffer.byteLength - 22) {
        throw new Error('Invalid demo MIDI header');
    }
    const events = [];
    let pos = 22;
    let ticks = 0;
    while (pos < buffer.byteLength) {
        let delta = 0;
        let byte;
        do {
            byte = data.getUint8(pos++);
            delta = delta * 128 + (byte & 127);
        } while (byte & 128);
        ticks += delta;
        const type = data.getUint8(pos++);
        const key = data.getUint8(pos++);
        const value = data.getUint8(pos++);
        if (type === 255 && key === 47 && value === 0) return events;
        const note = (type === 144 || type === 128) &&
            (bass ? key >= 48 && key < 60 : key >= 60 && key <= 83);
        const sustain = !bass && type === 176 && key === 64;
        if ((!note && !sustain) || value > 127) {
            throw new Error('Unexpected MIDI event in prelude');
        }
        events.push({ time: ticks * 0.5 / division, type, key, value });
    }
    throw new Error('Incomplete demo MIDI');
}

async function loadTrack(bass, signal) {
    const file = bass ? './prelude-bass.mid' : './prelude.mid';
    const response = await fetch(new URL(file, import.meta.url), { signal });
    if (!response.ok) throw new Error('Could not load demo MIDI');
    return readPrelude(await response.arrayBuffer(), bass);
}

export function createDemo({ button, startAudio, press, release, pedal, status }) {
    let wide = false;
    let events;
    let next = 0;
    let frames = 0;
    let session = null;
    const held = new Set();

    function stop() {
        if (!session) return;
        session.abort();
        session = null;
        for (const key of held) release('demo-' + key);
        held.clear();
        pedal(false);
        button.textContent = '▶ Demo';
        button.setAttribute('aria-pressed', 'false');
        status('Ready to play');
    }

    function showTitle() {
        const range = wide ? 'Three' : 'Two';
        status(`Rachmaninoff · Prelude in C♯ minor, Op. 3 No. 2 · ${range}-octave excerpt`);
    }

    function setWide(enabled) {
        if (wide === enabled) return;
        wide = enabled;
        if (!session?.playing) return;
        if (!wide) {
            for (const key of held) {
                if (key >= 60) continue;
                release('demo-' + key);
                held.delete(key);
            }
        }
        showTitle();
    }

    button.addEventListener('click', async () => {
        if (session) return stop();
        const current = new AbortController();
        session = current;
        button.textContent = '■ Stop';
        button.setAttribute('aria-pressed', 'true');
        try {
            await startAudio();
            if (session !== current) return;
            if (!events) {
                // One timeline lets the bass enter or leave without restarting the phrase.
                const [score, bass] = await Promise.all([
                    loadTrack(false, current.signal), loadTrack(true, current.signal)
                ]);
                if (session !== current) return;
                events = score.concat(bass).sort((a, b) => a.time - b.time);
            }
            next = frames = 0;
            current.playing = true;
            showTitle();
        } catch (error) {
            if (session !== current) return;
            stop();
            status('Error: ' + error.message);
        }
    });

    // Follow rendered samples so browser timer throttling cannot change tempo.
    function advance(count, rate) {
        if (!session?.playing) return;
        while (next < events.length && events[next].time * rate <= frames) {
            const { type, key, value } = events[next++];
            if (type === 176) {
                pedal(value >= 64);
            } else if (type === 144 && value) {
                if (key < 60 && !wide) continue;
                held.add(key);
                press('demo-' + key, key, value);
            } else if (held.delete(key)) {
                release('demo-' + key);
            }
        }
        frames += count;
        if (next === events.length) stop();
    }
    return { stop, advance, setWide };
}
