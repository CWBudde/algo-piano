"""Fit the web Rhodes from the jRhodes3d-mono directory. Run from repo root."""
import gzip
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import wave

import numpy as np


def prepare(folder, source, key, zone):
    root = zone['root']
    ratio = 2 ** ((key - root) / 12)
    suffixes = {71: '541', 76: '541', 81: '542'}.get(root, '531')
    for layer, suffix in enumerate(suffixes):
        recording, = source.glob(f'A_{root:03d}_*_{suffix}.flac')
        raw = subprocess.check_output([
            'ffmpeg', '-loglevel', 'error', '-i', recording, '-af',
            f'aresample=48000,asetrate={round(48000 * ratio)},aresample=48000',
            '-t', '5.1', '-f', 'f32le', '-'])
        samples = np.frombuffer(raw, '<f4')
        peak = np.max(np.abs(samples))
        start = max(0, np.argmax(abs(samples) > .02 * peak) - 48)
        samples = samples[start:start + 240000]
        with wave.open(str(folder / f'I{key}-{layer}.wav'), 'wb') as w:
            w.setparams((1, 2, 48000, 0, 'NONE', ''))
            w.writeframes(np.rint(samples * (32000 / peak)).astype('<i2').tobytes())

    # Use the strongest sustained fundamental. The other loops capture
    # faster decay and attack at the same pitch, without piano stretch.
    nominal = 440 * 2 ** ((root - 69) / 12)
    poles = [p for p in zone['poles'] if abs(p['Hz']/nominal - 1) < .02 and p['Rate'] < 5]
    pole = max(poles, key=lambda p: sum(x*x for x in p['X'] + p['Y']) / (1 + p['Rate']))
    hz = pole['Hz'] * ratio
    loss = max(.04, pole['Rate'] * ratio - .00047 * hz)
    seed = dict(Hz=[hz * i for i in range(1, 13)],
                Loops=[[hz, loss, .00001, 0], [hz, loss + 1.5, .003, 0],
                       [hz, loss + 24, .012, 0]],
                Force=[[gain] + [0]*71 for gain in (.26, .55, 1)],
                Attack=[.016]*3)
    (folder / f'{key}.json').write_text(json.dumps(seed))


def main(source, output):
    if output.exists():
        raise FileExistsError(output)
    with gzip.open(Path(__file__).with_name('rhodes.json.gz')) as f:
        zones = json.load(f)['zones']
    keys = range(48, 84)
    with tempfile.TemporaryDirectory(dir=Path.home()/'.cache') as tmp:
        work = Path(tmp)
        subprocess.run(['bash', 'scripts/kawai-dwg/build.sh', work], check=True)
        for key in keys:
            prepare(work, source, key, next(z for z in zones if z['high'] >= key))
        subprocess.run([work/'fit', work, work/'fit-results', *map(str, keys)],
                       env=dict(os.environ, STAGE='rhodes'), check=True)
        bank = {}
        for key in keys:
            result = json.loads((work/'fit-results'/f'{key}.json').read_bytes())
            print(key, result['Measures'])
            bank[key] = result['Note']
        data = json.dumps(bank, allow_nan=False, separators=(',', ':')).encode()
        with output.open('xb') as f:
            f.write(gzip.compress(data, mtime=0))


if __name__ == '__main__':
    main(*map(Path, sys.argv[1:]))
