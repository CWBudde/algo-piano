"""Summarize forecasts using only frames wholly beyond the 200 ms cutoff."""
import csv
import math
from pathlib import Path
from statistics import mean
import sys

from treble_summary import db, detrend


def dips(x):
    return [i for i in range(1, len(x)-1) if x[i-1] > x[i] < x[i+1]]


def summarize(path):
    groups = {}
    with Path(path).open() as f:
        for r in csv.DictReader(f):
            key = int(r['midi']), int(r['velocity'])
            frame = int(r.pop('frame'))
            values = float(r.pop('source_h1')), float(r.pop('predicted_h1'))
            params, src, pred = groups.setdefault(key, (r, [], []))
            assert r == params and frame == 5 + len(src) and frame*2048 >= 9600
            assert all(math.isfinite(x) and x > 0 for x in values)
            src.append(values[0])
            pred.append(values[1])
    assert groups.keys() == {(k,v) for k in (85,87,88,89,90,91,92) for v in (32,80,127)}
    with Path(__file__).with_name('beat-envelope.csv').open() as f:
        previous = {(int(r['midi']), int(r['velocity'])): r
                    for r in csv.DictReader(f) if r['stage'] == 'mono'}
    for key, (params, src, pred) in sorted(groups.items()):
        assert len(src) == 17
        assert all(math.isfinite(float(x)) for x in params.values())
        assert 0 <= float(params['projection_floor']) <= min(1, float(params['tail']) + 1e-5)
        for i in range(1,4):
            assert .1 <= float(params[f'loss{i}']) <= 20
            if i > 1:
                assert float(params[f'hz{i}']) - float(params[f'hz{i-1}']) >= .24999
        a, b = detrend(src)[1], detrend(pred)[1]
        source, model = dips(src), dips(pred)
        # One-to-one matches. Strict minima are at least two hops apart.
        unmatched = model.copy()
        for i in source:
            j = next((j for j in unmatched if abs(i-j) <= 1), None)
            if j is not None:
                unmatched.remove(j)
        def times(indices):
            return ' '.join(str(round((i+6)*2048/48)) for i in indices)
        # The fitted centre can shift a bin at the band edge.
        ripple = math.sqrt(mean(x*x for x in a))
        swell = db(src[4]/src[1])
        assert abs(float(previous[key]['h1_ripple']) - ripple) < .02
        assert abs(float(previous[key]['h1_swell_db']) - swell) < .02
        yield dict(params,
                   rmse_db=math.sqrt(mean(db(x/y)**2 for x,y in zip(src,pred))),
                   ripple_db=ripple,
                   envelope_rmse_db=math.sqrt(mean((x-y)**2 for x,y in zip(a,b))),
                   source_swell_db=swell, predicted_swell_db=db(pred[4]/pred[1]),
                   source_dips_ms=times(source), predicted_dips_ms=times(model),
                   matched=len(model)-len(unmatched))


if __name__ == '__main__':
    rows = list(summarize(sys.argv[1]))
    writer = csv.DictWriter(sys.stdout, rows[0], lineterminator='\n')
    writer.writeheader()
    for r in rows:
        writer.writerow({k:f'{x:.6f}' if isinstance(x,float) else x for k,x in r.items()})
