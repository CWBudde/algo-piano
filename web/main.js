// Main thread JavaScript - loads WASM and drives audio rendering

import { addStudySounds, available, cancelStudy, harpsichord, partialLimit, prepareStudy, publicHybrids, studyBank } from './study.js?v=mk2-5';
import { createBanks } from './banks.js?v=3';
import { createDynamics } from './dynamics.js?v=7';
import { createDemo } from './demo.js?v=groove-1';
import { createSpectrum } from './spectrum.js?v=4';
import { renderModel } from './model-diagram.js?v=6';

const banks = createBanks((model, sound, bytes) =>
    model === 'dwg-hybrid' ? wasmInstallHybrid(sound, bytes) : wasmLoadBank(model, sound, bytes));
const showSpectrum = createSpectrum(document.getElementById('spectrum'));
let audioContext = null;
let outputNode = null;
let wasmMemory = null;
let wasmMemoryBuffer = null;
let initAudioPromise = null;
const heldNotes = new Set();
const latchedNotes = new Set();
// Remember the note struck by each key/pointer even across octave changes.
const pressedInputs = new Map();
const computerKeys = ['A', 'W', 'S', 'E', 'D', 'F', 'T', 'G', 'Y', 'H', 'U', 'J', 'K'];
let keyboardRoot = 60;
let audioReady = false;
let studyEnabled = false;
let hybridSounds = [];
let dynamics;
let sustainPedalDown = false;
let demoPedalDown = false;
let demo;
let damperEngaged = true;
let sustainLevel = 100;
let masterVolume = 100;
let limiterEnabled = true;
let reverbEnabled = false;
let reverbAmount = 20;
let reverbRoomSize = 72;
const physicalVoices = {};
let bridgeMode = "parallel";
let stringModel = 'modal';
let pianoSound = 'steinway';
let acousticModel = stringModel;
let shownVoice; // The voice whose parameter sliders are on the page.
const electricVoices = {
    rhodes: {},
    'rhodes-mk2': {
        modal: { live: { voice_gain: 1, brightness: 0 } },
        'dwg-hybrid': { live: { voice_gain: 1, brightness: 0 } }
    },
    wurlitzer: { modal: { live: { voice_gain: 1, brightness: 0 } } }
};
const velocityCurve = {
    mode: 'power',
    exponent: 1.7,
    floor: 0.0
};
const KEYBOARD_STORAGE = 'algo-piano.keyboard';
const keyboardSettings = loadKeyboardSettings();
const RENDER_CHUNK_FRAMES = 128;
// Allow roughly 10 ms for main-thread scheduling while keeping MIDI at 128-frame resolution.
const SCRIPT_BUFFER_SIZE = 512;

// Storage may be blocked or hold values from another version.
function loadKeyboardSettings() {
    let saved;
    try {
        saved = JSON.parse(localStorage.getItem(KEYBOARD_STORAGE));
    } catch {
        // Use the defaults.
    }
    const pick = (value, choices, fallback) => choices.includes(value) ? value : fallback;
    const velocity = saved?.velocity;
    return {
        range: pick(saved?.range, ['auto', '2', '3'], 'auto'),
        octave: pick(saved?.octave, [3, 4, 5], 4),
        velocity: Number.isInteger(velocity) && velocity >= 1 && velocity <= 127 ? velocity : 96,
        labels: pick(saved?.labels, ['keys', 'notes', 'off'], 'keys')
    };
}

function saveKeyboardSetting(name, value) {
    keyboardSettings[name] = value;
    try {
        localStorage.setItem(KEYBOARD_STORAGE, JSON.stringify(keyboardSettings));
    } catch {
        // The setting still applies until reload.
    }
}

function normalizeVelocityCurveMode(mode) {
    const normalized = String(mode || '').trim().toLowerCase();
    if (normalized === 'linear' || normalized === 'power') {
        return normalized;
    }
    return 'power';
}

let syncVelocityControls;
function setVelocityCurve(config = {}) {
    if (config.mode !== undefined) {
        velocityCurve.mode = normalizeVelocityCurveMode(config.mode);
    }
    if (config.exponent !== undefined) {
        const exp = Number(config.exponent);
        if (Number.isFinite(exp) && exp > 0) {
            velocityCurve.exponent = exp;
        }
    }
    if (config.floor !== undefined) {
        const floor = Number(config.floor);
        if (Number.isFinite(floor)) {
            velocityCurve.floor = Math.min(0.99, clamp01(floor));
        }
    }
    if (syncVelocityControls) syncVelocityControls();
}

function applyVelocityCurveFromURL() {
    const params = new URLSearchParams(window.location.search);
    const mode = params.get('vel_curve');
    const exponent = params.get('vel_exp');
    const floor = params.get('vel_floor');

    const next = {};
    if (mode !== null) next.mode = mode;
    if (exponent !== null) next.exponent = Number(exponent);
    if (floor !== null) next.floor = Number(floor);

    if (Object.keys(next).length > 0) {
        setVelocityCurve(next);
    }
}

