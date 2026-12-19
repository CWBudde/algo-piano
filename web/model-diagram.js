// Simplified signal flow of the selected voice. Each column is one step of
// the chain, and two boxes in a column run in parallel. Keep the text in step
// with cmd/piano-wasm, internal/compact, internal/measured and piano/fitted.go.

const output = state => ({
    title: 'Output',
    chain: [
        { text: 'Reverb', off: !state.reverb },
        { text: 'Volume' },
        { text: 'Limiter', off: !state.limiter }
    ]
});
const tone = { title: 'Tone', detail: 'Voice gain and brightness shelf at 2 kHz' };

function bridge({ rhodes, bridge, coupling, resonance }) {
    if (!rhodes && bridge === 'passive') {
        return {
            exchange: true,
            boxes: [{ title: 'Soundboard', detail: 'One shared board trades energy with all strings' }]
        };
    }
    if (!rhodes && bridge === 'uncoupled') {
        return { boxes: [{ title: 'Sum', detail: 'Adds the keys without any exchange between them' }] };
    }
    return {
        boxes: [
            rhodes
                ? { title: 'Coupling', detail: 'Weak fixed links between the keys' }
                : {
                    title: 'Bridge',
                    detail: coupling === 'off'
                        ? 'Adds the keys without interval coupling'
                        : `${coupling === 'physical' ? 'Physical' : 'Static'} interval coupling feeds back`
                },
            { title: 'Sympathetic ring', detail: `Open ${rhodes ? 'tines' : 'strings'} answer other keys`, off: !resonance }
        ]
    };
}

export function modelStages(state) {
    const { model, rhodes, mkII, wurlitzer, modes, partials } = state;
    const step = (title, detail) => ({ boxes: [{ title, detail }] });
    const end = { boxes: [output(state)] };
    if (mkII && model === 'dwg-hybrid') {
        return [
            step('Strike', 'Velocity sets the level of one fitted strike per key'),
            step('Resonator Hybrid', 'Spectral feedback and 32 corrective modes with refined sustain'),
            step('Damper', 'Fades released keys unless the pedal holds them'),
            { boxes: [tone] }, end
        ];
    }
    if (model === 'dwg-hybrid') {
        return [
            step('Strike', 'Velocity blends three measured layers with a 128 ms attack residual'),
            step('Resonator Hybrid', 'Streaming spectral feedback and 32 corrective modes per layer'),
            bridge(state), { boxes: [tone] }, end
        ];
    }
    if (state.study && model !== 'compact') {
        const voice = model === 'modal'
            ? (state.harp ? step('Dual decay', 'Weighted modes with a phase-coherent pluck') : step('Modes', 'Measured partials with individual decay'))
            : (state.harp ? step('Resonator Hybrid', 'Filtered delay loop and 32 corrective modes') : step('DWG', 'Three feedback strings with fitted excitation'));
        return [
            step(state.harp ? 'Pluck' : 'Strike', state.harp ? 'Fixed touch for each key' : 'Velocity blends fitted strike layers'),
            voice,
            step('Release', state.harp ? 'Jack and damper at key-up' : 'Fitted voice with key damping'),
            { boxes: [tone] }, end
        ];
    }
    if (model === 'compact') {
        return [
            state.harp ? step('Pluck', 'Fixed touch for each key') : step('Strike', 'Velocity blends two of three fitted strikes'),
            {
                boxes: [
                    { title: 'Partials', detail: `${partials} of ${state.maxPartials ?? (wurlitzer ? 24 : 12)} oscillators with fitted envelopes` },
                    { title: 'Diffuse noise', detail: 'Seeded noise in fitted bands' }
                ]
            },
            state.harp ? step('Release', 'Jack and damper at key-up') : step('Damper', 'Fades released keys unless the pedal holds them'),
            end
        ];
    }
    if (mkII && model === 'modal') {
        return [
            step('Strike', 'Velocity sets the level of one strike per key'),
            step('Tine modes', '144 modes per measured key, with F4–C♯6 interpolated'),
            step('Envelope', 'Attack rise, then release when the key and pedal are up'),
            { boxes: [tone] }, end
        ];
    }
    if ((rhodes || wurlitzer) && model === 'modal') {
        return [
            step('Strike', wurlitzer ? 'Velocity blends adjacent layers from four dynamics' : 'Velocity blends three recorded dynamics, with bark'),
            wurlitzer ? step('Reed modes', 'Up to 144 damped modes per layer') : step('Tine modes', `${modes} of 144 measured damped modes`),
            step('Envelope', 'Attack rise, then release when the key and pedal are up'),
            { boxes: [tone] },
            end
        ];
    }
    return [
        rhodes
            ? step('Hammer', 'Contact pulse shaped by three measured strike layers')
            : step('Hammer', 'Felt contact pulse. Harder strikes are shorter and brighter'),
        model === 'dwg'
            ? step(rhodes ? 'Tine waveguides' : 'String waveguides',
                'Three delay loops per key with dispersion, loss and damper')
            : step('String modes', `${modes} of 144 measured damped modes per key, with damper`),
        bridge(state),
        { boxes: [tone] },
        end
    ];
}

export function renderModel(element, heading, state) {
    const create = (tag, className, text = '') => {
        const node = document.createElement(tag);
        node.className = className;
        node.textContent = text;
        return node;
    };
    const flow = create('ol', 'model-flow');
    modelStages(state).forEach(({ boxes, exchange }, index) => {
        const stage = create('li', 'model-stage');
        if (index) {
            const arrow = create('span', 'model-arrow', exchange ? '⇄' : '→');
            arrow.setAttribute('aria-hidden', 'true');
            stage.append(arrow);
        }
        const column = create('div', 'model-column');
        for (const { title, detail, chain, off } of boxes) {
            const box = create('div', 'model-box');
            box.classList.toggle('off', Boolean(off));
            box.append(create('strong', '', off ? title + ' · off' : title));
            if (detail) box.append(create('span', 'model-detail', detail));
            for (const part of chain || []) {
                const row = create('span', 'model-detail', part.off ? part.text + ' · off' : part.text);
                row.classList.toggle('off', Boolean(part.off));
                box.append(row);
            }
            column.append(box);
        }
        stage.append(column);
        flow.append(stage);
    });
    element.replaceChildren(create('h2', 'model-heading', heading), flow);
}
