"""Write a CPB1 Compact bank from fitted voice dictionaries and calibrated rows."""
import gzip
import struct
from pathlib import Path

import numpy as np


def encode_voice(v):
    modes = v['Modes']
    knots = v['Knots']
    noise = np.asarray(v['Noise'], dtype=float)
    rate, hop, samples = (v[k] for k in ('Rate', 'Hop', 'Samples'))
    if not (21 <= v['Note'] <= 108 and 8000 <= rate <= 192000 and
            1 <= samples <= 60*rate and 1 <= hop <= 65535 and 0 <= v['Gain'] <= 100 and
            1 <= len(modes) <= 128 and noise.ndim == 2 and
            1 <= noise.shape[1] <= 256 and noise.shape[0] == len(knots) and
            2 <= len(knots) <= 65535 and knots[0] == 0 and
            knots[-1] == (samples+1023)//1024 and np.all(np.diff(knots) > 0) and
            np.isfinite(noise).all() and noise.min() >= 0):
        raise ValueError('invalid Compact dimensions or noise envelope')
    data = bytearray(struct.pack('<BIIHHHHdQ', v['Note'], rate, samples, hop,
                                 len(modes), len(knots), noise.shape[1], v['Gain'], v['Seed']))
    data.extend(np.asarray(knots, dtype='<u4').tobytes())
    for m in modes:
        indices = m['Index']
        controls = np.asarray(m['Controls'], dtype=float)
        if not (0 < m['Hz'] < rate/2 and 2 <= len(indices) <= 65535 and indices[0] == 0 and
                indices[-1] == (samples+hop-1)//hop and
                controls.shape == (len(indices), 2) and np.isfinite(controls).all()):
            raise ValueError('invalid Compact trajectory')
        data.extend(struct.pack('<dH', m['Hz'], len(indices)))
        for a, b in zip(indices, indices[1:]):
            delta = b-a
            if delta <= 0:
                raise ValueError('unordered Compact indices')
            while delta >= 128:
                data.append(128 | (delta & 127))
                delta >>= 7
            data.append(delta)
        scale = np.float32(np.max(np.abs(controls))/32768) or 1.0
        data.extend(struct.pack('<f', scale))
        data.extend((controls/scale).astype('<f2').tobytes())
    peak = np.float32(20*np.log10(max(1e-30, noise.max())))
    codes = np.rint(255 + (20*np.log10(np.maximum(noise, 1e-30))-peak)/.75)
    data.extend(struct.pack('<f', peak))
    data.extend(np.where(noise <= 1e-30, 0, np.clip(codes, 0, 255)).astype('u1').tobytes())
    return bytes(data)


def encode_bank(voices, rows):
    """Voices are encoded once. Map each MIDI key to three (index, scale, correlation) tuples."""
    if not 1 <= len(voices) <= 3*len(rows) <= 264:
        raise ValueError('invalid Compact table size')
    data = bytearray(struct.pack('<4sHH', b'CPB1', len(voices), len(rows)))
    for note, row in sorted(rows.items()):
        if len(row) != 3 or not 21 <= note <= 108:
            raise ValueError('invalid Compact row')
        data.append(note)
        for index, scale, correlation in row:
            if not (0 <= index < len(voices) and np.isfinite(scale) and 0 <= correlation <= 1.000001):
                raise ValueError('invalid Compact voice reference')
            data.extend(struct.pack('<Hdd', index, scale, correlation))
    return gzip.compress(data + b''.join(voices), compresslevel=6, mtime=0)


def write_bank(path, voices, rows):
    data = encode_bank(voices, rows)
    with Path(path).open('xb') as f:
        f.write(data)
