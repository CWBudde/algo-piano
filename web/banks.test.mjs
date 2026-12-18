import assert from 'node:assert/strict';
import test from 'node:test';
import { createBanks } from './banks.js';

const response = () => new Response(Uint8Array.of(42));

test('startup and background requests share a single download and installation', async () => {
    const requests = [], installed = [];
    const banks = createBanks((model, sound, bytes) => {
        installed.push([model, sound, bytes[0]]);
        return true;
    }, async (url, options) => {
        requests.push([url.split('/').pop().split('.')[0], options.priority]);
        return response();
    });
    await banks.download('modal', 'steinway');
    assert.deepEqual(requests, [['modal-steinway', 'high']]);
    await banks.load('modal', 'steinway');
    await banks.warm(['modal'], ['steinway', 'rhodes'], () => false);
    assert.deepEqual(installed, [['modal', 'steinway', 42]]);
    await Promise.all([banks.load('modal', 'rhodes'), banks.load('modal', 'rhodes')]);
    assert.deepEqual(requests, [['modal-steinway', 'high'], ['modal-rhodes', 'low']]);
    assert.deepEqual(installed[1], ['modal', 'rhodes', 42]);
    assert.equal(installed.length, 2);
});

test('a selection bypasses the background queue and joins any matching request', async () => {
    const gate = Promise.withResolvers();
    const requests = [];
    const banks = createBanks(() => true, url => {
        requests.push(url);
        return url.includes('yamaha-c3') ? gate.promise : Promise.resolve(response());
    });
    const warm = banks.warm(['dwg'], ['yamaha-c3', 'rhodes'], () => true);
    const yamaha = banks.load('dwg', 'yamaha-c3');
    await banks.load('dwg', 'rhodes');
    gate.resolve(response());
    await Promise.all([warm, yamaha]);
    assert.equal(requests.length, 2);
});

test('network and decoder failures can be retried', async () => {
    let calls = 0;
    const banks = createBanks(() => calls > 2, async () =>
        ++calls === 1 ? new Response(null, { status: 503 }) : response());
    const select = () => banks.load('compact', 'meta-upright');
    await assert.rejects(select, /503/);
    await assert.rejects(select, /Invalid bank/);
    await select();
    await select();
    assert.equal(calls, 3);
});

test('Wurlitzer warms only its two fitted models', async () => {
    const installed = [];
    const banks = createBanks((model, sound) => {
        installed.push([model, sound]);
        return true;
    }, async () => response());
    await banks.warm(['modal', 'dwg', 'compact'], ['wurlitzer'], () => true);
    assert.deepEqual(installed, [['modal', 'wurlitzer'], ['compact', 'wurlitzer']]);
});

test('Rhodes Mark II warms Modal and leaves Hybrid for explicit selection', async () => {
    const requests = [];
    const banks = createBanks(() => true, async url => {
        requests.push(url.split('?')[0]);
        return response();
    });
    await banks.warm(['modal', 'dwg', 'compact'], ['rhodes-mk2'], () => true);
    assert.deepEqual(requests, ['dist/banks/modal-rhodes-mk2.bank']);
});