async function init() {
    try {
        applyVelocityCurveFromURL();
        window.setPianoVelocityCurve = setVelocityCurve;
        window.getPianoVelocityCurve = () => ({ ...velocityCurve });

        // Load WASM
        const go = new Go();
        // Instantiate the small SIMD helper against Go's memory after
        // the main module has created it. The scalar path remains usable.
        let kernel;
        go.importObject.piano = {
            available: () => kernel ? 1 : 0,
            advance: (a,n,k,w,o,c,b,d) => kernel(a,n,k,w,o,c,b,d)
        };
        // The private server overrides the public list with its installed hybrids.
        // Start the chosen bank as soon as the WASM response headers arrive.
        const wasm = await fetch('dist/piano.wasm?v=mk2-1');
        hybridSounds = wasm.headers.get('X-Piano-Hybrids')?.split(',').filter(Boolean) ?? publicHybrids;
        if (wasm.headers.get('X-Piano-Default-Model') === 'dwg-hybrid') {
            stringModel = 'dwg-hybrid';
        }
        const [result] = await Promise.all([
            WebAssembly.instantiateStreaming(wasm, go.importObject),
            banks.download(stringModel, pianoSound)
        ]);
        wasmMemory = result.instance.exports.mem || result.instance.exports.memory || null;
        if (!wasmMemory) {
            throw new Error('WASM memory export not found');
        }
        try {
            const simd = await WebAssembly.instantiateStreaming(fetch('modal.wasm?v=1'),
                { env: { memory: wasmMemory } });
            kernel = simd.instance.exports.advance;
        } catch (error) {
            console.warn('Using scalar modal synthesis', error);
        }
        window.__algoPianoWasmMemory = wasmMemory;
        go.run(result.instance);

        // Go registers its exports synchronously before parking main.
        if (typeof wasmInit === 'undefined' || typeof wasmLoadBank === 'undefined') {
            throw new Error('WASM exports not found');
        }

        await banks.load(stringModel, pianoSound);
        window.loadPianoIR = (kind, buffer) => wasmLoadIR(kind, buffer);
        for (const model of ['dwg', 'modal']) {
            const defaults = JSON.parse(wasmGetVoiceDefaults(model));
            physicalVoices[model] = {
                defaults,
                overrides: {},
                coupling: defaults.coupling_mode || 'static',
                live: {
                    voice_gain: 1,
                    hammer_stiffness_scale: defaults.hammer_stiffness_scale,
                    brightness: 0
                }
            };
        }

        const live = { voice_gain: 1, brightness: 0 };
        for (const model of ['dwg', 'modal']) {
            const defaults = { ...physicalVoices[model].defaults, bark_curve: 1, tine_treble_loss: 1 };
            electricVoices.rhodes[model] = { defaults, overrides: {}, live };
        }

        updateStatus('Click a piano key or press A to start. Z and X switch octaves.');

        const publicSounds = Array.from(document.getElementById('piano-sound').options, o => o.value);
        studyEnabled = typeof wasmInstallStudy === 'function';
        // Only warm models that have banks for the standard piano set.
        const models = Array.from(document.getElementById('string-model').options, o => o.value);
        if (studyEnabled && hybridSounds.length && typeof wasmInstallHybrid === 'function') {
            document.getElementById('string-model').add(new Option('Resonator Hybrid', 'dwg-hybrid'), 2);
            physicalVoices['dwg-hybrid'] = {
                defaults: { resonance_gain: 0.00003 }, overrides: {}, coupling: 'off',
                live: { voice_gain: 1, brightness: 0 }
            };
        }
        if (studyEnabled) addStudySounds(document.getElementById('piano-sound'), electricVoices);
        // Generate piano keyboard
        generateKeyboard();
        setTimeout(() => banks.warm(models, publicSounds,
            () => !audioReady), 0);

    } catch (error) {
        console.error('Failed to load WASM:', error);
        updateStatus('Error: ' + error.message);
    }
}

function updateStatus(message) {
    const loading = document.getElementById('loading');
    const ready = document.getElementById('ready');
    const info = document.getElementById('info');

    loading.style.display = 'none';
    ready.style.display = 'none';
    info.style.display = 'none';

    if (message.startsWith('Error:')) {
        info.textContent = message;
        info.style.display = 'block';
        info.style.color = '#ff6b6b';
    } else if (message.includes('Click')) {
        ready.textContent = message;
        ready.style.display = 'block';
    } else {
        info.textContent = message;
        info.style.display = 'block';
        info.style.color = '';
    }
}

function generateKeyboard() {
    const keyboard = document.getElementById('piano-keyboard');

    // Create a container for the keys
    const keysContainer = document.createElement('div');
    keysContainer.className = 'keys-container';
    keyboard.appendChild(keysContainer);

    const startNote = 48; // C3 is shown only when seven more white keys fit.
    const numOctaves = 3;

    const whiteKeyPattern = [0, 2, 4, 5, 7, 9, 11]; // C D E F G A B
    // Offset sharps slightly to leave room for fingers within each group.
    const blackKeys = [[1, -0.08], [3, 0.08], [6, -0.08], [8, 0], [10, 0.08]];
    // Generate white keys first
    for (let octave = 0; octave < numOctaves; octave++) {
        for (let i = 0; i < whiteKeyPattern.length; i++) {
            const noteOffset = whiteKeyPattern[i];
            const midiNote = startNote + octave * 12 + noteOffset;

            const key = document.createElement('div');
            key.className = 'key white';
            key.dataset.note = midiNote;

            keysContainer.appendChild(key);
        }
    }

    // Generate black keys on top
    for (let octave = 0; octave < numOctaves; octave++) {
        for (const [offset, shift] of blackKeys) {
            const key = document.createElement('div');
            key.className = 'key black';
            key.dataset.note = startNote + octave * 12 + offset;

            const whiteKeysBefore = whiteKeyPattern.filter(n => n < offset).length;
            const position = whiteKeysBefore + octave * whiteKeyPattern.length + shift;
            key.style.left = `calc((${position} - var(--skip)) * var(--unit))`;
            keysContainer.appendChild(key);
        }
    }

    for (const key of keysContainer.children) {
        const label = document.createElement('div');
        label.className = 'key-label';
        key.appendChild(label);
    }
    attachKeyboardListeners();
}

function setCouplingMode(mode) {
    const voice = physicalVoices[stringModel];
    if (!voice) return;
    if (!audioReady || wasmSetCouplingMode(mode)) {
        voice.coupling = mode;
    }
    document.getElementById('coupling-mode').value = voice.coupling;
    updateModelView();
}

