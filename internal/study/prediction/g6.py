"""Diagnose soft G6 from existing joint-loss frames and original Iowa takes."""
import array
import csv
import math
import subprocess
import sys
from pathlib import Path
from statistics import mean

from treble_summary import db, summarize


def amplitude(x, hz):
    """Goertzel magnitude at an arbitrary frequency."""
    c = 2*math.cos(2*math.pi*hz/48000)
    a = b = 0.
    for y in x:
        a, b = y+c*a-b, a
    return math.sqrt(a*a+b*b-c*a*b)


def inspect(path, start):
    raw = subprocess.check_output([
        'ffmpeg', '-v', 'error', '-i', str(path), '-t', '3', '-ar', '48000',
        '-ac', '2', '-f', 'f32le', '-'])
    samples = array.array('f', raw)
    if sys.byteorder != 'little':
        samples.byteswap()
    print(path.name, 'raw peak dBFS', round(db(max(map(abs, samples))), 2))
    for ch in range(2):
        x = samples[ch::2]
        def rms(a, b):
            return math.sqrt(mean(y*y for y in x[start+a:start+b]))
        print('LR'[ch], 'raw RMS dBFS pre, attack, late',
              *(round(db(rms(a, b)), 2) for a, b in
                [(-7200, -1440), (0, 9600), (36000, 45600)]))
        for lo, hi in [(0, 48000), (9600, 96000)]:
            z = [a*math.sin(math.pi*i/(hi-lo-1))**2
                 for i, a in enumerate(x[start+lo:start+hi])]
            assert len(z) == hi-lo
            mag = {k/10: amplitude(z, k/10) for k in range(15650, 15951)}
            f = list(mag)
            peaks = [b for a, b, c in zip(f, f[1:], f[2:]) if mag[a] < mag[b] > mag[c]]
            print(lo/48000, hi/48000, 'Hz, relative dB',
                  [(b, round(db(mag[b]/max(mag.values())), 1))
                   for b in sorted(peaks, key=mag.get, reverse=True)[:4]])


if __name__ == '__main__':
    root, frames, settings = map(Path, sys.argv[1:])
    params = {}
    for line in sorted(settings.read_text().splitlines()):
        if line.startswith('91 ') and ' hz=' in line:
            _, v, *pairs = line.split()
            dynamic = {'32':'pp', '80':'mf', '127':'ff'}[v]
            params[v] = dict(p.split('=') for p in pairs)
            inspect(root / f'Piano.{dynamic}.G6.aiff',
                    int(params[v]['pre'])+1440)

    scores = {tuple(k): v for k, v in summarize(frames, settings)}
    for (key, velocity, solver, stage), values in sorted(scores.items()):
        if stage == 'mono' and velocity == '32':
            print(key, 'minimum margin dB', round(values['min_snr'], 2))
    stages = ['resonant', 'fixed_loss', 'joint_loss']
    solvers = ['modal', 'dwg']
    for stage in stages:
        print(stage)
        for col in ['sustain', 'stereo_tail', 'floor20', 'pooled', 'shape',
                    'level_bias', 'h1_dip1_ms', 'h1_dip2_ms']:
            print(col, round(mean(scores['91', '32', s, stage][col] for s in solvers), 5))

    with frames.open() as f:
        data = [r for r in csv.DictReader(f) if r['midi'] == '91']
    for v in ['32', '80', '127']:
        ref = {int(r['frame']): r for r in data if r['velocity'] == v and r['stage'] == 'mono'}
        print(v, 'recorded 299 to 427 ms change in dB, mono and channel power',
              *(round(db(float(ref[9][k])/float(ref[6][k])), 2) for k in ['h1', 'stereo_h1']))
    rows = {(r['solver'], r['stage'], int(r['frame'])): r for r in data if r['velocity'] == '32'}
    floor = float(params['32']['floor'])
    assert floor > 0
    deltas = []
    margins = []
    print('ms margin mono-H1 stereo-H1 resonant-H1 joint-H1 change-in-error')
    for i in range(5, 22):
        src = rows['recording', 'mono', i]
        margins.append(db(float(src['level'])/floor))
        levels = {}
        for stage in stages:
            pair = [rows[s, stage, i] for s in solvers]
            levels[stage] = {k: mean(float(r[k]) for r in pair) for k in ('error', 'h1')}
        deltas.append(levels['joint_loss']['error']-levels['resonant']['error'])
        print(round((i+1)*2048/48), *(round(a, 3) for a in (
            margins[-1], float(src['h1']), float(src['stereo_h1']),
            levels['resonant']['h1'], levels['joint_loss']['h1'], deltas[-1])))
    expected = mean(scores['91', '32', s, 'joint_loss']['sustain'] -
                    scores['91', '32', s, 'resonant']['sustain'] for s in solvers)
    assert math.isclose(mean(deltas), expected)
    for limit in [10, 15, 20]:
        quiet = [d for d, m in zip(deltas, margins) if m < limit]
        print('below', limit, 'dB', len(quiet), 'frames, net share',
              round(sum(quiet)/sum(deltas), 4), 'remaining mean delta',
              round((sum(deltas)-sum(quiet))/(len(deltas)-len(quiet)), 4))
