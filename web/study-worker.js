// Classic worker so the same Go runtime can be used here and on the page.
self.onmessage = async ({data:{model,sound}}) => {
    try {
        const {renderBank} = await import('./study-render.js?v=2');
        const version = model === 'dwg' && sound.startsWith('harpsi-') ? '?v=combined' : '';
        const res = await fetch('study/'+model+'-'+sound+'.bank'+version);
        if (!res.ok) throw Error('Study bank HTTP '+res.status);
        const bank = await new Response(res.body.pipeThrough(new DecompressionStream('gzip'))).json();
        if (bank.model !== model || bank.sound !== sound) throw Error('Study bank mismatch');
        if (bank.rows.some(row => row.loop)) {
            importScripts('wasm_exec.js');
            const go = new Go();
            go.importObject.piano = {available:()=>0, advance:()=>0};
            const {instance} = await WebAssembly.instantiateStreaming(fetch('dist/piano.wasm?v=keys-1'),go.importObject);
            go.run(instance);
        }
        const result = await renderBank(bank, row => {
            const data = wasmStudyLoop(row.key,row.n,JSON.stringify(row.loop));
            if (!data) throw Error('Invalid loop');
            return new Float32Array(data.buffer);
        }, (done,total) => postMessage({done,total}));
        postMessage({result}, [...result.rows.map(r=>r.data.buffer), ...Object.values(result.actions).map(a=>a.buffer)]);
    } catch (e) {
        postMessage({error:String(e)});
    }
};
