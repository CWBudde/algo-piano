const assert = require('node:assert/strict');
const pw = require('playwright');
const { existsSync, readFileSync } = require('node:fs');

(async () => {
    const browser = await pw.firefox.launch({headless:true, executablePath:process.env.EXE});
    const p = await browser.newPage();
    try {
        const errors = [];
        let hybridRequests = 0, metaRequests = 0;
        p.on('request', r => { if (r.url().includes('dwg-hybrid-meta-upright.bank')) metaRequests++; });
        p.on('request', r => { if (r.url().includes('dwg-hybrid-steinway.bank')) hybridRequests++; });
        p.on('pageerror', e => {console.error(e);errors.push(e.message)});
        p.on('console', m => {if(m.type()==='error') {console.error(m.text());errors.push(m.text())}});
        p.on('worker',w=>console.log('worker',w.url()));
        p.on('requestfailed',r=>console.log('failed',r.url(),r.failure()));
        p.on('response',r=>{if(r.url().includes('study'))console.log('network',r.url(),r.status())});
        await p.addInitScript(() => {
            window.peak = 0;
            const create = AudioContext.prototype.createScriptProcessor;
            AudioContext.prototype.createScriptProcessor = function(...args) {
                const node = create.apply(this,args);
                const sink = this.createGain();
                sink.gain.value=0;
                sink.connect(this.destination);
                const connect=node.connect.bind(node);
                node.connect = dest=>{
                    if (dest===this.destination) node.addEventListener('audioprocess',event=>{
                        for (const x of event.outputBuffer.getChannelData(0)) window.peak=Math.max(window.peak,Math.abs(x));
                    });
                    return connect(dest===this.destination?sink:dest);
                };
                return node;
            };
        });
        const download = p.waitForResponse(r => r.url().includes('dwg-hybrid-steinway.bank'));
        await p.goto('http://127.0.0.1:42787/',{waitUntil:'domcontentloaded'});
        await p.waitForSelector('#piano-sound:not([disabled])');
        const select = async (id,value)=>{
            if (await p.inputValue('#'+id)===value) return;
            await p.selectOption('#'+id,value);
            await p.waitForFunction(()=>/^(Ready to play|Error)/.test(document.querySelector('#info').textContent),null,{timeout:90000});
            assert.equal(await p.textContent('#info'),'Ready to play');
            assert.equal(await p.inputValue('#'+id),value);
        };
        const dir = (process.env.KEYS_STUDY || process.env.HOME+'/.cache/keys-study')+'/research/steinway/';
        const strike = readFileSync(dir+'hybrid.gz');
        const sustain = dir+'experiments/longfit/refit.gz';
        const refined = existsSync(sustain);
        assert.equal(await p.inputValue('#string-model'), refined ? 'dwg-hybrid' : 'modal');
        assert.equal(hybridRequests, refined ? 1 : 0);
        if (!refined) await select('string-model','dwg-hybrid');
        const data = await (await download).body();
        if (refined) {
            assert.equal(data.toString('ascii', 0, 4), 'HYB1');
            assert.equal(data.readUInt32LE(4), strike.length);
            assert.ok(data.subarray(8, 8+strike.length).equals(strike));
            assert.ok(data.subarray(8+strike.length).equals(readFileSync(sustain)));
        } else {
            assert.ok(data.equals(strike));
        }
        assert.equal(await p.textContent('#tone-heading'),'Resonator Hybrid · Steinway B');
        assert.equal(await p.isDisabled('#coupling-mode'),true);
        assert.equal(await p.locator('#hammer_stiffness_scale').count(),0);
        assert.equal(await p.locator('#modal_modes').count(),0);
        await p.keyboard.down('a');
        await p.waitForFunction(()=>window.peak>.001,null,{timeout:10000});
        await p.keyboard.up('a');
        console.log('Steinway streaming',await p.evaluate(()=>window.peak));
        await p.selectOption('#bridge-mode','uncoupled');
        assert.equal(await p.isDisabled('#resonance_gain'),true);
        await p.selectOption('#bridge-mode','parallel');
        assert.equal(await p.isDisabled('#resonance_gain'),false);
        await p.click('#demo');
        await p.waitForFunction(()=>document.querySelector('#demo').getAttribute('aria-pressed')==='true');
        await p.evaluate(()=>window.peak=0);
        await p.waitForFunction(()=>window.peak>.001,null,{timeout:10000});
        await p.click('#demo');
        const meta = dir+'../meta-upright/';
        assert.equal(metaRequests,0);
        if (existsSync(meta+'hybrid.gz')) {
            const curve = () => p.evaluate(()=>wasmDynamicsCurve(60));
            const steinway = await curve();
            const response = p.waitForResponse(r=>r.url().includes('dwg-hybrid-meta-upright.bank'));
            await select('piano-sound','meta-upright');
            const bank = await (await response).body();
            const strike = readFileSync(meta+'hybrid.gz');
            if (existsSync(meta+'experiments/longfit/refit.gz')) {
                assert.equal(bank.readUInt32LE(4),strike.length);
                assert.ok(bank.subarray(8,8+strike.length).equals(strike));
                assert.ok(bank.subarray(8+strike.length).equals(readFileSync(meta+'experiments/longfit/refit.gz')));
            } else assert.ok(bank.equals(strike));
            assert.equal(await p.textContent('#tone-heading'),'Resonator Hybrid · Meta Upright');
            assert.notDeepEqual(await curve(),steinway);
            for (const model of ['modal','dwg','dwg-hybrid']) {
                await select('string-model',model);
                await p.evaluate(()=>window.peak=0);
                await p.keyboard.down('a');
                await p.waitForFunction(()=>window.peak>.001,null,{timeout:10000});
                await p.keyboard.up('a');
                console.log('Meta Upright',model,await p.evaluate(()=>window.peak));
            }
            await select('piano-sound','steinway');
            assert.deepEqual(await curve(),steinway);
            assert.equal(metaRequests,1);
        }
        await select('piano-sound','salamander');
        assert.equal(await p.inputValue('#string-model'),'modal');
        await select('piano-sound','steinway');
        await select('string-model','dwg-hybrid');
        assert.equal(hybridRequests,1);
        await select('string-model','modal');
        // A superseded worker must not override a newer sound selection.
        await p.selectOption('#piano-sound','harpsi-italian-stop1');
        await select('piano-sound','steinway');
        for(const sound of ['harpsi-french','harpsi-english-normal','harpsi-english-lute','harpsi-italian-stop1','harpsi-unk','pianet','cp80','wurlitzer','steinway']){
            await select('piano-sound',sound);
            const harp = sound.startsWith('harpsi');
            if (sound==='harpsi-french') assert.equal(await p.inputValue('#string-model'),'dwg');
            assert.equal(await p.textContent('#string-model option[value=dwg]'),harp?'Resonator Hybrid · Combined':'DWG');
            assert.equal(await p.isDisabled('#string-model option[value=compact]'), false);
            for(const model of ['modal','dwg','compact']){
                await select('string-model',model);
                if (model === 'compact') {
                    const limit = harp || ['pianet','wurlitzer'].includes(sound) ? 24 : 12;
                    assert.equal(await p.locator('#compact-partials').getAttribute('max'),String(limit));
                }
                await p.evaluate(()=>window.peak=0);
                await p.keyboard.down('a');
                await p.waitForFunction(()=>window.peak>.001,null,{timeout:6000});
                await p.keyboard.up('a');
                const peak=await p.evaluate(()=>window.peak);
                assert.ok(Number.isFinite(peak));
                console.log(sound,model,peak);
                if (harp&&model==='modal'&&sound==='harpsi-french') {
                    await p.click('#demo');
                    await p.waitForFunction(()=>document.querySelector('#demo').getAttribute('aria-pressed')==='true');
                    await p.waitForTimeout(1000);
                    await p.click('#demo');
                }
            }
        }
        assert.deepEqual(errors,[]);
    } catch (e) {
        console.log(await p.locator('#info').textContent(),await p.locator('#tone-heading').textContent());
        throw e;
    } finally {await browser.close()}
})();
