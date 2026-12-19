"""Audit the two fitting steps and aggregate paired held-out results."""
import csv
from pathlib import Path
import re
from statistics import mean
import sys


def report(scores, settings):
    train = {}
    mechanics = {}
    for line in Path(settings).read_text().splitlines():
        if ' spectral=' not in line:
            continue
        key, v, stage, spectral, penalty, rest = line.split(maxsplit=5)
        mech, gaps = rest.split(' gap_um=')
        assert mechanics.setdefault((key, v, stage.split('_')[0]), mech) == mech
        gap = max(map(float, re.findall(r'[0-9.]+', gaps)))
        train[key,v,stage] = (float(spectral.split('=')[1]), float(penalty.split('=')[1]), gap)
    full = any(stage == 'envelope' for _,_,stage in train)
    if full:
        assert len(train) == len(mechanics) == 63 and all(t[2] == 0 for t in train.values())
    else:
        assert len(train) == 126 and len(mechanics) == 42
    with open(scores) as f:
        all_rows = list(csv.DictReader(f))
    rows = [r for r in all_rows if r['solver'] != 'recording']
    assert len(rows) == (126 if full else 252)
    metrics = ('spectrum','stereo_error','attack','sustain','stereo_tail','pooled',
               'rate_error_hz','depth_error_db','phase_error_deg','beat_penalty')
    extra = []
    if full:
        metrics += ('envelope_rmse_db',)
        # Compare the first two minima in order and count unmatched dips separately.
        extra = ['dip_mae_ms','matched','missing','spurious']
        sources = {(r['midi'],r['velocity']):r for r in all_rows if r['stage']=='mono'}
        with Path(__file__).with_name('beat-profile.csv').open() as f:
            controls = [r for r in csv.DictReader(f) if r['solver']=='recording' or r['stage'] in ('bounded','beats')]
        assert controls == [{k:v for k,v in r.items() if k != 'envelope_rmse_db'}
                            for r in all_rows if r['stage']!='envelope']
    writer = csv.writer(sys.stdout, lineterminator='\n')
    writer.writerow(['velocity','stage','train_spectrum','train_penalty','max_gap_count',*metrics,*extra])
    for velocity in ('all','32','80','127'):
        for stage in dict.fromkeys(r['stage'] for r in rows):
            selected = [r for r in rows if r['stage']==stage and velocity in ('all',r['velocity'])]
            fits = [train[r['midi'],r['velocity'],stage] for r in selected if r['solver']=='modal']
            assert len(fits) == (21 if velocity=='all' else 7)
            dips = []
            if full:
                errors = []
                missing = spurious = 0
                for r in selected:
                    src = sources[r['midi'], r['velocity']]
                    for field in ('h1_dip1_ms','h1_dip2_ms'):
                        if src[field] and r[field]:
                            errors.append(abs(float(src[field])-float(r[field])))
                        elif src[field]:
                            missing += 1
                        elif r[field]:
                            spurious += 1
                dips = [f'{mean(errors):.7f}' if errors else '', len(errors), missing, spurious]
            writer.writerow([velocity,stage,*(f'{mean(t[i] for t in fits):.7f}' for i in range(2)),
                             sum(t[2]==160 for t in fits),
                             *(f'{mean(float(r[m]) for r in selected):.7f}' for m in metrics),*dips])


if __name__ == '__main__':
    report(*sys.argv[1:])
