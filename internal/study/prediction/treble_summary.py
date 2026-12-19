"""Summarize Steinway decay CSV frames, checking the frozen held-out results."""
import csv
import math
import sys
from collections import defaultdict
from pathlib import Path
from statistics import mean


def db(x):
    return 20 * math.log10(max(1e-15, x))


def detrend(values):
    """Least squares dB/s and dB deviations about the line."""
    y = [db(a) for a in values]
    center = mean(y)
    t = [(i - (len(y)-1)/2) * 2048/48000 for i in range(len(y))]
    slope = sum(x*(a-center) for x, a in zip(t, y)) / sum(x*x for x in t)
    return slope, [a-center-x*slope for x, a in zip(t, y)]


def trend(values):
    slope, residual = detrend(values)
    return slope, math.sqrt(mean(x*x for x in residual))


def envelope(frames):
    return detrend([max(1e-12, x['h1']) for x in frames[2:22]])[1]


def summarize(path, settings):
    params = {}
    features = {}
    for line in Path(settings).read_text().splitlines():
        key, velocity, *pairs = line.split()
        if key == 'feature':
            v, solver, stage, source, *numbers = pairs
            features[velocity, v, solver, stage, source] = tuple(map(float, numbers))
        if key.isdigit() and velocity.isdigit() and pairs and pairs[0].startswith("hz="):
            params[key, velocity] = dict(p.split('=') for p in pairs)
    groups = defaultdict(list)
    with open(path) as f:
        for r in csv.DictReader(f):
            key = tuple(r.pop(c) for c in ('midi','velocity','solver','stage'))
            assert int(r['frame']) == len(groups[key])
            groups[key].append({k: float(v) for k, v in r.items()})
    with Path(__file__).with_name('steinway.csv').open() as f:
        base = {(r['midi'],r['velocity'],r['model']): r for r in csv.DictReader(f)
                if r['stage']=='combined' and int(r['midi'])>=60}
    stages = {stage for _, _, _, stage in groups}
    paired = 'beats' in stages
    validation = ('joint_bridge' in stages or paired) and ('72', '32') in params
    impedance = 'impedance' in stages
    profile = any(s.startswith('speed_') for s in stages)
    felt = any(s.startswith('felt_') for s in stages)
    mass = any(s.startswith('mass_') for s in stages)
    axis = any(s.startswith('axis_') for s in stages)
    control_id = 'speed_4_1'
    contact = 'contact' in stages or profile or felt or mass or axis
    if features:
        assert set(params) == {(str(k),v) for k in (85,87,88,89,90,91,92) for v in ('32','80','127')}
        assert all(p['wires']=='3' for p in params.values())
        models = [a+s for a in ('bounded','beats') for s in ('','_spectral','_profile')]
        if 'envelope' in stages:
            models = ('bounded','beats','envelope')
        assert set(groups) == {(k,v,'recording',s) for k,v in params for s in ('mono','left','right')} | {
            (k,v,solver,s) for k,v in params for solver in ('modal','dwg') for s in models}
        assert len(features) == 2*2*len(models)*len(params)
        base = {}
    elif contact:
        assert set(params) == {('91','32')} and params['91','32']['wires'] == '3'
        predictions = ('bounded','contact')
        if axis:
            control_id = 'axis_off'
            models = [control_id] + [f'axis_{rate}_{cents}_{loss}_{radiation}'
                                     for rate in (.45,2,6) for cents in (-2,0,2)
                                     for loss in (.35,1) for radiation in (0,.5,1)]
            predictions = [f'{model}_{variant}' for model in models for variant in ('zero','small','fit')]
        elif mass:
            predictions = [f'mass_{a}_{k}_{variant}' for a in (.75,1,1.25)
                           for k in (.5,.75,1,1.5,2) for variant in ('zero','small','fit')]
            control_id = 'mass_1_1'
        elif felt:
            predictions = [f'felt_{p}_{loss}_{mix}_{variant}' for p in (2,2.5,3)
                           for loss in (0,.25,.5) for mix in (0,.35)
                           for variant in ('zero','small','fit')]
            original, = [line.split()[3:] for line in Path(settings).read_text().splitlines()
                         if line.startswith('91 32 original ')]
            orig = dict(item.split('=') for item in original)
            control_id = f"felt_{orig['exponent']}_{orig['loss']}_{orig['mix']}"
            assert control_id + '_zero' in predictions
        elif profile:
            predictions = [f'speed_{top}_{power}_{variant}' for top in (3,4,5)
                           for power in (.75,1,1.25) for variant in ('zero','fit')]
        assert set(groups) == {('91','32','recording',s) for s in ('mono','left','right')} | {
            ('91','32',solver,s) for solver in ('modal','dwg') for s in predictions}
        base = {}
    elif impedance:
        expected = {'mono','left','right','bounded','impedance'}
        if 'resonant' in stages:
            expected.add('resonant')
        if 'joint_loss' in stages:
            expected.update(('resonant','fixed_loss','joint_loss'))
        assert stages == expected
        assert set(params) == {(str(k),v) for k in (85,87,88,89,90,91,92) for v in ('32','80','127')}
        assert all(p['wires']=='3' for p in params.values())
        assert len(groups) == (2*len(expected)-3)*len(params)
        base = {}
    elif 'joint_bridge' in stages or paired:
        extra = {'bounded','beats'} if paired else {'extended','joint_bridge'}
        assert stages == {'mono','left','right','combined','tuning','tuned_bridge'} | extra
        keys = (72,76,80,84,92,96) if validation else (60,70,88)
        assert set(params) == {(str(k),v) for k in keys for v in ('32','80','127')}
        assert len(groups) == 13*len(params)
        if validation:
            assert all(p['wires']=='3' for p in params.values())
            base = {}
    elif 'tuned_bridge' in stages:
        assert stages == {'mono','left','right','combined','tuning','tuned_bridge'}
        assert len(groups) == 81
    elif 'interaction' in stages:
        assert stages == {'mono','left','right','combined','tuning','tuned_contact','interaction'}
        assert len(groups) == 99
    elif 'symmetric' in stages:
        assert stages == {'mono','left','right','combined','tuning','symmetric'}
        assert len(groups) == 81
    elif 'tuning' in stages:
        assert stages == {'mono','left','right','combined','tuning','excitation','coupling'}
        assert len(groups) == 99
    else:
        assert len(groups) == 207
    assert len(params) == (1 if contact else 21 if impedance or features else 18 if validation else 9)
    for (key, v, solver, stage), frames in groups.items():
        assert len(frames) == 45
        s = frames[5:22]
        p = params[key,v]
        floor = float(p['floor'])
        ratio = float(p['mono_ratio'])
        result = dict(spectrum=mean(x['error'] for x in frames[:22]),
                      attack=mean(x['error'] for x in frames[:2]),
                      sustain=mean(x['error'] for x in s),
                      stereo_error=mean(x['stereo_error'] for x in frames[:22]),
                      stereo_tail=mean(x['stereo_error'] for x in s),
                      shape=mean(x['shape'] for x in s),
                      pooled=math.sqrt(sum((x['error']*max(1,x['reference']))**2 for x in s) /
                                       sum(x['reference']**2 for x in s)),
                      floor20=mean(x['error']*max(1,x['reference']) /
                                   max(1,x['reference'],10*floor) for x in s),
                      min_snr=db(min(x['reference'] for x in s)/floor) if floor else None,
                      level_bias=mean(db(x['level']/x['reference']) for x in s))
        if stage == 'combined' and not validation:
            original = base.pop((key,v,solver))
            for col in ('spectrum','attack','sustain','stereo_error'):
                assert abs(float(original[col])-result[col]) < 1e-7, (key,v,solver,col)
        if floor == 0:
            result['floor20'] = None
        if stage == 'mono':
            result['min_mix_db'] = min(db(x['level']*ratio/x['stereo']) for x in s)
            result['max_mix_db'] = max(db(x['level']*ratio/x['stereo']) for x in s)
        else:
            result.update(min_mix_db=None, max_mix_db=None)
        for col in ('level','h1','h2','h3','h4','stereo','stereo_h1'):
            values = [x[col] for x in frames]
            result[col+'_early'] = trend(values[2:10])[0]
            result[col+'_late'] = trend(values[10:22])[0]
            result[col+'_rate'], result[col+'_ripple'] = trend(values[5:22])
            result[col+'_drop'] = db(mean(values[18:22])/max(1e-15,mean(values[:2])))
        # Strict local minima of the fundamental band, through 1.4 seconds.
        for col in ('h1', 'stereo_h1'):
            y = [x[col] for x in frames]
            dips = [i for i in range(2, 32) if y[i-1] > y[i] < y[i+1]]
            for j in range(2):
                result[f'{col}_dip{j+1}_ms'] = ((dips[j]+1)*2048/48 if j < len(dips) else None)
            result[col+'_dip_db'] = db(y[dips[0]]/max(1e-15, y[0])) if dips else None
            if (paired or impedance or contact) and col == 'h1':
                result['h1_dip2_db'] = db(y[dips[1]]/max(1e-15, y[0])) if len(dips)>1 else None
        if contact or features:
            if solver == 'recording' or stage == 'bounded':
                with Path(__file__).with_name('joint-loss.csv').open() as f:
                    control = next(r for r in csv.DictReader(f)
                                   if (r['midi'], r['velocity'], r['solver'], r['stage']) ==
                                   (key, v, solver, stage))
                for col, value in result.items():
                    assert control[col] == ('' if value is None else f'{value:.7f}'), col
            result['h1_swell_db'] = db(frames[9]['h1']/frames[6]['h1'])
        if features:
            result.update(rate_error_hz=None, depth_error_db=None, phase_error_deg=None, beat_penalty=None)
            if solver != 'recording':
                f, d, p = features[key,v,solver,stage,'mono']
                freq, depth, phase = features[key,v,solver,stage,'model']
                rate_err, depth_err = abs(freq-f), abs(depth-d)
                angle = abs(math.remainder(phase-p, 2*math.pi))
                weight = min(1,d/3,depth/3)
                penalty = .05*(min(1, depth_err/6) + weight*(min(1,rate_err/2)+angle/math.pi))
                result.update(rate_error_hz=rate_err, depth_error_db=depth_err,
                              phase_error_deg=math.degrees(angle), beat_penalty=penalty)
        if 'envelope' in stages:
            result['envelope_rmse_db'] = None
            if solver != 'recording':
                ref = envelope(groups[key,v,'recording','mono'])
                result['envelope_rmse_db'] = math.sqrt(mean((a-b)**2 for a,b in zip(ref, envelope(frames))))
        total = sum(x['error'] for x in s)
        result['first_two_share'] = sum(x['error'] for x in s[:2])/total if total else None
        result['after_300ms'] = mean(x['error'] for x in s[2:])
        assert all(x is None or math.isfinite(x) for x in result.values())
        if stage in (control_id + '_zero', control_id + '_fit'):
            ref = 'contact' if stage.endswith('_fit') else 'bounded'
            with Path(__file__).with_name('g6-contact.csv').open() as f:
                saved = next(r for r in csv.DictReader(f) if (r['solver'],r['stage']) == (solver,ref))
            for col, value in result.items():
                assert saved[col] == ('' if value is None else f'{value:.7f}'), col
        yield [key,v,solver,stage], result
    assert not base


if __name__ == '__main__':
    rows = list(summarize(*sys.argv[1:]))
    writer = csv.writer(sys.stdout, lineterminator='\n')
    writer.writerow(['midi','velocity','solver','stage',*rows[0][1]])
    for key, result in rows:
        writer.writerow(key+['' if x is None else f'{x:.7f}' for x in result.values()])
