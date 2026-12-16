// Display the final Web Audio mix. The analyser is a side branch with no
// connection to the speakers, so it cannot change the gain or stereo image.
export function createSpectrum(canvas) {
    const ctx = canvas.getContext('2d');
    if (!ctx) {
        canvas.hidden = true;
        return;
    }
    const floor = -96;
    const layers = 16;
    const history = [];
    const reducedMotion = matchMedia('(prefers-reduced-motion: reduce)');
    let width = 0;
    let height, analyser, bins, coordinates;
    let lastFrame = 0;
    let running = false;
    let awakeUntil = 0;

    // Log frequency axis from 100 Hz to 20 kHz.
    const x = hz => 36 + (width - 60) * Math.log(hz / 100) / Math.log(200);
    const y = db => 12 + (height - 36) * db / floor;

    function draw() {
        ctx.clearRect(0, 0, width, height);
        ctx.font = '11px system-ui';
        ctx.fillStyle = '#9aaab9';
        ctx.strokeStyle = '#a6c8df17';
        ctx.lineWidth = 1;
        ctx.beginPath();
        ctx.textAlign = 'right';
        for (const db of [0, -24, -48, -72, floor]) {
            ctx.fillText(db === 0 ? 'dB' : db, 28, y(db) + 4);
            ctx.moveTo(36, y(db));
            ctx.lineTo(width - 24, y(db));
        }
        ctx.textAlign = 'center';
        const ticks = width < 520 ? [100, 500, 2000, 10000] :
            [100, 200, 500, 1000, 2000, 5000, 10000, 20000];
        for (const hz of ticks) {
            ctx.fillText(hz >= 1000 ? hz / 1000 + 'k' : hz + ' Hz', x(hz), height - 7);
            ctx.moveTo(x(hz), 12);
            ctx.lineTo(x(hz), y(floor));
        }
        ctx.stroke();
        // Recede older slices toward the back of the display. Only the
        // foreground trace is aligned to the dB scale.
        for (let i = history.length - 1; i >= 0; i--) {
            const age = i / layers;
            ctx.save();
            const lift = age * .32;
            ctx.translate(0, 12 * lift);
            ctx.scale(1, 1 - lift);
            ctx.globalAlpha = i === 0 ? 1 : .65 * (1 - age);
            ctx.strokeStyle = i === 0 ? '#ffe0a2' : '#f48b52';
            ctx.lineWidth = i === 0 ? 1.8 : 1;
            ctx.stroke(history[i]);
            ctx.restore();
        }
    }

    // Keep the strongest bin per pixel and smooth the joins between bins.
    // Break the line at silence so the noise floor doesn't form a bright bar.
    function trace(now) {
        const path = new Path2D();
        let px = 36, py = y(floor);
        path.moveTo(px, py);
        for (let i = 1; i < bins.length && coordinates[i] <= width - 24; i++) {
            if (coordinates[i] < 36) continue;
            const column = Math.round(coordinates[i]);
            let level = bins[i];
            while (i + 1 < bins.length && Math.round(coordinates[i + 1]) === column) {
                level = Math.max(level, bins[++i]);
            }
            if (level > floor) awakeUntil = now + 800;
            const next = y(Math.max(floor, Math.min(0, level)));
            if (next === y(floor) && py === next) {
                path.moveTo(column, next);
            } else {
                const mid = (px + column) / 2;
                path.bezierCurveTo(mid, py, mid, next, column, next);
            }
            px = column;
            py = next;
        }
        return path;
    }

    // A hidden canvas has no width. Pause until it is shown again.
    function resize() {
        const hidden = !width;
        width = canvas.clientWidth;
        if (!width) {
            running = false;
            return;
        }
        height = canvas.clientHeight;
        const scale = Math.min(devicePixelRatio, 2);
        canvas.width = width * scale;
        canvas.height = height * scale;
        ctx.setTransform(scale, 0, 0, scale, 0, 0);
        history.length = 0;
        if (analyser) {
            const step = analyser.context.sampleRate / analyser.fftSize;
            coordinates = Float32Array.from(bins, (_, i) => x(i * step));
        }
        draw();
        if (hidden && analyser) wake();
    }

    function wake() {
        awakeUntil = performance.now() + 1000;
        if (!running && width) {
            running = true;
            requestAnimationFrame(frame);
        }
    }
    new ResizeObserver(resize).observe(canvas);
    resize();

    function frame(now) {
        if (!running) return;
        const still = reducedMotion.matches;
        if (now - lastFrame >= (still ? 150 : 40)) {
            lastFrame = now;
            analyser.getFloatFrequencyData(bins);
            history.unshift(trace(now));
            history.length = Math.min(history.length, still ? 1 : layers);
            if (now >= awakeUntil) {
                history.length = 0;
                running = false;
            }
            draw();
        }
        if (running) requestAnimationFrame(frame);
    }

    return source => {
        if (!analyser) {
            analyser = source.context.createAnalyser();
            analyser.fftSize = 4096;
            analyser.smoothingTimeConstant = .55;
            bins = new Float32Array(analyser.frequencyBinCount);
            source.connect(analyser);
            resize();
        }
        wake();
    };
}