function updateModelView() {
    const rhodes = pianoSound === 'rhodes';
    const voice = (electricVoices[pianoSound] ?? physicalVoices)[stringModel];
    const values = { ...voice?.defaults, ...voice?.overrides };
    renderModel(document.getElementById('model-view'), document.getElementById('tone-heading').textContent, {
        model: stringModel,
        rhodes,
        mkII: pianoSound === 'rhodes-mk2',
        study: studyBank(stringModel,pianoSound),
        harp: harpsichord(pianoSound),
        wurlitzer: pianoSound === 'wurlitzer',
        bridge: bridgeMode,
        coupling: values.coupling_amount === 0 ? 'off' : voice?.coupling,
        resonance: values.resonance_gain > 0,
        modes: values.modal_modes,
        maxPartials: partialLimit(pianoSound),
        partials: compactValues.partials,
        reverb: reverbEnabled,
        limiter: limiterEnabled
    });
}

function setStringModel(next, sound = pianoSound) {
    const select = document.getElementById('string-model');
    const soundSelect = document.getElementById('piano-sound');
    const electric = electricVoices[sound];

    const voice = (electric ?? physicalVoices)[next];
    const hybrid = next === 'dwg-hybrid';
    const bridge = hybrid && bridgeMode === 'passive' ? 'parallel' : bridgeMode;
    if (audioReady && !wasmSetStringModel(next, JSON.stringify(voice?.overrides || {}), sound, bridge)) {
        select.value = stringModel;
        soundSelect.value = pianoSound;
        updateStatus('Error: Could not select the requested piano.');
        return false;
    }
    const bridgeSelect = document.getElementById('bridge-mode');
    bridgeSelect.querySelector('[value="passive"]').disabled = hybrid;
    bridgeSelect.value = bridgeMode = bridge;
    if (!electric) acousticModel = next;
    stringModel = next;
    pianoSound = sound;
    select.value = next;
    soundSelect.value = sound;
    for (const option of select.options) {
        option.disabled = !available(option.value,sound,studyEnabled,hybridSounds);
        if (option.value === 'dwg-hybrid') option.hidden = option.disabled;
    }
    select.querySelector('[value="dwg"]').textContent = harpsichord(sound) ? 'Resonator Hybrid · Combined' : 'DWG';
    document.getElementById('dynamics').hidden = harpsichord(sound);
    for (const id of ['sustain-pedal','damper-toggle','sustain-level']) {
        document.getElementById(id).disabled = harpsichord(sound) || sound === 'pianet';
    }
    const compact = !voice;
    const maxPartials = partialLimit(sound);
    if (compact) syncPartials(maxPartials);
    document.getElementById('tone-heading').textContent =
        select.selectedOptions[0].textContent + ' · ' + soundSelect.selectedOptions[0].textContent;
    document.getElementById('compact-controls').hidden = !compact;
    document.getElementById('compact-partial-panel').hidden = !compact;
    document.getElementById('physical-controls').hidden = compact || !!electric;
    document.getElementById('physical-parameters').hidden = compact || (!!electric && sound !== 'rhodes');
    document.querySelector('#physical-parameters summary').textContent =
        hybrid ? 'Resonance settings' : electric ? 'Rhodes settings' : 'String and hammer settings';
    document.getElementById('voice-controls').hidden = compact;
    if (voice && voice !== shownVoice) showPhysicalParameters(voice);
    if (voice && !electric) {
        const parallel = bridgeMode === 'parallel';
        if (parallel) setCouplingMode(voice.coupling);
        for (const id of ['coupling-mode', 'unison_crossfeed', 'bridge_coupling', 'coupling_amount', 'resonance_gain']) {
            const control = document.getElementById(id);
            if (control) control.disabled = !parallel || (hybrid && id === 'coupling-mode');
        }
    }
    updateModelView();
    dynamics.sync();
    if (!audioReady) return true;
    if (compact) {
        for (const [name, value] of Object.entries(compactValues)) {
            if (name.startsWith('partial') && Number(name.slice(7)) > maxPartials) continue;
            pushCompactParameter(name, value);
        }
    } else {
        for (const [name, value] of Object.entries(voice.live)) {
            wasmSetPhysicalParameter(name, value);
        }
    }
    pushSustainToEngine();
    return true;
}

function pushCompactParameter(name, value) {
    if (audioReady && !physicalVoices[stringModel] && !wasmSetCompactParameter(name, value)) {
        updateStatus('Error: Could not set ' + name);
    }
}

const compactValues = {};
let syncPartials;

function syncKeyVisual(note) {
    const key = document.querySelector(`[data-note="${note}"]`);
    if (!key) return;

    const isLatched = latchedNotes.has(note);
    const isDown = heldNotes.has(note) || isLatched;
    key.classList.toggle('active', isDown);
    key.classList.toggle('latched', isLatched);
}

function clamp01(x) {
    if (x <= 0) return 0;
    if (x >= 1) return 1;
    return x;
}

function normalizedVelocityFromPointerY(clientY, keyElement) {
    if (!keyElement) {
        return clamp01(keyboardSettings.velocity / 127);
    }
    const rect = keyElement.getBoundingClientRect();
    if (!rect || rect.height <= 0) {
        return clamp01(keyboardSettings.velocity / 127);
    }
    const y = clientY - rect.top;
    return clamp01(y / rect.height);
}

function midiVelocityFromNormalized(normalized) {
    const floor = clamp01(velocityCurve.floor);
    const raw = clamp01(normalized);
    if (raw <= floor) {
        return 0;
    }

    const scaled = clamp01((raw - floor) / (1 - floor));
    let shaped = scaled;
    if (velocityCurve.mode === 'power') {
        shaped = Math.pow(scaled, velocityCurve.exponent);
    }

    const v = Math.round(clamp01(shaped) * 127);
    if (v < 0) return 0;
    if (v > 127) return 127;
    return v;
}

