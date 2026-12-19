"""Pack the fitted notes required by the web keyboard."""
from pathlib import Path
import base64, json, os, gzip, sys, struct
import numpy as np

root = Path(os.environ.get("KEYS_STUDY", Path.home()/".cache/keys-study")).resolve()
os.chdir(root)
sys.path.insert(0, str(root))
from demo import banks, releases, keyoff, rel, near, read, rms
from action import pedal

out = Path(os.environ.get('KEYS_BANK_OUTPUT', root/'keyboard-web'/'banks'))
out.mkdir(parents=True, exist_ok=True)
sounds = ['cp80','pianet','wurlitzer','harpsi-french','harpsi-english-normal',
          'harpsi-english-lute','harpsi-italian-stop1','harpsi-unk']

def pcm(a):
    assert np.isfinite(a).all()
    return base64.b64encode(a.astype('<f4').tobytes()).decode()

def modal(s, p, k, v, n):
    if s.startswith('harpsi-'):
        data = gzip.decompress((root/'research/modal/banks'/(p.name+'.gz')).read_bytes())
        assert struct.unpack_from('<4sI', data) == (b'MOD2', n)
        return dict(mod2=base64.b64encode(data).decode())
    poles, velocities = modal_bank[str(k)]
    i = velocities.index(v)
    params = [[t['Hz'],t['Rate'],t['X'][i],t['Y'][i]] for t in poles]
    result = dict(poles=params)
    if s == 'cp80':
        result['attack'] = pcm(read('cpattack/'+p.name+'144')[:6144])
    return result

def feedback(row):
    poles = np.frombuffer(bytes.fromhex(row['coeff']),'<f4').reshape(-1,4)
    return dict(delay=row['D'], count=row['count'], poles=poles.tolist())

def wave(s, p, k, v, n):
    if s.startswith('harpsi-'):
        pair = dwg_bank['rows'][p.name]
        assert pair['strike']['samples'] == n
        strike = read(root/'research/harp26/treble/selected'/p.name)
        result = dict(**feedback(pair['strike']), attack=pcm(strike[:6144]))
        if pair['sustain']:
            assert pair['sustain']['samples'] == n
            # The sustain was fitted relative to the opening 200 ms RMS.
            result['sustain'] = dict(**feedback(pair['sustain']), scale=rms(strike[:9600]),
                                     start=dwg_bank['start'], fade=dwg_bank['fade'])
        return result
    row = dwg_bank[p.name]
    assert row['samples'] == n
    level = row['quarter_db']
    a = read('dwg/'+p.name+'.play')[:6144]
    # The worker applies level correction after the transient.
    if level:
        a /= 10**(np.interp(np.arange(len(a)),np.arange(len(level))*4800,level)/80)
    return dict(loop=row['loop'], level=level, attack=pcm(a))

def write_bank(model, sound, rows, actions, **extra):
    data = json.dumps(dict(model=model,sound=sound,rows=rows,actions=actions,**extra),allow_nan=False,separators=(',',':'))
    target = out/(model+'-'+sound+'.bank')
    target.with_suffix('.tmp').write_bytes(gzip.compress(data.encode(),compresslevel=2,mtime=0))
    target.with_suffix('.tmp').replace(target)
    print(target.name,len(rows),target.stat().st_size,flush=True)

def compact_path(sound):
    if sound == 'harpsi-french':
        return Path('french/french.bin.gz')
    if sound == 'harpsi-english-lute':
        return Path('lute/lute.bin.gz')
    setting = json.loads(Path('banks',sound+'.json').read_text())['m']
    return Path('banks',sound+setting+'.bin.gz')

combined_only = '--combined-only' in sys.argv
for s in sounds:
    harp = s.startswith('harpsi-')
    if combined_only and not harp:
        continue
    keys = range(48,84)
    velocities = sorted({v for k,v in banks[s]})
    roots = sorted({near(s,n,v) for n in keys for v in velocities})
    # Key-off and pedal kernels use the same fitted/synthetic voices as the study.
    actions = {}
    if s in releases:
        for n in keys:
            actions[n] = pcm(keyoff(s,n,'144') if harp else rel(s,n,'144'))
    if s in ('cp80','wurlitzer'):
        for down in (False,True):
            actions[int(down)] = pcm(pedal(s,down,int(down)))
    if not combined_only and s != 'wurlitzer':
        compact_actions = {n:pcm(keyoff(s,n,'compact')) for n in keys} if harp else actions
        payload = base64.b64encode(compact_path(s).read_bytes()).decode()
        write_bank('compact',s,[],compact_actions,compact=payload)
    if '--compact-only' in sys.argv:
        continue
    directory = 'research/harp26/decay26/' if harp else 'dwg/'
    suffix = '.json.gz' if harp else '.dwg.json.gz'
    dwg_bank = json.loads(gzip.decompress(Path(directory+s+suffix).read_bytes()))
    if not harp:
        modal_bank = json.loads(gzip.decompress(Path('banks/'+s+'.modal.json.gz').read_bytes()))
    for model,encode in [('modal',modal), ('dwg',wave)]:
        if (combined_only or s == 'wurlitzer') and model == 'modal':
            continue
        rows = []
        for k,v in roots:
            p = Path(banks[s][k,v])
            n = p.stat().st_size//4
            rows.append(dict(key=k,velocity=v,n=n,**encode(s,p,k,v,n)))
        write_bank(model,s,rows,actions)
