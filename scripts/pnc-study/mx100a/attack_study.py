#!/usr/bin/env python3
"""Measure attack transfer without synthesizing or exporting a new instrument."""

import json
import subprocess
import sys
from pathlib import Path

import numpy as np
from fit import BANKS, KEYS, MX, NAMES, OBS, V, adapt, features, load, render, wav

HERE = Path(__file__).resolve().parent
MIDI = np.array(KEYS)
ANCHORS = np.array(OBS) - 21
# Shape, relative high-frequency level, and the change in attack level.
N_BANDS = 10
HIGH = N_BANDS
RISE = HIGH + 1


def describe(audio, key):
    """Output proxies for hammer excitation. Retain all three velocity layers."""
    f0 = 440 * 2 ** ((key - 69) / 12)
    early = audio[:, :4800].astype(float)
    bins = np.arange(1200) * 10
    power = abs(np.fft.rfft(early * np.hanning(4800)))[:, :1200] ** 2
    power /= power.sum(axis=1, keepdims=True)
    band = np.searchsorted([1.5, 2.5, 3.5, 4.5, 6.5, 9.5, 13.5, 19.5, 29.5], bins / f0)
    shape = np.stack(
        [np.sqrt(power[:, band == b].sum(axis=1)) for b in range(N_BANDS)], axis=-1
    )
    high = 10 * np.log10(1e-8 + power[:, bins >= 2200].sum(axis=1))
    rise = 10 * np.log10(
        np.mean(early[:, :1440] ** 2, axis=1) / np.mean(early[:, 1440:] ** 2, axis=1)
    )
    return np.column_stack((shape, high, rise))


def predict(training, indices, observations):
    # Gaussian pitch smoother for the population. Apply the same weights
    # to the three layers to keep their contrasts paired.
    dist = MIDI[:, None] - MIDI[None, :]
    w = np.exp(-0.5 * (dist / 2.5) ** 2)
    smooth = np.einsum("ij,pjvf->pivf", w / w.sum(axis=1, keepdims=True), training)
    pooled = smooth.mean(axis=0)
    # Condition a continuous pitch curve on differences from the mean.
    # Shared 1-octave kernel plus a global term. Unit observation noise
    # guards against mistaking a single key for an instrument-wide shift.
    kernel = 0.5 + 0.5 * np.exp(-0.5 * (dist / 12) ** 2)
    system = kernel[np.ix_(indices, indices)] + np.eye(len(indices))
    weights = np.linalg.solve(system, kernel[indices]).T
    conditioned = pooled + np.einsum(
        "ij,jvf->ivf", weights, observations - pooled[indices]
    )
    offset = pooled + np.median(observations - pooled[indices], axis=0)
    for result in pooled, offset, conditioned:
        shape = result[:, :, :N_BANDS]
        np.maximum(shape, 0, out=shape)
        shape /= np.linalg.norm(shape, axis=-1, keepdims=True)
    return pooled, offset, conditioned


def errors(pred, ref):
    delta = pred - ref
    return np.stack(
        (
            np.linalg.norm(delta[:, :, :N_BANDS], axis=2).mean(axis=1),
            abs(delta[:, :, HIGH]).mean(axis=1),
            abs(delta[:, 2, HIGH] - delta[:, 0, HIGH]),
            abs(delta[:, :, RISE]).mean(axis=1),
        ),
        axis=1,
    )


def report(labels, scores, keys):
    for desc, mask in [
        ("all", keys > 0),
        ("bass", keys < 48),
        ("middle", (keys >= 48) & (keys <= 83)),
        ("treble", keys > 83),
    ]:
        if np.any(mask):
            print(desc, mask.sum())
            for label, score in zip(labels, scores, strict=True):
                print(label, score[mask].mean(axis=0).round(4))


def heldout(exe, bank, folder):
    # Reuse the study's high-pass, trim and mapping from recorded to engine velocity.
    from scipy.signal import butter, sosfilt

    names = ("A2", "C3", "E3", "A3", "C4", "E4")
    jobs = [
        {
            "Key": bank[k],
            "Model": "modal",
            "Note": k,
            "Vel": [48, 64, 96, 111],
            "Samples": 4800,
            "Rate": 48000,
        }
        for k in OBS
    ]
    raw = subprocess.check_output([exe], input=json.dumps(jobs).encode())
    output = np.frombuffer(raw, "<f4").reshape(len(OBS), 4, 4800)
    deltas = []
    for i, (name, key) in enumerate(zip(names, OBS, strict=True)):
        with np.load(folder / (name + ".npz")) as data:
            assert np.array_equal(data["v"], np.arange(30, 91, 10))
            takes = sosfilt(
                butter(4, 70, fs=48000, btype="highpass", output="sos"),
                data["x"][[1, 2, 4, 5]],
            )
        cropped = []
        for take in takes:
            power = np.mean(take.reshape(-1, 96) ** 2, axis=1)
            first = np.flatnonzero(
                np.convolve(power > 0.23**2 * power.max(), np.ones(3), "valid") == 3
            )[0]
            start = max(0, first * 96 - 384)
            cropped.append(take[start : start + 4800])
        deltas.append(describe(output[i], key) - describe(np.stack(cropped), key))
    diff = np.stack(deltas)
    print(
        "24 unseen velocities: shape, high, rise MAE",
        np.linalg.norm(diff[:, :, :N_BANDS], axis=-1).mean(),
        abs(diff[:, :, HIGH]).mean(),
        abs(diff[:, :, RISE]).mean(),
    )


