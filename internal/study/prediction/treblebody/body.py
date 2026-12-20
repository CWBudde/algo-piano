"""Measure treble impact spectra, shared decay and waveform repeatability."""
import argparse
import csv
from itertools import combinations, product
from pathlib import Path
import subprocess

import numpy as np


ROOT = Path(__file__).resolve().parent
KEYS = {81: "A5", 84: "C6", 88: "E6", 93: "A6", 98: "D7", 101: "F7"}
LEVELS = ("pp", "mf", "ff")
TAKES = list(product(KEYS, LEVELS))
RATE, SIZE, HOP = 48000, 4096, 2048
HZ = np.fft.rfftfreq(SIZE, 1/RATE)
PAD, SHIFT = 3840, 192
WINDOWS = (0, 4096, 10240, 24576, 46080)
PHASES = ("attack", "transition", "middle", "late")
LOW = [f"low_{i:02d}_db" for i in range(22)]
EDGES = (155, 300, 450, 520, 700)
MODES = ("filtered", "raw")


def db(power):
    return 10*np.log10(power)


def decode(file, highpass):
    filt = "highpass=f=155,highpass=f=155" if highpass else "anull"
    data = subprocess.check_output([
        "ffmpeg", "-v", "error", "-threads", "1", "-filter_threads", "1",
        "-i", file, "-t", "4", "-af", filt, "-ar", str(RATE), "-ac", "2",
        "-f", "f32le", "-"])
    return np.frombuffer(data, dtype="<f4").astype(float).reshape(-1, 2)


def onset(x):
    power = (x[:2*RATE].mean(axis=1).reshape(-1, 96)**2).mean(axis=1)
    runs = np.convolve(power >= .23**2*power.max(), np.ones(3), mode="valid")
    start = (np.flatnonzero(runs == 3)[0]-4)*96
    assert start >= SIZE and start+7*RATE//2 <= len(x)
    return start


def spectra(x):
    frames = np.lib.stride_tricks.sliding_window_view(x, SIZE, axis=0)[::HOP]
    z = np.fft.rfft(frames*np.hanning(SIZE), axis=-1)
    return (abs(z)**2).mean(axis=1)


