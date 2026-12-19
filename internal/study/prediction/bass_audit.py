"""Audit original Meta WAVs against the prediction pilot. Requires NumPy and FFmpeg."""
import csv
import hashlib
from pathlib import Path
import subprocess
import sys
import zipfile

import numpy as np

RATE = 48000
GRID = (32, 56, 80, 127)
NAMES = "C Cs D Ds E F Fs G Gs A As B".split()


def db(power):
    return 10 * np.log10(np.maximum(1e-30, power))


def energy(x):
    return db(np.mean(x*x))


def power(x):
    return sum(abs(np.fft.rfft(x[i:i+4096] * np.hanning(4096)))[:1024]**2
               for i in (0, 2048))


def brightness(x):
    p = power(x)
    return db(p[171:].sum()/p.sum())


def read(path, *filters):
    data = subprocess.check_output(["ffmpeg", "-v", "error", "-threads", "1",
        "-filter_threads", "1", "-i", str(path), "-t", "4", *filters, "-f", "f32le", "-"])
    return np.frombuffer(data, "<f4").astype(float)


def pitch(x, midi):
    # Score the first 12 stretched partials on an independent, pooled grid.
    spectrum = np.abs(np.fft.rfft(x[:, :RATE]*np.hanning(RATE), n=RATE*8))**2
    spectrum = (spectrum/spectrum.sum(axis=1, keepdims=True)).mean(axis=0)
    f = 440*2**((midi-69)/12 + np.arange(-45, 45.01, .25)/1200)
    b = np.geomspace(.000005, .005, 181)
    n = np.arange(1, 13)
    peaks = f[:, None, None]*n*np.sqrt((1+b[:, None]*n*n)/(1+b[:, None]))
    score = np.sqrt(spectrum[np.rint(peaks*8).astype(int)]).sum(axis=2)
    i, j = np.unravel_index(score.argmax(), score.shape)
    return f[i], b[j]


def audit(path, ref, midi, v, f, b):
    stereo = read(path).reshape(-1, 2)
    cutoff = min(155, 155*2**(midi//12-5))
    filtered = read(path, "-af", f"highpass=f={cutoff},highpass=f={cutoff}", "-ac", "1")
    levels = (filtered[:96000].reshape(-1, 96)**2).mean(axis=1)
    loud = levels >= levels.max()*.23**2
    onset = np.flatnonzero(loud[:-2] & loud[1:-1] & loud[2:])[0]
    start = max(0, onset-4)*96
    error = np.max(abs(ref-filtered[start:start+96000]))
    assert error < 1e-6, (path, error)
    left, right = stereo[start:start+96000].T
    mid = (left+right)/2
    p = power(ref)
    high = p[171:]
    # Inspect stereo summing around the first three partials over one second.
    lr = np.fft.rfft(np.stack([left[:RATE], right[:RATE]])*np.hanning(RATE))
    def stereo_loss(n):
        k = round(f*n*np.sqrt((1+b*n*n)/(1+b)))
        l, r = lr[:, k-4:k+5]
        return db(np.sum(abs(l+r)**2)/(2*np.sum(abs(l)**2+abs(r)**2)))
    def partial(x, n):
        hz = f*n*np.sqrt((1+b*n*n)/(1+b))
        spec = abs(np.fft.rfft(x[:RATE]*np.hanning(RATE)))**2
        k = round(hz)
        return db(spec[k-4:k+5].sum()/spec[:12000].sum())
    def high_level(x):
        # Normalize the integrated high band to the Hann window energy.
        return db(power(x)[171:].sum()/(4096*np.sum(np.hanning(4096)**2)))
    def longest_zero(x):
        return np.diff(np.r_[-1, np.flatnonzero(x!=0), len(x)]).max()-1
    result = dict(midi=midi, velocity=v, hz=f, B=b, start_ms=start/48,
        peak_dbfs=db(np.max(abs(stereo))**2), level_dbfs=energy(ref[:9600]),
        left=brightness(left), right=brightness(right), mono=brightness(mid),
        prepared=brightness(ref), delay_8ms=brightness(ref[384:]),
        delay_32ms=brightness(ref[1536:]), sustain=brightness(ref[12000:]),
        late=brightness(ref[36000:]), stereo_high_loss=db(2*power(mid)[171:].sum()/
            (power(left)[171:].sum()+power(right)[171:].sum())),
        strongest_high_hz=(171+high.argmax())*RATE/4096,
        high_dbfs=high_level(ref), left_high=high_level(left), right_high=high_level(right),
        h1=partial(ref, 1), h2=partial(ref, 2), h3=partial(ref, 3),
        h2_left=partial(left, 2), h2_right=partial(right, 2),
        mono_loss_h1=stereo_loss(1), mono_loss_h2=stereo_loss(2), mono_loss_h3=stereo_loss(3),
        zeros=max(longest_zero(left[960:]), longest_zero(right[960:])),
        line_10413=db(abs(np.fft.rfft(ref[:RATE]*np.hanning(RATE))[10413]*4/RATE)**2),
        decay_db=energy(ref[36000:45600])-energy(ref[:9600]))
    return {k: int(z) if k in ("midi","velocity","zeros") else round(float(z),8) for k,z in result.items()}


def main(directory, prepared, archive):
    with open(archive, "rb") as stream:
        assert hashlib.file_digest(stream, "sha256").hexdigest() == "0536f29ea2342fe63571d3031e9c8edde2558f6abf7f31ebc866dee3a635bf60"
    data = np.load(prepared).astype(float)
    writer = None
    with zipfile.ZipFile(archive) as wavs:
        for midi in range(31, 53):
            if midi == 36:
                continue  # reserved for validation
            layers = data[midi-21]
            f, b = pitch(layers, midi)
            for i, velocity in enumerate(GRID):
                path = Path(directory)/f"INSPiano_Vel0{i+1}_{NAMES[midi%12]}{midi//12-1}_01.wav"
                assert wavs.read(path.name) == path.read_bytes()
                row = audit(path, layers[i], midi, velocity, f, b)
                if writer is None:
                    writer = csv.DictWriter(sys.stdout, fieldnames=row, lineterminator="\n")
                    writer.writeheader()
                writer.writerow(row)


if __name__ == "__main__":
    main(*sys.argv[1:])
