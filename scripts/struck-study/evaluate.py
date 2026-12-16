"""Measure fitted strikes and predict Rhodes layers 2 and 4 from 1, 3 and 5."""
import csv
import json
import subprocess
import wave
import numpy as np
from fit import root, here, sr, counts

# Midpoints of the no-crossfade SFZ velocity regions, softest first.
velocities = (24,60,84,103.5,119.5)


def strike(poles, velocity, bark=0., bark_db=0.):
    """Rhodes note-on only. Interpolate amplitudes and shortest-arc phases."""
    knots = velocities[::2]
    j = int(velocity > knots[1])
    a = np.clip((velocity-knots[j])/(knots[j+1]-knots[j]), 0, 1)
    z = np.array([np.array(p['X'])+1j*np.array(p['Y']) for p in poles])
    lo, hi = z[:,j], z[:,j+1]
    amp = (1-a)*abs(lo)+a*abs(hi)
    if bark or bark_db:
        # Keep low modes stable. Upper partials that bloom on harder hits
        # can grow in dB instead of leaking the loud strike into soft notes.
        weight = np.clip((np.array([p['Hz'] for p in poles])-500)/500,0,1)
        geometric = abs(lo)**(1-a)*abs(hi)**a
        amp += bark*weight*(abs(hi)>abs(lo))*(geometric-amp)
        drive = np.clip((velocity-knots[1])/(knots[2]-knots[1]),0,1)**2
        amp *= 10**(bark_db*drive*weight/20)
    return amp*np.exp(1j*(np.angle(lo)+a*np.angle(hi*lo.conj())))


def render(name,key,count):
    data = json.loads((root/name/f'{key}-{count}.json').read_text())
    if name == 'train':
        poles = data['Poles']
        predicted = np.array([strike(poles,v,b) for v in velocities[1::2] for b in (0,1)])
        for p,z in zip(poles,predicted.T):
            p.update(X=z.real.tolist(),Y=z.imag.tolist())
    raw = subprocess.check_output([root/'render'],input=json.dumps(data).encode())
    return np.frombuffer(raw,'<f8').reshape(-1,10*sr)


def rms(x):
    return np.sqrt(np.mean(x*x))


def db(x):
    return 20*np.log10(max(x,1e-10))


def spectrum(x,n):
    frames = np.lib.stride_tricks.sliding_window_view(x,n)[::n//2]
    return abs(np.fft.rfft(frames*np.hanning(n)))


def errors(x,y):
    # Compare timbre and relative decay independently of sample normalization.
    x = x/rms(x[:9600])
    y = y/rms(y[:9600])
    stop = min(len(x),6*sr)
    a,b = [spectrum(z[:stop],2048) for z in (x,y)]
    spectral = 100*rms(a-b)/rms(a)
    attack = abs(db(rms(y[:2400])/rms(x[:2400])))
    def tail(start,end):
        s = slice(int(sr*start),int(sr*end))
        if len(x[s]) < sr//2 or db(rms(x[s])) < -60:
            return ''
        return abs(db(rms(y[s])/rms(x[s])))
    def upper(z):
        f = abs(np.fft.rfft(z[:4800]*np.hanning(4800)))**2
        return 10*np.log10(max(1e-12,f[100:].sum()/f.sum()))
    return spectral, attack, tail(3.5,6), tail(6,10), abs(upper(x)-upper(y))


def listen(path,x):
    x = x.copy()
    x[-2400:] *= np.linspace(1,0,2400)
    with wave.open(str(path) if hasattr(path, "__fspath__") else path,'wb') as w:
        w.setparams((1,2,sr,0,'NONE',''))
        w.writeframes(np.rint(x*32767).astype('<i2').tobytes())


def evaluate(name):
    folder = root/name
    out = root/'listen'
    out.mkdir(exist_ok=True)
    ref = root/'rhodes' if name=='train' else folder
    with (root/f'{name}.csv').open('w') as f:
        writer = csv.writer(f)
        writer.writerow(['group','key','layer','modes','spectral_pct','attack_db','tail_db','late_db','upper_db'])
        for key in sorted({int(p.name.split('-')[0]) for p in folder.glob('*-16.json')}):
            ys = {c:render(name,key,c) for c in counts}
            for i,path in enumerate(sorted((ref/'src').glob(f'I{key}-*.wav'))):
                if name=='train' and i%2==0:
                    continue
                x = np.fromfile(path,'<i2',offset=44).astype(float)[:10*sr]
                length = path.with_suffix(".length")
                if length.exists():
                    x = x[:int(length.read_text())]
                clips = {'ref':x}
                for c,batch in ys.items():
                    variants = [('plain',i-1),('bark',i)] if name=='train' else [(name,i)]
                    for group,j in variants:
                        y = batch[j][:len(x)]
                        writer.writerow([group,key,i+1,c,*errors(x,y)])
                        clips[f'{group}{c}'] = y
                # One common first-200-ms RMS target, with shared peak headroom.
                norm = {k:v/rms(v[:9600]) for k,v in clips.items()}
                gain = min(.12,.95/max(abs(v).max() for v in norm.values()))
                for k,v in norm.items():
                    listen(out/f'{name}-{key}-{i+1}-{k}.wav',gain*v)


if __name__ == '__main__':
    import sys
    subprocess.run(['go','build','-o',root/'render',here],check=True)
    for name in sys.argv[1:] or ['rhodes','train','hard','soft','bells','glock']:
        evaluate(name)