def measure(x, start, key, level):
    strike = x[start:start+RATE]
    pre = spectra(x[start-SIZE:start])
    after = spectra(x[start+5*RATE//2:start+7*RATE//2])
    spec = spectra(strike)
    attack = spec[:2].mean(axis=0)
    low = spec[:, HZ < 700].sum(axis=1)
    norm = low[:2].mean()
    f0 = 440*2**((key-69)/12)
    fundamental = attack[abs(HZ-f0) < 80].sum()
    # Zero padding locates the broad maximum between FFT bins.
    z = np.fft.rfft(strike[:SIZE+HOP]*np.hanning(SIZE+HOP)[:, None], n=RATE, axis=0)
    peak = 150+np.argmax((abs(z[150:700])**2).sum(axis=1))
    # Cross-check the original 1.2 kHz band on the two critical takes.
    if level == "pp" and key in (98, 101):
        with (ROOT.parent/"multistart/soft-treble/source.csv").open() as f:
            original = [float(r["low"]) for r in csv.DictReader(f)
                        if int(r["key"]) == key and r["view"] == "power"]
        power = np.vstack((pre, spec, after))[:, HZ < 1200].sum(axis=1)
        np.testing.assert_allclose(power/np.mean(strike[:9600]**2), original, rtol=1e-9)
    return dict(key=key, level=level, start=start, peak_hz=peak,
                low_h1_db=db(norm/fundamental),
                pre_db=db(pre[:, HZ < 700].sum()/norm),
                after_db=db(after[:, HZ < 700].sum(axis=1).mean()/norm),
                **dict(zip(LOW, db(low/norm), strict=True)))


def bands(x, start, key, level, mode):
    p = spectra(x[start:start+RATE])
    groups = [p[:2], p[2:5], p[5:12], p[12:], spectra(x[start+5*RATE//2:start+7*RATE//2])]
    for window, frames in zip((*PHASES, "after"), groups):
        shares = [frames[:, (HZ >= a) & (HZ < b)].sum() for a, b in zip(EDGES, EDGES[1:])]
        yield dict(key=key, level=level, mode=mode, window=window,
                   **{f"from_{a}": s/sum(shares) for a, s in zip(EDGES[:-1], shares)})


def bandpass(x):
    """Apply a centred 155–700 Hz FIR with finite time support."""
    q = np.arange(-1200, 1201)
    def lowpass(f):
        return 2*f/RATE*np.sinc(2*f/RATE*q)
    h = (lowpass(700)-lowpass(155))*np.blackman(len(q))
    n = 1 << (len(x)+len(h)-2).bit_length()
    y = np.fft.irfft(np.fft.rfft(x, n=n, axis=0)*np.fft.rfft(h, n=n)[:, None], axis=0)
    return y[1200:1200+len(x)]


def compare(x, y):
    """Use one delay and a common gain across the two microphones."""
    a, b = PAD, PAD+WINDOWS[1]
    ref = x[a:b]
    test = y[a-SHIFT:b+SHIFT]
    n = 2*SIZE
    z = np.fft.rfft(ref, n=n, axis=0).conj()*np.fft.rfft(test, n=n, axis=0)
    dot = np.fft.irfft(z.sum(axis=1), n=n)[:2*SHIFT+1]
    energy = np.r_[0, np.cumsum((test**2).sum(axis=1))]
    lag = int(np.argmax(dot/np.sqrt(energy[SIZE:]-energy[:-SIZE])))-SHIFT
    values = []
    for i, j in zip(WINDOWS, WINDOWS[1:]):
        p, q = x[a+i:a+j], y[a+i+lag:a+j+lag]
        values.append((p*q).sum()/np.sqrt((p*p).sum()*(q*q).sum()))
    return lag, *values


def pairings():
    for a, b in combinations(TAKES, 2):
        if a[0] == b[0] or a[1] == b[1]:
            yield a, b


def extract(iowa, central, folder):
    strikes, pairs, shares, tracks = [], [], [], {}
    for key, level in TAKES:
        path = iowa/f"Piano.{level}.{KEYS[key]}.aiff"
        if key == 81 and central:
            path = central/f"I81-{LEVELS.index(level)}.aiff"
        x = decode(path, True)
        start = onset(x)
        strikes.append(measure(x, start, key, level))
        for mode, source in (("filtered", x), ("raw", decode(path, False))):
            tracks[mode, (key, level)] = bandpass(source)[start-PAD:start+RATE]
            shares.extend(bands(source, start, key, level, mode))
    for a, b in pairings():
        row = dict(key1=a[0], level1=a[1], key2=b[0], level2=b[1])
        for mode in MODES:
            lag, *r = compare(tracks[mode, a], tracks[mode, b])
            row[f"{mode}_lag"] = lag
            row.update({f"{mode}_{col}": value for col, value in zip(PHASES, r)})
        pairs.append(row)
    for name, rows in (("strikes", strikes), ("pairs", pairs), ("bands", shares)):
        with (folder/f"{name}.csv").open("x", newline="") as f:
            writer = csv.DictWriter(f, fieldnames=rows[0], lineterminator="\n")
            writer.writeheader()
            writer.writerows(rows)


def load(folder):
    def read(name):
        with (folder/f"{name}.csv").open() as f:
            return list(csv.DictReader(f))
    return read("strikes"), read("pairs"), read("bands")


def verify(strikes, pairs, shares):
    assert [(int(r["key"]), r["level"]) for r in strikes] == TAKES
    assert [((int(r["key1"]), r["level1"]), (int(r["key2"]), r["level2"]))
            for r in pairs] == list(pairings())
    for r in strikes:
        assert 150 <= int(r["peak_hz"]) < 700 and int(r["start"]) >= SIZE
        assert np.isfinite([float(r[k]) for k in (*LOW, "low_h1_db", "pre_db", "after_db")]).all()
        assert max(float(r[k]) for k in ("pre_db", "after_db")) < 0
        assert abs(sum(10**(float(r[k])/10) for k in LOW[:2])-2) < 1e-9
    for r in pairs:
        for mode in MODES:
            assert abs(int(r[f"{mode}_lag"])) <= SHIFT
            assert all(-1 <= float(r[f"{mode}_{c}"]) <= 1 for c in PHASES)
    assert [(int(r["key"]), r["level"], r["mode"], r["window"]) for r in shares] == list(
        product(KEYS, LEVELS, MODES, (*PHASES, "after")))
    for r in shares:
        weights = [float(r[f"from_{a}"]) for a in EDGES[:-1]]
        assert min(weights) >= 0 and abs(sum(weights)-1) < 1e-10


def fit(y, floor, cap):
    """Return all-key fit and errors on each left-out key, conditional on its floor."""
    def curve(t):
        p = 10**(-6*np.arange(y.shape[1])*HOP/RATE/t[:, None])
        return p/p[:, :2].mean(axis=1)[:, None]
    if cap == 0:
        t = np.arange(10, 601)/100
        grid = np.column_stack((t, np.zeros((len(t), 2))))
        curves = curve(t)
    else:
        grid = np.array(list(product(np.arange(20, 66)/100,
                                     np.arange(70, round(cap*100)+1, 5)/100,
                                     np.arange(-40, 0))))
        fast, slow, gain = grid.T
        w = 10**(gain[:, None]/10)
        curves = (1-w)*curve(fast)+w*curve(slow)
    scores = []
    for n in range(0, len(curves), 512):
        pred = curves[n:n+512, None, :]*(1-floor[:, None])+floor[:, None]
        err = abs(db(pred)-db(y)).mean(axis=2)
        scores.append(err.reshape(len(err), len(KEYS), len(LEVELS)).mean(axis=2))
    scores = np.concatenate(scores)
    losses = scores.mean(axis=1)
    best = losses.argmin()
    training = scores.sum(axis=1)[:, None]-scores
    return grid[best], losses[best], scores[training.argmin(axis=0), np.arange(len(KEYS))]


def report(strikes, pairs, shares):
    verify(strikes, pairs, shares)
    for r in strikes:
        print(r["key"], r["level"], r["peak_hz"], "Hz, low/H1, pre, after, transition, middle, late dB",
              *np.round([float(r[k]) for k in ("low_h1_db", "pre_db", "after_db")], 2),
              *[round(db(np.mean([10**(float(r[k])/10) for k in LOW[a:b]])), 2)
                for a, b in ((2, 5), (5, 12), (12, 22))])
    for mode in MODES:
        for level in (*LEVELS, "all"):
            weights = [[float(r[f"from_{a}"]) for a in EDGES[:-1]] for r in shares
                       if r["mode"] == mode and level in (r["level"], "all")]
            print(mode, level, "band shares per window through after (%)")
            print(np.round(100*np.array(weights).reshape(-1, 5, 4).mean(axis=0), 1))
        for group, pick in (("same", lambda d: d == 0), ("near", lambda d: 0 < d <= 5),
                            ("far", lambda d: d > 5)):
            rows = [[float(r[f"{mode}_{c}"]) for c in PHASES] for r in pairs
                    if pick(int(r["key2"])-int(r["key1"]))]
            print(mode, group, len(rows), "pairs, median r", np.round(np.median(rows, axis=0), 3))
    y = 10**(np.array([[float(r[c]) for c in LOW] for r in strikes])/10)
    floor = 10**(np.array([float(r["after_db"]) for r in strikes])/10)
    for frames, use in ((12, True), (12, False), (22, True)):
        for cap in (0, .85, 6):
            pars, error, held = fit(y[:, :frames], floor*use, cap)
            print(frames, "frames, floor", use, "cap", cap, "fit", pars,
                  "dB MAE all, held mean and each", round(error, 3),
                  round(held.mean(), 3), np.round(held, 3))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--iowa", type=Path)
    parser.add_argument("--central", type=Path)
    parser.add_argument("--out", type=Path)
    args = parser.parse_args()
    if bool(args.iowa) != bool(args.out) or (args.central and not args.iowa):
        parser.error("Use --iowa and --out together, optionally adding --central")
    if args.iowa:
        extract(args.iowa, args.central, args.out)
    report(*load(args.out or ROOT))