function sendKeyDownToWasm(note, midiVelocity) {
    const v = Math.max(0, Math.min(127, midiVelocity | 0));
    if (v <= 0) {
        if (typeof wasmKeyDown !== 'undefined') {
            wasmKeyDown(note);
            return;
        }
        return;
    }
    if (typeof wasmNoteOn !== 'undefined') {
        wasmNoteOn(note, v);
    }
}

function updateSliderFill(slider, value) {
    const min = Number(slider.min) || 0;
    const max = Number(slider.max) || 100;
    const pct = `${((value - min) / (max - min)) * 100}%`;
    slider.style.background = `linear-gradient(90deg, rgba(222, 189, 126, 0.9) 0%, rgba(222, 189, 126, 0.42) ${pct}, rgba(31, 34, 41, 0.85) ${pct}, rgba(31, 34, 41, 0.85) 100%)`;
}

// Keep units and normalization next to each control definition.
function slider(group, id, label, min, max, step, value, format, onInput) {
    const row = document.createElement('div');
    row.className = 'parameter-control';
    const heading = document.createElement('div');
    heading.className = 'parameter-heading';
    const caption = document.createElement('label');
    caption.htmlFor = id;
    caption.textContent = label;
    const output = document.createElement('output');
    output.id = id + '-value';
    output.setAttribute('for', id);
    const input = document.createElement('input');
    Object.assign(input, { id, type: 'range', className: 'control-slider', min, max, step, value });
    heading.append(caption, output);
    row.append(heading, input);
    document.getElementById(group).append(row);

    function display(v) {
        input.value = v;
        output.value = format(v);
        updateSliderFill(input, v);
    }
    input.addEventListener('input', () => {
        display(input.valueAsNumber);
        if (onInput) onInput(input.valueAsNumber);
    });
    display(value);
    return { input, display };
}

function setupParameters() {
    const percent = v => Math.round(v * 100) + '%';
    const partialControls = [];
    function compact(name, label, min, max, step, value, format, group = 'compact-controls') {
        compactValues[name] = value;
        return slider(group, 'compact-' + name, label, min, max, step, value, format, v => {
            compactValues[name] = v;
            pushCompactParameter(name, v);
            if (name === 'partials') {
                partialControls.forEach((control, index) => control.input.disabled = index >= v);
                updateModelView();
            }
        });
    }
    compact('tuning', 'Tuning', -100, 100, 1, 0, v => v + ' ct');
    const partialCount = compact('partials', 'Partials', 1, 12, 1, 12, String);
    compact('brightness', 'Brightness', -12, 12, 0.1, 0, v => v + ' dB/oct');
    compact('noise', 'Diffuse noise', 0, 2, 0.01, 1, percent);
    compact('onset', 'Low attack noise', 0, 2, 0.01, 1, percent);
    // Rebuild the diffuse buffer only when the seed edit is committed.
    compactValues.seed = 1;
    const seed = slider('compact-controls', 'compact-seed', 'Noise seed', 0, 255, 1, 1, String);
    seed.input.addEventListener('change', () => {
        compactValues.seed = seed.input.valueAsNumber;
        pushCompactParameter('seed', compactValues.seed);
    });
    compact('decay', 'Decay', 0.5, 2, 0.01, 1, v => v.toFixed(2) + '×');
    compact('release', 'Release', 20, 2000, 10, 220, v => v + ' ms');
    for (let i = 1; i <= 24; i++) {
        partialControls.push(compact('partial' + i, 'Partial ' + i, 0, 2, 0.01, 1, percent, 'partial-controls'));
    }

    const counts = { 12: 12, 24: 24 };
    syncPartials = max => {
        counts[partialCount.input.max] = compactValues.partials;
        partialCount.input.max = max;
        compactValues.partials = counts[max];
        partialCount.display(counts[max]);
        partialControls.forEach(({ input }, i) => {
            input.parentElement.hidden = i >= max;
            input.disabled = i >= counts[max];
        });
    };

    const curve = document.getElementById('velocity-curve');
    curve.addEventListener('change', () => setVelocityCurve({ mode: curve.value }));
    const exp = slider('velocity-controls', 'velocity-exponent', 'Exponent', 0.1, 4, 0.1, velocityCurve.exponent,
        v => String(v), v => setVelocityCurve({ exponent: v }));
    const floor = slider('velocity-controls', 'velocity-floor', 'Silent zone', 0, 0.99, 0.01, velocityCurve.floor,
        percent, v => setVelocityCurve({ floor: v }));
    slider('keyboard-velocity-setting', 'keyboard-velocity', 'Computer-key velocity', 1, 127, 1,
        keyboardSettings.velocity, String, v => saveKeyboardSetting('velocity', v));
    syncVelocityControls = () => {
        curve.value = velocityCurve.mode;
        exp.input.disabled = velocityCurve.mode !== 'power';
        exp.display(velocityCurve.exponent);
        floor.display(velocityCurve.floor);
    };
    syncVelocityControls();
}

function releaseAll() {
    demo?.stop();
    pressedInputs.clear();
    latchedNotes.clear();
    for (const note of heldNotes) {
        handleNoteOff(note);
        syncKeyVisual(note);
    }
}

