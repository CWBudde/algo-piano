"""Refit the diffuse component of prepared Compact strikes and encode CPB1 candidates."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import json
from pathlib import Path
import wave

import numpy as np

from pack import encode_voice


def power(x):
    frames = np.lib.stride_tricks.sliding_window_view(np.pad(x, 1024), 2048)[::1024]
    return np.abs(np.fft.rfft(frames * np.hanning(2049)[:-1])[:, :1024])**2 + 1e-20


def harmonic(v):
    t = np.arange(v['Samples'])
    y = np.zeros(len(t))
    for mode in v['Modes']:
        a, b = np.array(mode['Controls']).T
        c = np.interp(t, np.array(mode['Index'])*v['Hop'], a+1j*b)
        y += (np.exp((2j*np.pi*mode['Hz']/v['Rate'])*t)*c).real
    return y


def conditional(ref, carrier, v, bands):
    # Estimate diffuse power left after the fitted carriers, with bounded
    # updates to keep a few strong transients from dominating a band.
    target = ref.reshape(len(ref), bands, -1)
    tonal = carrier.reshape(target.shape)
    log_target = np.log(target)
    level = log_target.mean(2)
    for _ in range(8):
        noise = np.exp(level[:, :, None])
        total = tonal + noise
        gradient = noise/total
        error = np.clip(np.log(total)-log_target, -3, 3)
        update = (error*gradient).mean(2)/(.02+(gradient*gradient).mean(2))
        level -= np.clip(update, -1, 1)

    knots = v['Knots']
    basis = np.stack([np.interp(np.arange(len(ref)), knots, row)
                      for row in np.eye(len(knots))], axis=1)
    weights = np.linalg.lstsq(basis, level, rcond=None)[0]
    rows = np.exp(weights*.5)*1.32/(np.sqrt(.375)*v['Gain'])
    # Cap low-frequency onset energy at the original grouped band RMS.
    old = np.array(v['Noise']).reshape(len(knots), bands, -1)
    limit = int(np.ceil(4000*bands/v['Rate']))
    rows[:5, :limit] = np.minimum(rows[:5, :limit], np.sqrt((old[:5, :limit]**2).mean(2)))
    return rows


def fit(path):
    v = json.loads(path.read_text())
    with wave.open(str(path.with_suffix('.wav'))) as f:
        if (f.getframerate(), f.getnchannels(), f.getsampwidth(), f.getnframes()) != (
                v['Rate'], 1, 2, v['Samples']):
            raise ValueError(f'Expected matching mono PCM16 reference for {path}')
        ref = power(np.frombuffer(f.readframes(v['Samples']), '<i2')/32768.)
    carrier = power(harmonic(v))
    for bands in ("binary", 32, 64, 128):
        dest = path.parent/str(bands)
        dest.mkdir(exist_ok=True)
        data = encode_voice(v if bands == "binary" else dict(v, Noise=conditional(ref, carrier, v, bands)))
        with (dest/path.with_suffix('.bin').name).open('xb') as f:
            f.write(data)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('directories', nargs='+', type=Path)
    parser.add_argument('--workers', type=int, default=4)
    args = parser.parse_args()
    with ThreadPoolExecutor(args.workers) as pool:
        for directory in args.directories:
            files = sorted(directory.glob('*-[012].json'))
            if not files:
                parser.error(f'No fitted strikes in {directory}')
            list(pool.map(fit, files))
            print(directory.name, len(files), flush=True)
