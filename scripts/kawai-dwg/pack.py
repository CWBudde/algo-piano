"""Pack the measured winner per key, keeping the shipping bank unchanged."""
import csv
import gzip
import json
import statistics
import sys
from pathlib import Path

work, dest = map(Path, sys.argv[1:])
dest.mkdir(parents=True, exist_ok=False)
source = Path(__file__).resolve().parents[1] / 'steinway-physical/full-range/banks/dwg-kawai-grand.json.gz'
original = json.loads(gzip.decompress(source.read_bytes()))
bank = {}
rows = []
fields = ['Score', 'Spectrum', 'Attack', 'Short', 'Late', 'Tail']


def mean_score(measures):
    return statistics.mean(layer['Score'] for layer in measures)


for key in range(21, 109):
    def load(stage):
        return json.loads((work / stage / f'{key}.json').read_bytes())

    screen = load('screen')
    full = load('full')
    trials = {'original': {'Measures': full['original'], 'Note': original[str(key)]},
              'full': full['winner'], 'polish': load('polish')}
    if 78 <= key <= 83:
        trials['unison'] = load('unison')
        trials['balance'] = load('balance')
    chosen = min(trials, key=lambda k: mean_score(trials[k]['Measures']))
    if 'balance' in trials:
        def adjusted(stage):
            return statistics.mean(m['Score'] + .035*m['Late'] for m in trials[stage]['Measures'])
        if adjusted('balance') < adjusted(chosen):
            chosen = 'balance'
    note = trials[chosen]['Note']
    bank[key] = {k: v for k, v in note.items() if k in original[str(key)] or
                 (k in ('Attack', 'Spread', 'Dispersive', 'ExtraHz', 'ExtraForce')
                  and (any(v) if isinstance(v, list) else v))}
    history = {stage: run['Measures'] for stage, run in trials.items()}
    for stage in ['attack', 'damping', 'dispersion']:
        if stage in screen:
            history['test-' + stage] = screen[stage]
    if key <= 47:
        bass = load('bass')
        for count in ['24', '48']:
            history['test-' + count] = bass[count]
    for stage, measures in history.items():
        for layer, m in enumerate(measures):
            rows.append([key, (32, 80, 127)[layer], stage, int(chosen == stage),
                         screen['end'][layer] / 48000, *(round(m[f], 8) for f in fields)])

payload = json.dumps(bank, allow_nan=False, separators=(',', ':')).encode()
(dest / 'dwg-kawai-grand.json.gz').write_bytes(gzip.compress(payload, mtime=0))
with (dest / 'selection.csv').open('w', newline='') as f:
    writer = csv.writer(f, lineterminator='\n')
    writer.writerow(['key', 'velocity', 'stage', 'selected', 'end_s', *fields])
    writer.writerows(rows)

for low, high in [(21, 47), (48, 77), (78, 83), (84, 108), (21, 108)]:
    group = [r for r in rows if low <= r[0] <= high]
    for name in ['original', 'selected']:
        subset = [r for r in group if (r[2] == name if name == 'original' else r[3])]
        print(low, high, name, *[round(statistics.mean(r[i] for r in subset
                                    if i != 10 or r[4] > 2), 5) for i in range(5, 11)])
