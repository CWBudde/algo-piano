// The bundled format-0 score uses explicit channel-1 messages and the
// standard default tempo (500,000 microseconds per quarter note).
export function readPrelude(buffer) {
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
        const note = (type === 144 || type === 128) && key >= 60 && key <= 83;
        if ((!note && !(type === 176 && key === 64)) || value > 127) {
            throw new Error('Unexpected MIDI event in prelude');
        }
        events.push({ time: ticks * 0.5 / division, type, key, value });
    }
    throw new Error('Incomplete demo MIDI');
}

export function createDemo({ button, startAudio, press, release, pedal, status }) {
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

    button.addEventListener('click', async () => {
        if (session) return stop();
        const current = new AbortController();
        session = current;
        button.textContent = '■ Stop';
        button.setAttribute('aria-pressed', 'true');
        try {
            await startAudio();
            if (!events) {
                const response = await fetch(new URL('./prelude.mid', import.meta.url), { signal: current.signal });
                if (!response.ok) throw new Error('Could not load demo MIDI');
                events = readPrelude(await response.arrayBuffer());
            }
            if (session !== current) return;
            next = frames = 0;
            current.playing = true;
            status('Rachmaninoff · Prelude in C♯ minor, Op. 3 No. 2 · Two-octave excerpt');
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
                held.add(key);
                press('demo-' + key, key, value);
            } else {
                held.delete(key);
                release('demo-' + key);
            }
        }
        frames += count;
        if (next === events.length) stop();
    }
    return { stop, advance };
}
