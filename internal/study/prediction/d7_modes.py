"""Look for D7 ring-down components in other Iowa Steinway strikes."""
import argparse
import hashlib
import json
from pathlib import Path

import numpy as np

from contact_geometry import treble_audio, treble_start

NEIGHBORS = ("Db7", "Eb7", "C7", "E7", "B6", "F7")
TRAIN = tuple((k, l) for k in NEIGHBORS for l in ("mf", "ff"))
LAYERS = ("pp", "mf", "ff")
CENTER = 2375
RATE = 48000
BASE_RATE = 200
HALF = 2880
# At 200 Hz, observations centred on 100..395 ms and 520..895 ms
# have disjoint 120 ms FIR footprints, even at their endpoints.
PREFIX = 60
FUTURE = 84


def baseband(x, center):
    n = np.arange(-HALF, HALF+1)
    h = np.sinc(2*45*n/RATE)*np.blackman(len(n))
    kernel = h/h.sum()*np.exp(-2j*np.pi*center*n/RATE)
    centers = np.arange(20, 180)*(RATE//BASE_RATE)
    windows = np.lib.stride_tricks.sliding_window_view(x, len(kernel), axis=0)
    y = windows[centers-HALF] @ kernel
    return y*np.exp(-2j*np.pi*center*centers[:, None]/RATE)


def stack(data, takes):
    # One weight per strike. The two microphones keep their relative gain.
    return np.hstack([data[t]/np.linalg.norm(data[t]) for t in takes])


def windows(y, span):
    return np.lib.stride_tricks.sliding_window_view(y, span, axis=0).reshape(-1, span).T


def lower_bounds(y, span=64):
    # r damped complex exponentials give a delay matrix of rank at most r.
    # Each input error occurs in at most span columns. Even the optimal
    # rank-r matrix leaves the tail of the singular values as residual.
    s = np.linalg.svd(windows(y, span), compute_uv=False)
    return {str(r): np.linalg.norm(s[r:])/(np.sqrt(span)*np.linalg.norm(y)) for r in range(1, 7)}


def poles(y, order, span=64):
    """ESPRIT on all channel/take delay vectors. One step is 5 ms."""
    a = windows(y, span)
    _, u = np.linalg.eigh(a @ a.conj().T)
    q = u[:, -order:]
    shift = np.linalg.lstsq(q[:-1], q[1:], rcond=None)[0]
    z = BASE_RATE*np.log(np.linalg.eigvals(shift))
    return z[np.argsort(z.imag)]


def basis(z, length):
    return np.exp(np.arange(length)[:, None]*z[None, :]/BASE_RATE)


def solve(x, y):
    return np.linalg.lstsq(x, y, rcond=None)[0]


def relative(y, pred):
    return np.linalg.norm(y-pred)/np.linalg.norm(y)


def response(z, y):
    # Complex right/left ratios, allowing an arbitrary complex drive per take.
    gains = solve(basis(z, len(y)), y)
    pairs = gains.reshape(len(z), -1, 2)
    _, s, v = np.linalg.svd(pairs, full_matrices=False)
    return v[:, 0], s[:, 0]**2/(s**2).sum(axis=1)


def measure(z, y, stereo=None):
    """Full and future projections see their targets. Only forecast is blind."""
    x = basis(z, len(y))
    if stereo is not None:
        x = x[:, None, :]*stereo.T[None, :, :]
        y = y[:, :, None]

    def rows(a):
        return a.reshape(-1, a.shape[-1])

    def residual(fit, score):
        coeff = solve(rows(x[fit]), rows(y[fit]))
        return relative(rows(y[score]), rows(x[score]) @ coeff)

    full, prefix, future = slice(None), slice(PREFIX), slice(FUTURE, None)
    return {"projection": residual(full, full), "forecast": residual(prefix, future),
            "future_floor": residual(future, future)}


def frequencies(z, center=CENTER):
    return center+z.imag/(2*np.pi)


def equal_split(z):
    # Group adjacent pairs and impose a common separation in cents,
    # leaving their geometric centres and all six decay rates unchanged.
    logs = np.log(frequencies(z).reshape(3, 2))
    step = (logs[:, 1]-logs[:, 0]).mean()
    hz = np.exp(logs.mean(axis=1)[:, None]+np.array([-.5, .5])*step)
    return z.real+2j*np.pi*(hz.ravel()-CENTER)


def describe(z, y):
    v, fraction = response(z, y)
    ratio = v[:, 1]/v[:, 0]
    return {"hz": frequencies(z), "decay_per_s": -z.real,
            "right_over_left_db": 20*np.log10(abs(ratio)),
            "right_minus_left_degrees": np.angle(ratio, deg=True),
            "stereo_fraction": fraction}


def controls(data, center):
    # Exclude both dynamics of the tested neighbor. No D7 here.
    training = stack(data, TRAIN)
    result = {}
    for r in (3, 6):
        z = poles(training, r)
        errors = []
        for k in NEIGHBORS:
            other = stack(data, [t for t in TRAIN if t[0] != k])
            trial = poles(other, r)
            errors.append(measure(trial, data[k, "ff"])["projection"])
        result[str(r)] = {"hz": frequencies(z, center), "decay_per_s": -z.real,
                          "ff_projection": errors, "median": np.median(errors)}
    return result


def power(x, start_ms):
    n = 19200
    i = start_ms*48
    y = x[i:i+n]*np.hanning(n)[:, None]
    return (abs(np.fft.rfft(y, n=480000, axis=0))**2).sum(axis=1)


def strongest(p, lo, hi, count):
    pk = np.flatnonzero((p[1:-1] > p[:-2]) & (p[1:-1] > p[2:]))+1
    pk = pk[(pk >= lo*10) & (pk <= hi*10)]
    return pk[np.argsort(-p[pk])][:count]


def spectrum_check(x):
    p, tail = power(x, 0), power(x, 2500)
    band = slice(23510, 23991)
    return {"peak_hz": strongest(p, 2335, 2405, 3)/10,
            "d7_over_tail_db": 10*np.log10(p[band].sum()/tail[band].sum()),
            "d7_over_main_db": 10*np.log10(p[band].max()/p[12000:34000].max())}


def second_partial(audio, z):
    # Exploratory check. The mf correspondence was noticed on inspection.
    centers = np.exp(np.log(frequencies(z).reshape(3, 2)).mean(axis=1))
    out = {}
    for layer in LAYERS:
        x = audio["D7", layer]
        p, tail = power(x, 0), power(x, 2500)
        peaks = strongest(p, 4720, 4900, 5)
        out[layer] = {"hz": peaks/10, "rel_db": 10*np.log10(p[peaks]/p[peaks[0]]),
                      "over_max_tail_db": 10*np.log10(p[peaks]/tail[47200:49001].max())}
    target = np.sort(out["mf"]["hz"][:3])
    ratio = centers @ target/(centers @ centers)
    pred = ratio*centers
    for layer in LAYERS:
        d = out[layer]["hz"][:, None]-pred[None, :]
        out[layer]["nearest_of_three_hz_error"] = d[:3][np.argmin(abs(d[:3]), axis=0), np.arange(3)]
    u = (ratio/2)**2
    return {"centers": centers, "ratio": ratio, "B": (u-1)/(4-u), "predicted_hz": pred, "strikes": out}


def investigate(directory):
    audio, result = {}, {"inputs": {}, "controls": {}, "order": {}, "stereo": {}}
    for key, layer in TRAIN+tuple(("D7", l) for l in LAYERS):
        path = directory / f"Piano.{layer}.{key}.aiff"
        start = treble_start(treble_audio(path, filtered=True))
        x = treble_audio(path, filtered=False)[start:]
        assert len(x) >= 3*RATE and np.isfinite(x).all()
        audio[key, layer] = x
        result["inputs"][path.name] = {"sha256": hashlib.sha256(path.read_bytes()).hexdigest(),
                                      "start_ms": start/48, **spectrum_check(x)}
    def demodulate(center):
        return {t: baseband(x, center) for t, x in audio.items()}

    data = demodulate(CENTER)
    result["controls"][str(CENTER)] = controls(data, CENTER)
    for center in (2310, 2445):
        result["controls"][str(center)] = controls(demodulate(center), center)

    y = stack(data, TRAIN)

    def evaluate(z, v=None):
        return {l: measure(z, data["D7", l], v) for l in LAYERS}

    for r in range(1, 11):
        z = poles(y, r)
        result["order"][str(r)] = {"hz": frequencies(z), "decay_per_s": -z.real, "D7": evaluate(z)}
    z = poles(y, 6)
    result["neighbors"] = describe(z, y)
    result["sensitivity"] = {str(span): frequencies(poles(y, 6, span)) for span in (48, 80)}
    result["D7_only"] = {}
    for l in (*LAYERS, "all"):
        d = stack(data, [("D7", v) for v in LAYERS if l in (v, "all")])
        local = poles(d, 6)
        result["D7_only"][l] = {**describe(local, d), "projection": measure(local, d)["projection"],
                                "lower_bounds": lower_bounds(d)}
    common = np.linalg.svd(y.reshape(-1, 2), full_matrices=False)[2][0]
    result["stereo"]["single_ratio"] = evaluate(z, np.tile(common, (6, 1)))
    result["stereo"]["per_mode"] = evaluate(z, response(z, y)[0])
    paired = equal_split(z)
    result["equal_split"] = {"hz": frequencies(paired), "D7": evaluate(paired)}
    result["H2"] = second_partial(audio, z)
    return result


def rounded(obj):
    if isinstance(obj, dict):
        return {k: rounded(v) for k, v in obj.items()}
    if isinstance(obj, (list, np.ndarray)):
        return [rounded(v) for v in obj]
    return obj if isinstance(obj, str) else round(float(obj), 6)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--iowa", required=True, type=Path, help="directory with Iowa stereo AIFF recordings")
    print(json.dumps(rounded(investigate(parser.parse_args().iowa)), allow_nan=False, indent=2))