def main(scratch):
    sources = json.loads((HERE / "sources.json").read_text())
    banks, profiles, measured = {}, {}, {}
    for name in [*NAMES, MX]:
        if name != MX:
            suffix = "" if name == "steinway" else "-" + name
            banks[name] = load(BANKS / f"modal{suffix}.json.gz")
        measured[name] = []
        profiles[name] = {}
        for k in OBS if name == MX else KEYS:
            folder = scratch / sources[name]["middle" if 48 <= k <= 83 else "outer"]
            audio = np.stack([wav(folder, k, i) for i in range(len(V))])
            measured[name].append(describe(audio, k))
            profiles[name][k] = features(audio, k)
        measured[name] = np.stack(measured[name])
        assert np.isfinite(measured[name]).all()

    labels = ["donor", "previous", "pooled", "offset", "conditioned"]
    results, pitches = [], []
    for name in NAMES:
        others = [d for d in NAMES if d != name]
        roots = sources[name]["roots"]
        used = {(i, r) for k in OBS for i, r in enumerate(roots[str(k)])}
        keys = [
            k
            for k in KEYS
            if all((i, r) not in used for i, r in enumerate(roots[str(k)]))
        ]
        idx = np.array(keys) - 21
        assert set(keys).isdisjoint(OBS)
        training = np.stack([measured[d] for d in others])
        pooled, offset, conditioned = predict(
            training, ANCHORS, measured[name][ANCHORS]
        )
        # Re-evaluate the exact earlier algorithm in memory. Compare its
        # realizable output with statistical targets, not new audio versions.
        donor, adapted = adapt(
            np.stack([profiles[name][k] for k in OBS]),
            {d: profiles[d] for d in others},
            {d: banks[d] for d in others},
        )
        baselines = []
        for bank in banks[donor], adapted:
            output = render(scratch / "render", {k: bank[k] for k in keys})
            baselines.append(
                np.stack([describe(x, k) for k, x in zip(keys, output, strict=True)])
            )
        scores = np.stack(
            [
                errors(p, measured[name][idx])
                for p in [*baselines, pooled[idx], offset[idx], conditioned[idx]]
            ]
        )
        print(name, donor, scores.mean(axis=1).round(4), flush=True)
        results.append(scores)
        pitches.extend(keys)
    assert len(pitches) == 380
    report(labels, np.concatenate(results, axis=1), np.array(pitches))

    observed = measured[MX]
    data = np.stack([measured[d] for d in NAMES])
    comparisons = []
    for i, k in enumerate(ANCHORS):
        # Five observed keys predict the sixth, including its three layers.
        other = np.arange(len(OBS)) != i
        comparisons.append(
            [
                measured["meta-upright"][k],
                *[p[k] for p in predict(data, ANCHORS[other], observed[other])],
            ]
        )
    scores = [errors(p, observed) for p in np.stack(comparisons, axis=1)]
    report(["Meta recording", "pooled", "offset", "conditioned"], scores, np.array(OBS))
    print("per-key high-band MAE", np.array(scores)[:, :, 1].round(2))
    print("Disklavier high-band levels", observed[:, :, HIGH].round(1))
    # Compare brightness with the actual coefficients of the listened-to bank.
    bank = load(HERE / "modal.json.gz")
    if len(sys.argv) > 2:
        heldout(scratch / "render", bank, Path(sys.argv[2]))
    played = render(scratch / "render", {k: bank[k] for k in KEYS})
    realized = np.stack([describe(x, k) for x, k in zip(played, KEYS, strict=True)])
    print(
        "Measured vs recorded anchors", errors(realized[ANCHORS], observed).mean(axis=0)
    )
    print("Middle-register relative levels, dB")
    for group in [ANCHORS, np.setdiff1d(np.arange(36, 56), ANCHORS)]:
        print("keys", MIDI[group])
        print("MX bank", realized[group, :, HIGH].mean(axis=0))
        print("Meta recordings", measured["meta-upright"][group, :, HIGH].mean(axis=0))


if __name__ == "__main__":
    main(Path(sys.argv[1]))
