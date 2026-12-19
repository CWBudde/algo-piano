// Fitted keyboard banks. Synthesize at the study rate off the audio thread.
// The live player resamples and blends neighboring layers on each key press.
const tau = 2 * Math.PI;
const rate = 48000;
function bytes(s) {
    if (Uint8Array.fromBase64) return Uint8Array.fromBase64(s);
    const raw = atob(s), data = new Uint8Array(raw.length);
    for (let i = 0; i < raw.length; i++) data[i] = raw.charCodeAt(i);
    return data;
}
const pcm = s => new Float32Array(bytes(s).buffer);

function addMode(y, hz, loss, re, im) {
    const w = tau * hz / rate, r = Math.exp(-loss / rate);
    const a = 2 * r * Math.cos(w), b = r * r;
    let x = re, next = r * (re * Math.cos(w) - im * Math.sin(w));
    const end = Math.min(y.length, Math.ceil(18 * rate / loss));
    for (let i = 0; i < end; i++) {
        y[i] += x;
        const z = a * next - b * x;
        x = next;
        next = z;
    }
}

function rise(y, length) {
    for (let i = 0; i < length; i++) {
        const t = (i + 1) / length;
        y[i] *= t ** 3 * (4 - 3*t + 14*t*t*(1-t)*(1-t));
    }
}

function half(x) {
    const e = (x >> 10) & 31, m = x & 1023;
    return (x & 32768 ? -1 : 1) * (e ? (1024 + m) * 2 ** (e - 25) : m * 2 ** -24);
}

// Sparse inverse MDCT. Each retained coefficient contributes one windowed
// cosine. The first frame starts half a window before note-on.
function pluck(y, indices, values) {
    const L = 2048, window = new Float64Array(2*L);
    for (let j = 0; j < window.length; j++) window[j] = Math.sin(Math.PI*(j+.5)/(2*L));
    for (let i = 0; i < indices.length; i++) {
        const start = (Math.floor(indices[i]/L)-1)*L;
        const w = Math.PI*(indices[i]%L+.5)/L;
        const gain = half(values[i])*Math.sqrt(2/L);
        const a = 2*Math.cos(w);
        let x = gain*Math.cos(w*(L/2+.5)), next = gain*Math.cos(w*(L/2+1.5));
        for (let j = 0; j < 2*L; j++) {
            if (start+j >= 0) y[start+j] += window[j]*x;
            const z = a*next-x;
            x = next;
            next = z;
        }
    }
}

function modal(y, data) {
    const buf = bytes(data).buffer;
    const h = new DataView(buf);
    if (h.getUint32(0) !== 0x4d4f4432 || h.getUint32(4,true) !== y.length) throw Error('Invalid MOD2 header');
    const m = h.getUint16(8,true), d = h.getUint16(10,true), n = h.getUint32(12,true);
    let pos = 16;
    const floats = count => {
        const v = new Float32Array(buf.slice(pos,pos+4*count));
        pos += 4*count;
        return v;
    };
    const shorts = count => {
        const v = new Uint16Array(buf,pos,count);
        pos += 2*count;
        return v;
    };
    const p = floats(4*m), dual = shorts(d), q = floats(3*d);
    for (let j = 0; j < m; j++) addMode(y,p[j],p[m+j],p[2*m+j],p[3*m+j]);
    for (let j = 0; j < d; j++) addMode(y,p[dual[j]],q[j],q[d+j],q[2*d+j]);
    rise(y,144);
    pluck(y,shorts(n),shorts(n));
    if (pos !== buf.byteLength) throw Error('Invalid MOD2 length');
}

// The measured feedback filter is diagonal in the 4D-point Fourier basis.
// Keep only its occupied bins. Advance once per D samples, overlap-add the
// middle 2D with a Hann window, then add the independently decaying modes.
function hybrid(y, {delay: D, count, poles}) {
    const re = new Float64Array(2*D), im = new Float64Array(2*D);
    for (let j = 0; j < poles.length; j++) {
        const [hz, loss, x, z] = poles[j];
        if (j >= count) {
            addMode(y,hz,loss,x,z);
            continue;
        }
        const bin = Math.round(hz*4*D/rate);
        for (let i = 0; i < 2*D; i++) {
            const w = .5-.5*Math.cos(Math.PI*i/D), a = tau*bin*(i-D)/(4*D);
            re[i] = w*Math.cos(a);
            im[i] = -w*Math.sin(a);
        }
        const r = Math.exp(-loss*D/rate), phase = tau*hz*D/rate;
        const c = r*Math.cos(phase), s = r*Math.sin(phase);
        let u = x, v = z;
        for (let start = -D; start < y.length; start += D) {
            const end = Math.min(2*D,y.length-start);
            for (let i = Math.max(0,-start); i < end; i++) y[start+i] += u*re[i]+v*im[i];
            const next = u*c-v*s;
            v = u*s+v*c;
            u = next;
        }
    }
}

function normalize(y) {
    let power = 0;
    for (let i = 0; i < 9600; i++) power += y[i]*y[i];
    if (!(power > 0)) throw Error('Silent fitted note');
    const scale = Math.sqrt(9600/power);
    for (let i = 0; i < y.length; i++) y[i] *= scale;
}

export function synth(row, loop) {
    const y = new Float64Array(row.n);
    if (row.mod2) modal(y,row.mod2);
    else if (row.delay) {
        const s = row.sustain;
        if (!s) hybrid(y,row);
        else {
            // The second fit has its own phase origin at the start of the fade.
            hybrid(y.subarray(0,s.start+s.fade),row);
            const tail = new Float64Array(y.length-s.start);
            hybrid(tail,s);
            for (let i = 0; i < tail.length; i++) {
                const mix = i < s.fade ? .5-.5*Math.cos(Math.PI*i/s.fade) : 1;
                const j = s.start+i;
                y[j] += mix*(s.scale*tail[i]-y[j]);
            }
        }
    }
    else {
        if (row.loop) y.set(loop(row));
        else {
            for (const p of row.poles) addMode(y,...p);
            rise(y,768);
        }
        normalize(y);
    }
    // Short fitted excitation and noise correction are cached together.
    if (row.attack) y.set(pcm(row.attack));
    const db = row.level;
    if (db?.length) {
        const gains = db.map(v => 10 ** (v/80));
        for (let j = 0; j < db.length; j++) {
            let gain = gains[j];
            const step = ((gains[j+1] ?? gain)/gain) ** (1/4800);
            const end = Math.min(y.length,(j+1)*4800);
            for (let i = j*4800; i < end; i++, gain *= step) y[i] *= gain;
        }
    }
    if (!y.every(Number.isFinite)) throw Error('Invalid fitted strike');
    for (let i = 0; i < 2400; i++) y[y.length-1-i] *= i/2399;
    return new Float32Array(y);
}

export async function renderBank(bank, loop, progress) {
    const actions = [], rows = [];
    for (const [k,v] of Object.entries(bank.actions)) actions[k] = bytes(v);
    if (bank.model === 'compact') {
        return {sound:bank.sound, model:bank.model, rows, actions, compact:bytes(bank.compact)};
    }
    for (const row of bank.rows) {
        const data = new Uint8Array(synth(row,loop).buffer);
        rows.push({key:row.key, velocity:row.velocity, data});
        progress(rows.length,bank.rows.length);
    }
    return {sound:bank.sound, model:bank.model, rows, actions};
}