// Read the fitted values from the embedded preset. Formatting affects the
// output label only. Untouched fields never pass through a slider on rebuild.
function showPhysicalParameters(voice) {
    shownVoice = voice;
    document.getElementById('voice-controls').replaceChildren();
    function live(name, label, min, max, step, format) {
        slider('voice-controls', name, label, min, max, step, voice.live[name], format, value => {
            voice.live[name] = value;
            if (audioReady) wasmSetPhysicalParameter(name, value);
        });
    }
    live('voice_gain', 'Voice gain', 0.01, 5, 0.01, v => v.toFixed(2) + '×');
    const rhodes = pianoSound === 'rhodes';
    const hybrid = stringModel === 'dwg-hybrid';
    if (!electricVoices[pianoSound] && !hybrid) live('hammer_stiffness_scale', 'Hammer hardness', 0.6, 1.8, 0.01, v => Math.round(v * 100) + '%');
    live('brightness', 'Brightness', -12, 12, 0.1, v => v.toFixed(1) + ' dB');

    if (electricVoices[pianoSound] && !rhodes) return;

    const hammer = [
        ['hammer_exponent_scale', 'Hammer exponent', 0.8, 1.2],
        ['hammer_damping_scale', 'Hammer damping', 0.6, 1.8],
        ['hammer_initial_velocity_scale', 'Hammer velocity', 0.7, 1.4],
        ['hammer_contact_time_scale', 'Contact time', 0.7, 1.6],
    ];
    const resonance = ['resonance_gain', 'Resonance gain', 0, 0.00037];
    const fields = hybrid ? [resonance] : rhodes ? [
        ['tine_attack', 'Attack time', 0.25, 3, '×', 0.01],
        ['tine_decay', 'Tine decay', 0.25, 3, '×', 0.01],
        ['tine_release', 'Release time', 0.25, 3, '×', 0.01],
        ['bark_db', 'Hard-strike bark', -12, 12, ' dB', 0.1],
    ] : [
        ...hammer,
        ['unison_detune_scale', 'Unison detune', 0, 2],
        ['unison_crossfeed', 'Unison crossfeed', 0, 0.02],
        ['bridge_coupling', 'Bridge coupling', 0, 0.1],
        ['coupling_amount', 'Coupling amount', 0, 1],
        resonance,
        ['attack_noise_level', 'Attack noise', 0, 0.5],
        ['attack_noise_duration_ms', 'Noise length', 0.1, 20, ' ms'],
        ['attack_noise_color', 'Noise color', -12, 0, ' dB/oct']
    ];
    if (stringModel === 'dwg') {
        if (rhodes) fields.push(['hammer_stiffness_scale', 'Hammer hardness', 0.6, 1.8], ...hammer);
        fields.push(['high_freq_damping', 'Treble damping', 0, 0.99]);
    } else if (rhodes) {
        fields.push(
            ['bark_curve', 'Bark curve', 0, 1, '', 0.01],
            ['tine_treble_loss', 'Treble damping', 0.25, 3, '×', 0.01],
            ['modal_modes', 'Modes', 24, 144]
        );
    } else if (!hybrid) {
        fields.push(
            ['modal_modes', 'Modes', 24, 144],
            ['modal_gain_exponent', 'Gain exponent', 0.4, 3.2],
            ['modal_excitation', 'Excitation', 0.2, 4],
            ['modal_undamped_loss', 'Undamped loss', 0.4, 2.4],
            ['modal_damped_loss', 'Damped loss', 0.4, 3.2]
        );
    }

    document.getElementById('synthesis-controls').replaceChildren();
    for (const [name, label, min, max, unit = '', step = 'any'] of fields) {
        const read = () => voice.overrides[name] ?? voice.defaults[name];
        const control = slider('synthesis-controls', name, label, min, max,
            name === 'modal_modes' ? 24 : step, read(), v => Number(v.toFixed(6)) + unit);
        // Recreate the physical model only once when the edit is committed.
        control.input.addEventListener('change', () => {
            const previous = voice.overrides;
            voice.overrides = { ...previous, [name]: control.input.valueAsNumber };
            releaseAll();
            if (!setStringModel(stringModel)) {
                voice.overrides = previous;
                control.display(read());
            }
        });
    }
}

