export function supportsModel(model, sound) {
    if (sound === 'rhodes-mk2') return model === 'modal';
    return sound !== 'wurlitzer' || model === 'modal' || model === 'compact';
}

// Download compressed banks once per page. Go owns the decoded data after
// installation, so release the JS byte buffer as soon as it is accepted.
export function createBanks(install, request = fetch) {
    const pending = new Map();
    const ready = new Set();

    function download(model, sound, priority = 'high') {
        const key = model + '-' + sound;
        if (ready.has(key)) return Promise.resolve();
        if (!pending.has(key)) {
            const job = request('dist/banks/' + key + '.bank?v=1', { priority })
                .then(response => {
                    if (!response.ok) throw new Error(key + ' (HTTP ' + response.status + ')');
                    return response.arrayBuffer();
                }).catch(error => {
                    pending.delete(key);
                    throw error;
                });
            pending.set(key, job);
        }
        return pending.get(key);
    }

    async function load(model, sound) {
        const key = model + '-' + sound;
        const bytes = await download(model, sound);
        if (ready.has(key)) return;
        pending.delete(key);
        if (!install(model, sound, new Uint8Array(bytes))) {
            throw new Error('Invalid bank for ' + key);
        }
        ready.add(key);
    }

    // One low-priority request at a time leaves room for an explicit choice.
    // Avoid background Go decoding during main-thread audio rendering.
    async function warm(models, sounds, canDecode) {
        for (const model of models) {
            for (const sound of sounds) {
                if (!supportsModel(model, sound)) continue;
                try {
                    await download(model, sound, 'low');
                    if (canDecode()) await load(model, sound);
                } catch (error) {
                    console.warn('Will retry bank on selection', error);
                }
            }
        }
    }

    return { download, load, warm };
}
