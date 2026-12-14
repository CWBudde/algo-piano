// Display the final Web Audio mix. The analyser is a side branch with no
// connection to the speakers, so it cannot change the gain or stereo image.
export function createSpectrum(canvas) {
    const ctx = canvas.getContext('2d');
    if (!ctx) {
        canvas.hidden = true;
        return;
    }
    const floor = -84;
    const history = [];
    const reducedMotion = matchMedia('(prefers-reduced-motion: reduce)');
    let width, height, analyser, bins, coordinates;
    let lastFrame = 0;
    let running = false;
    let awakeUntil = 0;

    // Log frequency axis from 100 Hz to 20 kHz.
    const x = hz => 36 + (width - 60) * Math.log(hz / 100) / Math.log(200);
    const y = db => 12 + (height - 36) * db / floor;

    function draw() {
        ctx.clearRect(0, 0, width, height);
        ctx.font = '11px system-ui';
        ctx.fillStyle = '#c9baa1';
        ctx.strokeStyle = '#ecd6aa20';
        ctx.lineWidth = 1;
        ctx.beginPath();
        ctx.textAlign = 'right';
        for (const db of [0, -21, -42, -63, floor]) {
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
        if (!history.length) {
            ctx.font = '14px system-ui';
            ctx.fillStyle = '#e7d4b1';
            ctx.fillText(analyser ? 'Output spectrum' : 'Play a note to see its spectrum', x(1400), y(-34));
        }
        for (let i = history.length - 1; i >= 0; i--) {
            ctx.globalAlpha = i === 0 ? 1 : .45 * (1 - i / 12);
            ctx.strokeStyle = i === 0 ? '#ffe1a0' : '#f9ad49';
            ctx.lineWidth = i === 0 ? 1.7 : 1;
            ctx.stroke(history[i]);
        }
        ctx.globalAlpha = 1;
    }

    function resize() {
        width = canvas.clientWidth;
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
    }
    new ResizeObserver(resize).observe(canvas);
    resize();

    function frame(now) {
        const still = reducedMotion.matches;
        if (now - lastFrame >= (still ? 150 : 40)) {
            lastFrame = now;
            analyser.getFloatFrequencyData(bins);
            const path = new Path2D();
            path.moveTo(36, y(floor));
            for (let i = 1; i < bins.length && coordinates[i] <= width - 24; i++) {
                if (coordinates[i] < 36) continue;
                if (bins[i] > floor) awakeUntil = now + 600;
                path.lineTo(coordinates[i], y(Math.max(floor, Math.min(0, bins[i]))));
            }
            history.unshift(path);
            history.length = Math.min(history.length, still ? 1 : 12);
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
        awakeUntil = performance.now() + 1000;
        if (!running) {
            running = true;
            requestAnimationFrame(frame);
        }
    };
}