function attachKeyboardListeners() {
    const keys = document.querySelectorAll('.key');
    const sustainButton = document.getElementById('sustain-pedal');
    const sustainState = document.getElementById('sustain-state');
    const damperButton = document.getElementById('damper-toggle');
    const sustainLevelSlider = document.getElementById('sustain-level');
    const sustainLevelValue = document.getElementById('sustain-level-value');
    const couplingModeSelect = document.getElementById('coupling-mode');
    const stringModelSelect = document.getElementById('string-model');
    const soundSelect = document.getElementById('piano-sound');
    const masterVolumeSlider = document.getElementById('master-volume');
    const masterVolumeValue = document.getElementById('master-volume-value');
    const limiterButton = document.getElementById('limiter-toggle');
    const reverbButton = document.getElementById('reverb-toggle');
    const reverbAmountSlider = document.getElementById('reverb-amount');
    const reverbRoomSizeSlider = document.getElementById('reverb-room-size');

    function syncPedalUI() {
        const down = sustainPedalDown || demoPedalDown;
        sustainButton.classList.toggle('active', down);
        sustainButton.setAttribute('aria-pressed', String(down));
        sustainState.textContent = down ? 'ON' : 'OFF';

        damperButton.classList.toggle('active', damperEngaged);
        damperButton.setAttribute('aria-pressed', String(damperEngaged));
        damperButton.textContent = damperEngaged ? 'ON' : 'OFF';
    }

    function syncOutputUI() {
        limiterButton.classList.toggle('active', limiterEnabled);
        limiterButton.setAttribute('aria-pressed', String(limiterEnabled));
        limiterButton.textContent = limiterEnabled ? 'ON' : 'OFF';

        reverbButton.classList.toggle('active', reverbEnabled);
        reverbButton.setAttribute('aria-pressed', String(reverbEnabled));
        reverbButton.textContent = reverbEnabled ? 'ON' : 'OFF';
        reverbAmountSlider.disabled = !reverbEnabled;
        reverbRoomSizeSlider.disabled = !reverbEnabled;
        updateModelView();
    }

    function setSustainState(down) {
        sustainPedalDown = down;
        syncPedalUI();
        handleSustain(down);
    }

    function setDamperState(on) {
        damperEngaged = on;
        syncPedalUI();
        pushSustainToEngine();
    }

    // A slider at 0 parses to numeric zero, so fall back only when the value is
    // not a number at all; `|| 50` would silently turn 0% into 50%.
    function parseSustainLevel(value) {
        const parsed = parseInt(value, 10);
        return Number.isNaN(parsed) ? 50 : parsed;
    }

    sustainLevel = parseSustainLevel(sustainLevelSlider.value);
    sustainLevelValue.textContent = `${sustainLevel}%`;
    updateSliderFill(sustainLevelSlider, sustainLevel);
    masterVolume = parseSustainLevel(masterVolumeSlider.value);
    masterVolumeValue.textContent = `${masterVolume}%`;
    updateSliderFill(masterVolumeSlider, masterVolume);

    function bindReverbSlider(slider, setValue) {
        const output = document.getElementById(`${slider.id}-value`);
        function sync() {
            const value = slider.valueAsNumber;
            setValue(value);
            output.textContent = `${value}%`;
            updateSliderFill(slider, value);
        }
        sync();
        slider.addEventListener('input', () => {
            sync();
            pushOutputToEngine();
        });
    }

    bindReverbSlider(reverbAmountSlider, value => { reverbAmount = value; });
    bindReverbSlider(reverbRoomSizeSlider, value => { reverbRoomSize = value; });
    setupParameters();
    dynamics = createDynamics(slider, () => audioReady, () => pianoSound,
        (...args) => wasmSetDynamics(...args), note => wasmDynamicsCurve(note));
    syncPedalUI();
    syncOutputUI();
    setStringModel(stringModel, pianoSound);
    stringModelSelect.disabled = soundSelect.disabled = false;

    function press(input, note, velocity, preview = true) {
        pressedInputs.set(input, note);
        handleNoteOn(note, velocity);
        if (preview && velocity > 0) dynamics.preview(note, velocity);
        syncKeyVisual(note);
    }

    function release(input) {
        const note = pressedInputs.get(input);
        if (note === undefined) return;
        pressedInputs.delete(input);
        if (!latchedNotes.has(note) && !Array.from(pressedInputs.values()).includes(note)) {
            handleNoteOff(note);
        }
        syncKeyVisual(note);
    }

    demo = createDemo({
        button: document.getElementById('demo'),
        startAudio: initAudio,
        press: (input, note, velocity) => press(input, note, velocity, false),
        release, status: updateStatus,
        pedal(down) {
            demoPedalDown = down;
            syncPedalUI();
            pushSustainToEngine();
        }
    });
    document.getElementById('demo').disabled = false;

    keys.forEach(key => {
        const note = Number(key.dataset.note);
        key.addEventListener('contextmenu', event => event.preventDefault());
        key.addEventListener('pointerdown', event => {
            if (event.button !== 0 && event.button !== 2) return;
            event.preventDefault();
            key.setPointerCapture(event.pointerId);
            if (latchedNotes.has(note)) {
                latchedNotes.delete(note);
            } else if (event.button === 2) {
                latchedNotes.add(note);
            }
            const velocity = midiVelocityFromNormalized(normalizedVelocityFromPointerY(event.clientY, key));
            press(event.pointerId, note, velocity);
        });
        for (const type of ['pointerup', 'pointercancel', 'lostpointercapture']) {
            key.addEventListener(type, event => release(event.pointerId));
        }
    });

    window.addEventListener('blur', () => {
        releaseAll();
        setSustainState(false);
    });

    sustainButton.addEventListener('click', () => {
        setSustainState(!sustainPedalDown);
    });

    damperButton.addEventListener('click', () => {
        setDamperState(!damperEngaged);
    });

    sustainLevelSlider.addEventListener('input', (event) => {
        sustainLevel = parseSustainLevel(event.target.value);
        sustainLevelValue.textContent = `${sustainLevel}%`;
        updateSliderFill(sustainLevelSlider, sustainLevel);
        pushSustainToEngine();
    });

    masterVolumeSlider.addEventListener('input', (event) => {
        masterVolume = parseSustainLevel(event.target.value);
        masterVolumeValue.textContent = `${masterVolume}%`;
        updateSliderFill(masterVolumeSlider, masterVolume);
        pushOutputToEngine();
    });

    limiterButton.addEventListener('click', () => {
        limiterEnabled = !limiterEnabled;
        syncOutputUI();
        pushOutputToEngine();
    });

    reverbButton.addEventListener('click', () => {
        reverbEnabled = !reverbEnabled;
        syncOutputUI();
        pushOutputToEngine();
    });

    const bridgeSelect = document.getElementById('bridge-mode');
    bridgeSelect.value = bridgeMode;
    bridgeSelect.addEventListener('change', () => {
        const previous = bridgeMode;
        bridgeMode = bridgeSelect.value;
        releaseAll();
        if (!setStringModel(stringModel)) {
            bridgeSelect.value = bridgeMode = previous;
        }
    });
    couplingModeSelect.addEventListener('change', () => setCouplingMode(couplingModeSelect.value));
    let selection = 0;
    async function changeVoice(event) {
        const version = ++selection;
        cancelStudy();
        const sound = soundSelect.value;
        const restore = event.target === soundSelect && electricVoices[pianoSound] && !electricVoices[sound];
        const enteringHarp = event.target === soundSelect && harpsichord(sound) && !harpsichord(pianoSound);
        const requested = enteringHarp ? 'dwg' : restore ? acousticModel : stringModelSelect.value;
        const model = available(requested,sound,studyEnabled,hybridSounds) ? requested : 'modal';
        stringModelSelect.value = model;
        const title = soundSelect.selectedOptions[0].textContent;
        updateStatus('Loading ' + title + '…');
        try {
            if (studyBank(model,sound)) {
                const data = await prepareStudy(model,sound,(n,total) =>
                    updateStatus('Preparing ' + title + ' · ' + n + '/' + total));
                if (version !== selection) return;
                if (!wasmInstallStudy(data)) throw Error('Could not install fitted bank');
            } else {
                await banks.load(model, sound);
            }
            if (version !== selection) return;
            releaseAll();
            if (setStringModel(model, sound)) updateStatus('Ready to play');
        } catch (error) {
            if (version !== selection) return;
            stringModelSelect.value = stringModel;
            soundSelect.value = pianoSound;
            updateStatus('Error: Could not load ' + title + '. Select it again to retry.');
            console.error(error);
        }
    }
    stringModelSelect.addEventListener('change', changeVoice);
    soundSelect.addEventListener('change', changeVoice);

    const viewButtons = document.querySelectorAll('[data-view]');
    function showView(id) {
        for (const button of viewButtons) {
            const active = button.dataset.view === id;
            button.classList.toggle('active', active);
            button.setAttribute('aria-pressed', String(active));
            document.getElementById(button.dataset.view).hidden = !active;
        }
    }
    viewButtons.forEach(button => button.addEventListener('click', () => showView(button.dataset.view)));
    showView('spectrum');

    const shell = document.querySelector('.instrument-shell');
    const octaveButtons = document.querySelectorAll('[data-octave]');
    const lowerButton = document.querySelector('[data-octave="3"]');
    const lowerKeys = Array.from(keys).filter(key => Number(key.dataset.note) < 60);
    let lowerShown;
    let roomForLower = false;

    const noteNames = ['C', 'C♯', 'D', 'D♯', 'E', 'F', 'F♯', 'G', 'G♯', 'A', 'A♯', 'B'];
    function showKeyLabels() {
        for (const key of keys) {
            const note = Number(key.dataset.note);
            let text = '';
            if (keyboardSettings.labels === 'keys') {
                text = computerKeys[note - keyboardRoot] || '';
            } else if (keyboardSettings.labels === 'notes') {
                // Number each C only. The narrow keys have no room for more.
                text = noteNames[note % 12] + (note % 12 ? '' : note / 12 - 1);
            }
            key.querySelector('.key-label').textContent = text;
        }
    }

    function chooseOctave(octave) {
        keyboardRoot = (octave + 1) * 12;
        showKeyLabels();
        for (const button of octaveButtons) {
            const active = Number(button.dataset.octave) === octave;
            button.classList.toggle('active', active);
            button.setAttribute('aria-pressed', String(active));
        }
        // On narrow screens, bring the chosen octave to the left edge.
        const keyboard = document.getElementById('piano-keyboard');
        const [first, count] = lowerShown ? [3, 3] : [4, 2];
        keyboard.scrollLeft = keyboard.scrollWidth * (octave - first) / count;
    }

    function selectOctave(octave) {
        saveKeyboardSetting('octave', octave);
        chooseOctave(octave);
    }
    octaveButtons.forEach(button => button.addEventListener('click', () => {
        selectOctave(Number(button.dataset.octave));
    }));

    function applyRange() {
        const { range, octave } = keyboardSettings;
        const show = range === '3' || (range === 'auto' && roomForLower);
        // Extend the case only when the extra octave fits at full key size.
        shell.classList.toggle('wide', show && roomForLower);
        if (show === lowerShown) return;
        lowerShown = show;
        demo.setWide(show);
        shell.classList.toggle('low-octave', show);
        shell.setAttribute('aria-label', show ? 'Piano keyboard C3 through B5' : 'Piano keyboard C4 through B5');
        lowerButton.disabled = !show;
        for (const key of lowerKeys) key.hidden = !show;
        if (!show) {
            for (const [input, note] of pressedInputs) {
                if (note < 60) release(input);
            }
            for (const note of latchedNotes) {
                if (note >= 60) continue;
                latchedNotes.delete(note);
                handleNoteOff(note);
                syncKeyVisual(note);
            }
        }
        // Keep a saved C3 for when its keys return.
        chooseOctave(octave === 3 && !show ? 4 : octave);
    }
    applyRange();
    // Keep the 990 px playing surface and add half its width for C3–B3.
    new ResizeObserver(([entry]) => {
        roomForLower = entry.contentRect.width >= 1575;
        applyRange();
    }).observe(document.body);

    const rangeSelect = document.getElementById('keyboard-range');
    rangeSelect.value = keyboardSettings.range;
    rangeSelect.addEventListener('change', () => {
        saveKeyboardSetting('range', rangeSelect.value);
        applyRange();
    });
    const labelSelect = document.getElementById('key-labels');
    labelSelect.value = keyboardSettings.labels;
    labelSelect.addEventListener('change', () => {
        saveKeyboardSetting('labels', labelSelect.value);
        showKeyLabels();
    });

    document.addEventListener('keydown', event => {
        if (event.repeat || event.ctrlKey || event.metaKey || event.altKey) return;
        if (event.code === 'Space') {
            if (sustainButton.disabled) return;
            if (event.target.closest?.('button:focus-visible, summary:focus-visible, select:focus-visible')) return;
            event.preventDefault();
            setSustainState(!sustainPedalDown);
            return;
        }
        const key = event.key.toUpperCase();
        if (key === '3' && !lowerButton.disabled) {
            selectOctave(3);
            return;
        }
        if (key === 'Z' || key === 'X') {
            selectOctave(key === 'Z' ? 4 : 5);
            return;
        }
        const index = computerKeys.indexOf(key);
        if (index >= 0 && keyboardRoot + index <= 83) {
            event.preventDefault();
            press(key, keyboardRoot + index, keyboardSettings.velocity);
        }
    });
    document.addEventListener('keyup', event => release(event.key.toUpperCase()));
}

