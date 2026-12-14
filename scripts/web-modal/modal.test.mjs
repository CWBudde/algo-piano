// Compare the shipped SIMD kernel with the scalar float32 update, including
// the bridge, the order of summation and the extra sympathetic drive.
import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import test from 'node:test';

const memory = new WebAssembly.Memory({initial: 1});
const bytes = await readFile(new URL('../../web/modal.wasm', import.meta.url));
const { instance } = await WebAssembly.instantiate(bytes, { env: { memory } });
const f = Math.fround;

for (const strings of [2, 3]) {
    test(`Modal SIMD with ${strings} strings`, () => {
        for (let n = 24; n <= 144; n += 24) {
            const modes = new Float32Array(memory.buffer, 0, 9 * n);
            const weights = new Float32Array(memory.buffer, modes.byteLength, strings);
            const output = new Float32Array(memory.buffer, modes.byteLength + weights.byteLength, strings);
            weights.set(strings === 2 ? [.52, .48] : [.34, .33, .33]);
            for (let i = 0; i < modes.length; ++i) modes[i] = Math.sin(i + .17);
            const data = modes.slice();
            const width = n / strings;
            const cross = f(.0004), bridge = f(.0007), drive = f(.0001);
            let sum = 0;
            for (let j = 0; j < strings; ++j) {
                let part = 0;
                const force = f(f(drive * weights[j]) * f(.55));
                for (let i = j * width; i < (j + 1) * width; ++i) {
                    const x = f(data[i] + f(force * data[i + 8*n])), y = data[n+i];
                    const c = data[2*n+i], s = data[3*n+i], d = data[4*n+i];
                    data[i] = f(d * f(f(x*c) - f(y*s)));
                    data[n+i] = f(d * f(f(x*s) + f(y*c)));
                    part = f(part + f(data[i] * data[7*n+i]));
                }
                output[j] = part;
                sum = f(sum + f(part * weights[j]));
            }
            const expected = output.slice();
            output.fill(0);
            for (let j = 0; j < strings; ++j) {
                const alpha = f(weights[j] * f(f(cross * f(sum - expected[j])) - f(bridge * sum)));
                for (let i = j * width; i < (j + 1) * width; ++i)
                    data[i] += f(alpha * data[7*n+i]);
            }
            const result = instance.exports.advance(0, n, strings, weights.byteOffset,
                output.byteOffset, cross, bridge, drive);
            assert.equal(result, sum);
            assert.deepEqual(output, expected);
            assert.deepEqual(modes, data);
        }
    });
}
