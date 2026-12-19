import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import test from 'node:test';
import { gunzipSync } from 'node:zlib';
import { synth } from './study-render.js';
import { available, studyBank } from './study.js';

test('public keyboard banks match the model and sound requested by the worker', () => {
    const dir = new URL('./study/', import.meta.url);
    const files = [];
    for (const sound of ['cp80', 'pianet', 'harpsi-french', 'harpsi-english-normal',
        'harpsi-english-lute', 'harpsi-italian-stop1', 'harpsi-unk']) {
        for (const model of ['compact', 'modal', 'dwg']) {
            const file = model + '-' + sound + '.bank';
            files.push(file);
            assert.ok(available(model, sound, true) && studyBank(model, sound));
            const bank = JSON.parse(gunzipSync(readFileSync(new URL(file, dir))));
            assert.equal(bank.model, model);
            assert.equal(bank.sound, sound);
            if (model === 'dwg' && sound.startsWith('harpsi-')) {
                const row = bank.rows[0];
                assert.equal(row.sustain.start, 16800);
                assert.equal(row.sustain.fade, 7200);
                const combined = synth(row);
                const strike = synth({...row, sustain: null});
                assert.deepEqual(combined.subarray(0,16800), strike.subarray(0,16800));
                assert.notDeepEqual(combined.subarray(24000,48000), strike.subarray(24000,48000));
            }
            assert.ok(model === 'compact' ? bank.compact.length > 0 : bank.rows.length > 0);
        }
    }
    assert.deepEqual(readdirSync(dir).sort(), files.sort());
});
