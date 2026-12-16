#!/usr/bin/env python3
"""Offline Modal extrapolation. Run from the repository root."""

import csv
import gzip
import json
import subprocess
import sys
import wave
from pathlib import Path

import numpy as np

BANKS = Path("scripts/steinway-physical/full-range/banks")
STUDY = Path("out/pnc-dynamics/Disk2/banks/modal.json.gz")
KEYS = list(range(21, 109))
OBS = [57, 60, 64, 69, 72, 76]
V = [32, 80, 127]
NAMES = ["steinway", "salamander", "yamaha-c3", "kawai-grand", "meta-upright"]
MX = "mx100a"
CUTS = [1.5, 2.5, 4.5, 8.5, 16.5]


def load(path):
    with gzip.open(path) as f:
        return {int(k): v for k, v in json.load(f).items()}


def render(exe, bank, rate=48000, sweep=False):
    vel = list(range(1, 128)) if sweep else V
    jobs = [
        {
            "Model": "modal",
            "Note": k,
            "Key": v,
            "Rate": rate,
            "Samples": rate // 5 if sweep else rate,
            "Vel": vel,
            "RMS": sweep,
        }
        for k, v in bank.items()
    ]
    raw = subprocess.check_output(
        [exe], input=json.dumps(jobs, allow_nan=False).encode()
    )
    data = np.frombuffer(raw, "<f4").reshape(len(bank), len(vel), -1)
    assert np.isfinite(data).all()
    return data


def wav(folder, k, layer):
    with wave.open(str(folder / f"I{k}-{layer}.wav")) as f:
        assert (f.getframerate(), f.getnchannels(), f.getsampwidth()) == (48000, 1, 2)
        x = np.frombuffer(f.readframes(48000), "<i2").astype(float) / 32768
    return np.pad(x, (0, 48000 - len(x)))


def features(x, k):
    # Relative attack spectrum, then positive dB loss over 600 ms.
    pitch = 440 * 2 ** ((k - 69) / 12)
    early = x[:, :9600]
    power = abs(np.fft.rfft(early * np.hanning(9600)))[:, :2400] ** 2
    bands = np.searchsorted(CUTS, np.arange(2400) * 5 / pitch)
    p = np.stack([power[:, bands == b].sum(1) for b in range(6)], axis=1)
    spectrum = 10 * np.log10(p / p.sum(1, keepdims=True) + 1e-4)
    decay = 10 * np.log10(
        np.mean(early**2, 1) / (np.mean(x[:, 28800:38400] ** 2, 1) + 1e-14)
    )
    return np.column_stack((spectrum, decay))


def adapt(observed, donors, banks, upright=False):
    # Only the six observed rows enter the target side of this function.
    dist = {
        d: np.mean(abs(observed - np.stack([f[k] for k in OBS])))
        for d, f in donors.items()
    }
    donor = "meta-upright" if upright else min(dist, key=dist.get)
    offsets = {
        d: np.median(observed - np.stack([f[k] for k in OBS]), axis=0)
        for d, f in donors.items()
    }
    result = {}
    for k in KEYS:
        if k in OBS:
            continue
        # The ensemble predicts a trajectory, the donor supplies coherent
        # complex poles, tuning and unison structure at this exact pitch.
        predicted = np.median([f[k] + offsets[d] for d, f in donors.items()], axis=0)
        delta = predicted - donors[donor][k]
        weight = 0.65 * np.exp(-min(abs(k - j) for j in OBS) / 48)
        gains = 10 ** (np.clip(weight * delta[:, :6], -5, 5) / 20)
        loss = np.clip(
            1
            + weight
            * np.median(delta[:, 6])
            / max(6, np.median(donors[donor][k][:, 6])),
            0.75,
            1.3,
        )
        note = banks[donor][k]
        poles = []
        for p in note["Poles"]:
            b = np.searchsorted(CUTS, p["Hz"] / (440 * 2 ** ((k - 69) / 12)))
            poles.append(
                {
                    "Hz": p["Hz"],
                    "Rate": p["Rate"] * loss,
                    "X": (p["X"] * gains[:, b]).tolist(),
                    "Y": (p["Y"] * gains[:, b]).tolist(),
                }
            )
        result[k] = {"Poles": poles, "Corr": note["Corr"], "Shift": note["Shift"]}
    return donor, result


def calibrate(exe, bank, targets):
    for rate, field in [(48000, "Adjust"), (44100, "Adjust44")]:
        # Explicit unity prevents 44.1 kHz from inheriting the 48 kHz gain.
        for note in bank.values():
            note[field] = [1.0] * 128
        power = render(exe, bank, rate, True)[:, :, 0]
        assert np.all(power > 0)
        for k, gain in zip(bank, targets / np.sqrt(power)):
            bank[k][field] = [1.0, *gain.tolist()]
        check = render(exe, bank, rate, True)
        rms = np.sqrt(check[:, :, 0])
        step = np.min(20 * np.log10(rms[:, 1:] / rms[:, :-1]))
        error = np.max(abs(20 * np.log10(rms / targets)))
        peak = np.max(check[:, :, 1])
        print(
            rate,
            "minimum step dB, maximum error dB, peak",
            step,
            error,
            peak,
            flush=True,
        )
        assert step > 0 and error < 0.01 and peak < 1