// Pushes the current pedal state to the engine. The slider is the pedal's
// travel depth, so it only takes effect while the pedal is engaged.
function pushSustainToEngine() {
    if (!audioReady) return;

    const amount = damperEngaged && !demoPedalDown
        ? (sustainPedalDown ? sustainLevel / 100 : 0)
        : 1;
    if (typeof wasmSetSustainAmount !== 'undefined') {
        wasmSetSustainAmount(amount);
    } else if (typeof wasmSetSustain !== 'undefined') {
        wasmSetSustain(amount > 0);
    }
}

function pushOutputToEngine() {
    if (!audioReady) return;

    if (typeof wasmSetMasterGain !== 'undefined') {
        wasmSetMasterGain(masterVolume / 100);
    }
    if (typeof wasmSetLimiterEnabled !== 'undefined') {
        wasmSetLimiterEnabled(limiterEnabled);
    }
    if (typeof wasmSetReverbEnabled !== 'undefined') {
        wasmSetReverbEnabled(reverbEnabled);
    }
    if (typeof wasmSetReverbAmount !== 'undefined') {
        wasmSetReverbAmount(reverbAmount / 100);
    }
    if (typeof wasmSetReverbRoomSize !== 'undefined') {
        wasmSetReverbRoomSize(reverbRoomSize / 100);
    }
}

