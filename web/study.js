import { supportsModel } from './banks.js?v=3';

export const publicHybrids = ['steinway', 'yamaha-c3', 'salamander', 'kawai-grand', 'meta-upright', 'rhodes-mk2'];

const names = {
    cp80: 'Yamaha CP80',
    pianet: 'Hohner Pianet T',
    'harpsi-french': 'French',
    'harpsi-english-normal': 'English Normal',
    'harpsi-english-lute': 'English Lute',
    'harpsi-italian-stop1': 'Italian Stop 1',
    'harpsi-unk': '61 keys'
};
export const harpsichord = sound => sound.startsWith('harpsi-');
export const studyBank = (model,sound) => Object.hasOwn(names,sound) || (sound === 'wurlitzer' && model === 'dwg' && globalThis.pianoStudyWurlitzer === true);
export function partialLimit(sound) {
    return harpsichord(sound) || sound === 'pianet' || sound === 'wurlitzer' ? 24 : 12;
}
export function available(model,sound,enabled,hybridSounds = []) {
    if (model === 'dwg-hybrid') return enabled && hybridSounds.includes(sound);
    if (!studyBank(model,sound)) return supportsModel(model,sound);
    return enabled && (model === 'modal' || model === 'dwg' || model === 'compact');
}

export function addStudySounds(select, voices) {
    const group = document.createElement('optgroup');
    group.label = 'Harpsichords';
    const electric = select.querySelector('#electric-pianos');
    for (const [sound,label] of Object.entries(names)) {
        const harp = harpsichord(sound);
        (harp ? group : electric).append(new Option(harp ? 'Harpsichord · '+label : label,sound));
        voices[sound] = {};
    }
    select.append(group);
    for (const sound of [...Object.keys(names),'wurlitzer']) {
        for (const model of ['modal','dwg']) {
            voices[sound][model] ??= {live:{voice_gain:1,brightness:0}};
        }
    }
    document.getElementById('study-credits').hidden = false;
}

// Keep recent choices for fast A/B switching without retaining every
// six-second strike in the collection. Superseded jobs never install.
const recent = new Map();
let cancel;
export function cancelStudy() { cancel?.(); }
export function prepareStudy(model,sound,progress) {
    const key = model+'-'+sound;
    if (recent.has(key)) return Promise.resolve(recent.get(key));
    return new Promise((resolve,reject) => {
        const worker = new Worker(new URL('./study-worker.js?v=keys-2',import.meta.url));
        const stop = () => { worker.terminate(); cancel = undefined; };
        cancel = () => { stop(); reject(new DOMException('Selection changed','AbortError')); };
        worker.onerror = event => { stop(); reject(Error(event.message)); };
        worker.onmessage = ({data}) => {
            if (data.total) return progress(data.done,data.total);
            stop();
            if (data.error) return reject(Error(data.error));
            if (recent.size >= 3) recent.delete(recent.keys().next().value);
            recent.set(key,data.result);
            resolve(data.result);
        };
        worker.postMessage({model,sound});
    });
}