def build(exe, profiles, banks, measured, folder):
    sparse = load(STUDY)
    assert sorted(sparse) == OBS
    donor, fitted = adapt(measured, profiles, banks, True)
    # Fold the prior study's velocity-band gains into the three anchor
    # excitations so this is a regular 144-pole Modal bank.
    for k, note in sparse.items():
        dynamics = note.pop("Dynamics")
        for p in note["Poles"]:
            band = min(
                11, max(0, int(p["Hz"] / (440 * 2 ** ((k - 69) / 12)) + 0.5) - 1)
            )
            for i, velocity in enumerate(V):
                for part in ("X", "Y"):
                    p[part][i] *= dynamics["Band"][velocity][band]
        fitted[k] = note
    bank = {k: fitted[k] for k in KEYS}
    # Preserve the measured dynamic curves. Transfer only the broad
    # register envelope of the upright, suppressing donor key irregularities.
    from scipy.interpolate import PchipInterpolator

    with open("out/pnc-study/Disk2/targets.csv") as f:
        rows = list(csv.DictReader(f))
    assert [(int(r["midi"]), int(r["velocity"])) for r in rows] == [
        (k, v) for k in OBS for v in [30, 60, 90]
    ]
    logs = np.log([float(r["attack_rms"]) for r in rows]).reshape(6, 3)
    v = np.arange(1, 128)
    curves = PchipInterpolator(V, logs, axis=1)(v.clip(32))
    meta = render(exe, {k: banks[donor][k] for k in KEYS}, sweep=True)
    env = np.log(meta[:, 79, 0]) / 2
    smooth = np.array([np.median(env[max(i - 6, 0) : i + 7]) for i in range(88)])
    smooth -= np.median(smooth[np.array(OBS) - 21])
    levels = np.median(curves, axis=0) + 0.5 * smooth[:, None]
    levels[np.array(OBS) - 21] = curves
    targets = np.exp(levels - levels.max()) * (3000 / 32768) * np.minimum(v / 32, 1)
    calibrate(exe, bank, targets)
    (folder / "modal.json.gz").write_bytes(
        gzip.compress(
            json.dumps(bank, separators=(",", ":"), allow_nan=False).encode(), mtime=0
        )
    )


def main():
    if len(sys.argv) != 3 or sys.argv[2] not in ("build", "validate"):
        sys.exit("usage: fit.py SCRATCH build|validate")
    folder = Path(sys.argv[1])
    exe = folder / "render"
    sources = json.loads((folder / "sources.json").read_text())
    banks, profiles = {}, {}
    for name in NAMES:
        suffix = "" if name == "steinway" else "-" + name
        banks[name] = load(BANKS / f"modal{suffix}.json.gz")
    recordings = {}
    for name, paths in sources.items():
        recordings[name] = {}
        profiles[name] = {}
        for k in OBS if name == MX else KEYS:
            folder_in = folder / Path(paths["middle" if 48 <= k <= 83 else "outer"])
            x = np.stack([wav(folder_in, k, i) for i in range(3)])
            recordings[name][k] = x
            profiles[name][k] = features(x, k)
    mx = profiles.pop(MX)
    if sys.argv[2] == "build":
        build(exe, profiles, banks, np.stack([mx[k] for k in OBS]), folder)
    else:
        validate(exe, profiles, banks, recordings, sources, folder)


def metrics(x, key):
    # Independent score: one-third octave energy over five 200 ms windows.
    x = x.astype(float)
    frames = x.reshape(3, 5, 9600)
    rms = np.sqrt(np.mean(frames**2, axis=2))
    frames = frames / rms[:, :1, None]
    power = abs(np.fft.rfft(frames * np.hanning(9600)))[:, :, 4:2400] ** 2
    bands = np.floor(3 * np.log2(np.arange(4, 2400) / 4)).astype(int)
    energy = np.add.reduceat(power, np.r_[0, np.where(np.diff(bands))[0] + 1], axis=2)
    return np.sqrt(energy), features(x, key)[:, -1]


def validate(exe, profiles, banks, recordings, sources, folder):
    rows = []
    for name in NAMES:
        donors = {d: profiles[d] for d in NAMES if d != name}
        donor, adapted = adapt(
            np.stack([profiles[name][k] for k in OBS]),
            donors,
            {d: banks[d] for d in donors},
        )
        roots = sources[name]["roots"]
        used = {(i, roots[str(k)][i]) for k in OBS for i in range(3)}
        keys = [
            k
            for k in adapted
            if all((i, r) not in used for i, r in enumerate(roots[str(k)]))
        ]
        reference = [metrics(recordings[name][k], k) for k in keys]
        scores = {}
        for label, bank in [
            ("donor", banks[donor]),
            ("adapted", adapted),
            ("full", banks[name]),
        ]:
            output = render(exe, {k: bank[k] for k in keys})
            errors = []
            for x, k, (spec, loss) in zip(output, keys, reference):
                y, decay = metrics(x, k)
                errors.append(
                    np.stack(
                        [
                            np.linalg.norm(spec - y, axis=(1, 2))
                            / np.linalg.norm(spec, axis=(1, 2)),
                            abs(loss - decay),
                        ],
                        axis=1,
                    )
                )
            scores[label] = np.array(errors)
        print(
            name,
            donor,
            len(keys),
            {label: s.mean(axis=(0, 1)) for label, s in scores.items()},
            flush=True,
        )
        for i, k in enumerate(keys):
            for j, v in enumerate(V):
                rows.append(
                    [
                        name,
                        donor,
                        k,
                        v,
                        roots[str(k)][j],
                        *(round(float(a), 6) for b in scores.values() for a in b[i, j]),
                    ]
                )
    with (folder / "validation.csv").open("w", newline="") as f:
        writer = csv.writer(f, lineterminator="\n")
        writer.writerow(
            [
                "target",
                "donor",
                "key",
                "velocity",
                "source_key",
                "baseline",
                "adapted",
                "full",
                "baseline_db",
                "adapted_db",
                "full_db",
            ]
        )
        for row in rows:
            writer.writerow(row[:5] + row[5::2] + row[6::2])


if __name__ == "__main__":
    main()