async function initAudio() {
    if (audioReady) return;
    if (initAudioPromise) return initAudioPromise;

    initAudioPromise = (async () => {
        audioContext = new (window.AudioContext || window.webkitAudioContext)();

        // Initialize WASM with sample rate.
        wasmInit(audioContext.sampleRate);
        wasmMemoryBuffer = wasmMemory ? wasmMemory.buffer : null;
        if (!wasmMemoryBuffer) {
            throw new Error('WASM memory buffer unavailable');
        }

        // Match algo-dsp's main-thread rendering model so WASM exports are in scope.
        const bufferSize = audioContext.sampleRate > 64000 ? 2 * SCRIPT_BUFFER_SIZE : SCRIPT_BUFFER_SIZE;
        outputNode = audioContext.createScriptProcessor(bufferSize, 0, 2);
        outputNode.onaudioprocess = (event) => {
            const outputBuffer = event.outputBuffer;
            const left = outputBuffer.getChannelData(0);
            const hasStereo = outputBuffer.numberOfChannels > 1;
            const right = hasStereo ? outputBuffer.getChannelData(1) : null;

            try {
                if (!audioReady || typeof wasmProcessBlock === 'undefined' || !wasmMemory) {
                    left.fill(0);
                    if (right) right.fill(0);
                    return;
                }

                // Refresh in case WASM memory has grown.
                wasmMemoryBuffer = wasmMemory.buffer;
                if (!wasmMemoryBuffer) {
                    left.fill(0);
                    if (right) right.fill(0);
                    return;
                }

                let offset = 0;
                while (offset < left.length) {
                    const frames = Math.min(RENDER_CHUNK_FRAMES, left.length - offset);
                    demo?.advance(frames, audioContext.sampleRate);
                    const bufferPtr = wasmProcessBlock(frames);

                    if (bufferPtr === 0) {
                        left.fill(0, offset);
                        if (right) right.fill(0, offset);
                        break;
                    }

                    // Go may grow WASM memory while rendering, which detaches
                    // the ArrayBuffer captured before wasmProcessBlock.
                    wasmMemoryBuffer = wasmMemory.buffer;
                    const interleaved = new Float32Array(
                        wasmMemoryBuffer,
                        bufferPtr,
                        frames * 2
                    );

                    for (let i = 0; i < frames; i++) {
                        left[offset + i] = interleaved[i * 2];
                        if (right) right[offset + i] = interleaved[i * 2 + 1];
                    }

                    offset += frames;
                }
            } catch (error) {
                console.error('Audio render error:', error);
                left.fill(0);
                if (right) right.fill(0);
            }
        };

        outputNode.connect(audioContext.destination);
        audioReady = true;
        if (!setStringModel(stringModel)) {
            throw new Error("Could not load the selected piano");
        }
        pushOutputToEngine();
        await audioContext.resume();
        updateStatus(`Ready! Sample rate: ${audioContext.sampleRate} Hz`);
    })();

    try {
        await initAudioPromise;
    } catch (error) {
        audioReady = false;
        wasmMemoryBuffer = null;
        if (outputNode) {
            outputNode.disconnect();
            outputNode = null;
        }
        console.error('Failed to initialize audio:', error);
        updateStatus('Error initializing audio: ' + error.message);
        throw error;
    } finally {
        initAudioPromise = null;
    }
}

function handleNoteOn(note, midiVelocity) {
    if (heldNotes.has(note)) {
        return;
    }
    heldNotes.add(note);

    if (!audioReady) {
        // The WASM engine is initialized synchronously before resume() waits.
        // Queue the strike now so a quick first tap still reaches the engine.
        initAudio().catch(() => heldNotes.delete(note));
        if (!audioReady) return;
    }
    sendKeyDownToWasm(note, midiVelocity);
    showSpectrum?.(outputNode);
}

function handleNoteOff(note) {
    if (!heldNotes.has(note)) {
        return;
    }
    heldNotes.delete(note);
    if (!audioReady) return;

    // The engine owns the release: the string keeps ringing exactly as long as
    // the current damper setting allows.
    if (typeof wasmNoteOff !== 'undefined') {
        wasmNoteOff(note);
    }
}

function handleSustain(down) {
    sustainPedalDown = down;
    pushSustainToEngine();
}

// Initialize on load
window.addEventListener('load', init);
