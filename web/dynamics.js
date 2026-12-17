// Display the engine's actual note-on curve. Keep dB scale changes in
// 12 dB increments so nearby keys and settings are easy to compare.
export function plotCurve(levels) {
    const top = Math.max(0, Math.ceil(Math.max(...levels) / 12) * 12);
    const bottom = Math.min(-48, Math.floor(Math.min(...levels) / 12) * 12);
    const points = levels.map((db, i) => [
        40 + 308 * i / 126,
        12 + 120 * (top - db) / (top - bottom)
    ]);
    return { points, ticks: [top, (top + bottom) / 2, bottom] };
}

const noteNames = ['C', 'C♯', 'D', 'D♯', 'E', 'F', 'F♯', 'G', 'G♯', 'A', 'A♯', 'B'];
const percent = v => Math.round(v * 100) + '%';
const exponent = v => v.toFixed(2);

export function createDynamics(slider, ready, sound, apply, curve) {
    const panel = document.getElementById('dynamics');
    const mode = document.getElementById('dynamics-mode');
    const balanced = document.getElementById('balanced-option');
    let preferred = mode.value;
    const custom = document.getElementById('dynamics-controls');
    const preview = document.getElementById('dynamics-preview');
    const prompt = document.getElementById('dynamics-prompt');
    const description = document.getElementById('dynamics-description');
    const marker = preview.querySelector('circle');
    const controls = [
        ['range', 'Dynamic range', .25, 2, .01, 1, percent],
        ['individuality', 'Key individuality', 0, 1, .01, 1, percent],
        ['sensitivity', 'Velocity sensitivity', .25, 3, .05, 1, exponent],
        ['timbre', 'Timbre sensitivity', .25, 3, .05, 1, exponent],
        ['tilt', 'Keyboard balance', -3, 3, .1, 0, v => v.toFixed(1) + ' dB/oct']
    ].map(([id, ...args]) => slider(custom.id, 'dynamics-' + id, ...args, sync).input);

    let levels, points;
    const note = slider(preview.id, 'preview-note', 'Preview key', 48, 83, 1, 60,
        n => noteNames[n % 12] + (Math.floor(n / 12) - 1), draw);
    const velocity = slider(preview.id, 'preview-velocity', 'MIDI velocity', 1, 127, 1, 80,
        v => levels ? v + ' · ' + levels[v - 1].toFixed(1) + ' dB' : String(v), mark);

    function mark(v) {
        if (!points) return;
        const [x, y] = points[v - 1];
        marker.setAttribute('cx', x);
        marker.setAttribute('cy', y);
    }

    function draw() {
        if (!panel.open || preview.hidden) return;
        levels = curve(note.input.valueAsNumber);
        const plot = plotCurve(levels);
        points = plot.points;
        preview.querySelector('polyline').setAttribute('points', points.join(' '));
        preview.querySelectorAll('text').forEach((el, i) => { el.textContent = plot.ticks[i]; });
        const v = velocity.input.valueAsNumber;
        velocity.display(v);
        mark(v);
    }

    function sync() {
        const electric = ['rhodes','rhodes-mk2','wurlitzer','cp80','pianet'].includes(sound()) || sound().startsWith('harpsi-');
        balanced.disabled = electric;
        mode.value = preferred === 'balanced' && balanced.disabled ? 'measured' : preferred;
        const measured = sound() === 'rhodes-mk2'
            ? 'Velocity controls the level of a single fitted strike per key.'
            : electric ? 'Uses the electric piano’s fitted timbres and synthetic level curve.' : 'Uses recorded differences between keys and strike levels.';
        description.textContent = {
            normalized: 'All keys follow the same standard level curve.',
            measured,
            balanced: 'Stereo level correction, 75% dynamic range and 60% key individuality.',
            custom: measured + ' Adjust level and timbre independently.'
        }[mode.value];
        custom.hidden = mode.value !== 'custom';
        controls[1].disabled = electric;
        const active = ready();
        const ok = active && apply(mode.value, ...controls.map(input => input.valueAsNumber));
        prompt.hidden = ok;
        preview.hidden = !ok;
        if (active && !ok) prompt.textContent = 'Could not apply dynamics.';
        draw();
    }

    mode.disabled = false;
    mode.addEventListener('change', () => {
        preferred = mode.value;
        sync();
    });
    panel.addEventListener('toggle', draw);
    return {
        sync,
        preview(n, v) {
            note.display(n);
            velocity.display(v);
            draw();
        }
    };
}
