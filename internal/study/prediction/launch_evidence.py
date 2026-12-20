"""Recheck measured hammer motion without any piano-study recordings."""

from array import array
import hashlib
from itertools import accumulate
from math import log10
from pathlib import Path
import re
from statistics import linear_regression, mean, median
import subprocess
import sys
import xml.etree.ElementTree as ET


def disklavier(path):
    """Digitize only original performances in Fig. 3 of the 2002 report."""
    digest = hashlib.sha256(path.read_bytes()).hexdigest()
    if digest != 'd13d69737c977cdac64251ca4e952a641cc542d7f9420dacb43a9c74610962e7':
        raise ValueError("Expected the OFAI revision dated June 17, 2002")
    svg = subprocess.check_output(['pdftocairo', '-f', '4', '-l', '4', '-svg', path, '-'])
    paths = [p for p in ET.fromstring(svg).iter('{http://www.w3.org/2000/svg}path')
             if '0.9973' in p.get('transform', '')]
    rows = []
    # PDF drawing order. Skip axes, regression line, legend and playback.
    for key, start, stop, count in [(91, 33, 38, 146), (72, 50, 58, 185),
                                    (60, 58, 113, 322), (43, 113, 120, 159),
                                    (24, 120, 125, 139)]:
        points = []
        for p in paths[start:stop]:
            for shape in p.get('d').split('M')[1:]:
                if 'L' not in shape:  # single moves at closed squares
                    continue
                vertices = re.findall(r'([0-9.]+) ([0-9.]+)', shape)
                x, y = zip(*[(float(a), float(b)) for a, b in vertices])
                # Local coordinates increase upward. Axis ticks at 0,7 and 0,100.
                cx = (min(x) + max(x)) / 2
                cy = min(y) + (max(y) - min(y)) * (1/3 if key == 91 else 0.5)
                peak = (cx - 343.768017) * 7 / (526.550593 - 343.768017)
                midi = (cy - 195.717656) * 100 / (361.371952 - 195.717656)
                if abs(midi - round(midi)) > 0.04 or not 0 < peak < 7:
                    raise ValueError("Unexpected marker or axes")
                points.append((key, round(midi), peak))
        if len(points) != count:
            raise ValueError("Unexpected SVG layout, check Poppler version")
        print('key, count, min peak, MIDI range', key, count,
              min(v for _, _, v in points), min(m for _, m, _ in points),
              max(m for _, m, _ in points))
        rows.extend(points)
    print('published direction', linear_regression(
        [log10(v) for _, _, v in rows], [m for _, m, _ in rows]))
    # Fit log speed directly, avoiding inverse-regression bias.
    for name, f in [('exponential', float), ('power', log10)]:
        errors = []
        for held in sorted({k for k, _, _ in rows}):
            training = [(f(m), log10(v)) for k, m, v in rows if k != held]
            a, b = linear_regression(*zip(*training))
            test = [(m, 20 * (a * f(m) + b - log10(v))) for k, m, v in rows if k == held]
            print(name, 'omitted key', held, 'MAE in dB', mean(abs(e) for _, e in test))
            errors.extend(test)
        for lo, hi in [(1, 127), (16, 31), (32, 79), (80, 127)]:
            subset = [e for m, e in errors if lo <= m <= hi]
            print(name, lo, hi, len(subset), 'MAE and bias in dB',
                  mean(map(abs, subset)), mean(subset))


def peaks(hammer):
    """Detect isolated contact pulses at least 0.5 seconds apart."""
    found = []
    for i, a in enumerate(hammer):
        if a < 150:
            continue
        if not found or i - found[-1] > 10000:
            found.append(i)
        elif a > hammer[found[-1]]:
            found[-1] = i
    return found


def stroke(key, hammer, i, threshold=50, window=6500, correct=True):
    end = next(j for j in range(i - 100, i + 1)
               if sum(hammer[j-2:j+3]) / 5 > threshold)
    start = end - window

    def velocity(axis):
        baseline = sum(axis[start-1500:start]) / 1500 if correct else 0
        return list(accumulate(((baseline - v) / 20000 for v in axis[start:end]), initial=0))

    h, k = velocity(hammer), velocity(key)
    peak = h.index(max(h))
    return (h[peak], h[-1], k[peak], h[peak] / k[peak], (window - peak) / 20,
            h[peak] - h[-1], sum(h[:-1]) / 20)


def action(folder, run):
    key, hammer = array('d'), array('d')
    with (folder / f'keystrokes_run{run}.csv').open() as f:
        header = next(f).split(',')
        if not header[2].startswith('Key Y') or not header[5].startswith('Hammer Y'):
            raise ValueError('Unexpected sensor channels')
        for line in f:
            fields = line.split(',')
            key.append(float(fields[2]))
            hammer.append(float(fields[5]))
    hits = peaks(hammer)
    if len(hits) != (19 if run == 1 else 20):
        raise ValueError('Unexpected contact count')
    if run == 1:
        print('15.4–15.9 s max hammer Y', max(hammer[308000:318000]))
    for args in [(), (30,), (100,), (50, 5500), (50, 7600), (50, 6500, False)]:
        events = [stroke(key, hammer, i, *args) for i in hits]
        print('run, n, variation', run, len(events), args,
              'median peak, contact, key, leverage, ms, speed loss, mm',
              *(round(median(column), 5) for column in zip(*events)),
              'minimum contact', min(row[1] for row in events))


if __name__ == '__main__':
    folder = Path(sys.argv[1])
    disklavier(folder / 'disk2.pdf')
    for n in range(1, 5):
        action(folder, n)
