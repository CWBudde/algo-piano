"""Score raw study renders. Arguments: output directory and five prepared recording directories."""
from pathlib import Path
import sys
import wave
import numpy as np

root = Path(sys.argv[1])
sounds = ["steinway", "salamander", "kawai-grand", "meta-upright", "yamaha-c3"]
models = ["dwg", "modal"]
paths = dict(zip(sounds, map(Path, sys.argv[2:]), strict=True))


def read(name):
    return np.fromfile(root / (name + ".f32"), "<f4").astype(float)


def db(x):
    return 10 * np.log10(np.mean(x*x) + 1e-24)


def features(x):
    x = x / np.sqrt(np.mean(x[:9600]**2))
    frames = np.lib.stride_tricks.sliding_window_view(x, 4096)[::1024]
    spectrum = np.sqrt(abs(np.fft.rfft(frames*np.hanning(4096))))
    return spectrum, db(x[48000:]), db(x[:960])


def reference(note, layer):
    with wave.open(str(paths[sound] / f"I{note}-{layer}.wav")) as w:
        assert w.getframerate() == 48000 and w.getnchannels() == 1
        return features(np.frombuffer(w.readframes(96000), "<i2").astype(float))


def metric(y, ref):
    s, tail, attack = features(y)
    return np.array([np.sqrt(np.mean((s-ref[0])**2)/np.mean(ref[0]**2)),
                     abs(tail-ref[1]), abs(attack-ref[2])])


for sound in sounds:
    for m in models:
        prefix = f"{m}-{sound}-"
        fresh = (root / (prefix+"passive-49-0.f32")).exists()
        if fresh or (root / (prefix+"passive-48-0.f32")).exists():
            notes = [49, 54, 58, 62, 69, 74, 79, 82] if fresh else [48, 55, 60, 67, 72, 81]
            layers = [0, 1, 2] if fresh else [0, 2]
            for mode in ["parallel", "passive"]:
                errors = [metric(read(f"{prefix}{mode}-{n}-{v}"), reference(n, v))
                          for n in notes for v in layers]
                print(m, sound, mode, np.round(np.mean(errors, axis=0), 5))
            continue
        target = db(read(prefix+"0-1-tail"))
        notes = [52, 64, 76]
        refs = [reference(n, 1) for n in notes]
        trials = []
        for k in [.0006, .0012, .0024, .0048]:
            rows = []
            for scale in [.6, .8, 1, 1.2, 1.5, 2]:
                path = f"{prefix}{k}-{scale}-"
                errors = [metric(read(path+str(n)), ref) for n, ref in zip(notes, refs)]
                rows.append([*np.dot(errors, [20, 1, .5]), db(read(path+"tail"))])
            for lo in [.6, .8, 1, 1.2, 1.5, 2]:
                for hi in [.6, .8, 1, 1.2, 1.5, 2]:
                    def at(i, n):
                        loss = lo+(hi-lo)*(n-36)/48
                        return np.interp(loss, [.6, .8, 1, 1.2, 1.5, 2], np.array(rows)[:, i])
                    score = sum(at(i, n) for i, n in enumerate(notes))
                    score += .5*abs(at(3, 48)-target) + abs(hi-lo)
                    trials.append((score, k, lo, hi))
        print(m, sound, min(trials))
