import {readFileSync,readdirSync} from 'node:fs';
import {gunzipSync} from 'node:zlib';
import assert from 'node:assert/strict';
import '../../web/wasm_exec.js';
import {renderBank,synth} from '../../web/study-render.js';
const root = process.env.KEYS_STUDY || process.env.HOME+'/.cache/keys-study';
const dir = root+'/keyboard-web';
const go = new Go();
go.importObject.piano = {available:()=>0,advance:()=>0};
const {instance} = await WebAssembly.instantiate(readFileSync(dir+'/piano.wasm'),go.importObject);
go.run(instance);
wasmInit(48000);
for (const name of readdirSync(dir+'/banks').filter(n=>n.endsWith('.bank'))) {
    const bank = JSON.parse(gunzipSync(readFileSync(dir+'/banks/'+name)));
    const {sound,model,rows} = bank;
    if (model === 'compact') {
        assert.ok(wasmInstallStudy(await renderBank(bank)));
        assert.ok(wasmSetStringModel(model,'{}',sound));
        for (let key=48;key<=83;key++) {
            wasmNoteOn(key,96);
            let peak=0;
            for (let block=0;block<32;block++) {
                const ptr=wasmProcessBlock(128);
                const y=new Float32Array(instance.exports.mem.buffer,ptr,256);
                for (const x of y) peak=Math.max(peak,Math.abs(x));
            }
            assert.ok(peak>.0001 && Number.isFinite(peak),name+' key '+key);
            wasmNoteOff(key);
        }
        console.log(name,'36 keys');
        continue;
    }
    let max = 0;
    for (const row of rows) {
        const f = sound+'-'+row.key+'-'+row.velocity+'.raw';
        const expected = sound.startsWith('harpsi-') && model==='dwg' ?
            'research/harp26/'+(row.sustain?'decay26/joint':'treble/selected')+'/'+f :
            sound.startsWith('harpsi-') ? 'research/'+model+'/selected/'+f :
            model==='dwg' ? 'dwg/'+f+'.play' : (sound==='cp80'?'cpattack/':'fit/')+f+'144';
        const b = readFileSync(root+'/'+expected);
        const a = new Float32Array(b.buffer,b.byteOffset,row.n);
        const y = synth(row,r=>new Float32Array(wasmStudyLoop(r.key,r.n,JSON.stringify(r.loop)).buffer));
        let xx=0, xy=0, yy=0;
        for (let i=0;i<row.n;i++) {
            const x = a[i]*Math.min(1,(row.n-i-1)/2399);
            xx+=x*x;xy+=x*y[i];yy+=y[i]*y[i];
        }
        assert.ok(xy>0);
        const e = Math.sqrt(Math.max(0,1-xy*xy/(xx*yy)));
        if(e>.001) console.log(f,e);
        max=Math.max(e,max);
    }
    console.log(name,rows.length,max);
    if(!(max<.001)) process.exitCode=1;
}
