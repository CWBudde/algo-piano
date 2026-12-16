#!/usr/bin/env python3
"""Cross-piano transfer of harmonic-band levels and losses. No audio output."""

import csv
import sys
from pathlib import Path

import numpy as np
from fit import KEYS, MX, NAMES, OBS, wav

HERE = Path(__file__).parent
# Rows index key, layer and harmonic order.
key, layer, order = np.mgrid[21:109, 0:3, 1:13].reshape(3, -1)
hz = 440 * 2 ** ((key - 69) / 12) * order
valid = hz <= 7000
seen = np.isin(key, OBS)


def measure(outer, middle, keys):
    result = np.full((88, 3, 12, 3), np.nan)
    for k in keys:
        folder = middle if 48 <= k <= 83 else outer
        x = np.stack([wav(folder, k, i) for i in range(3)])
        windows = x.reshape(3, 5, 9600)[:, [0, 1, 3]]
        power = abs(np.fft.rfft(windows * np.hanning(9600))) ** 2
        f0 = 440 * 2 ** ((k - 69) / 12)
        edges = np.ceil((np.arange(13) + 0.5) * f0 / 5).astype(int)
        cumulative = np.pad(power.cumsum(2), ((0, 0), (0, 0), (1, 0)))
        sums = np.diff(cumulative[:, :, edges.clip(max=power.shape[-1])], axis=2)
        db = 10 * np.log10(sums / power[:, :1, :2400].sum(2, keepdims=True) + 1e-6)
        result[k - 21, :, :, 0] = db[:, 0].clip(min=-40)
        result[k - 21, :, :, 1:] = (db[:, :1] - db[:, 1:]).transpose(0, 2, 1)
    return result.reshape(-1, 3)


def transfer(target, prior, train, test):
    """Residual regressions, one curve per layer and feature."""
    preds = [prior[test].copy() for _ in range(4)]
    for v in range(3):
        a = train & (layer == v)
        b = layer[test] == v
        if not b.any():
            continue
        residual = target[a] - prior[a]
        distance = np.log2(hz[test][b, None] / hz[a])
        weights = np.exp(-0.5 * (distance / 0.33) ** 2)
        for i in range(3):
            use = target[a, 0] > (-40 if i == 0 else -25)
            w = weights[:, use]
            delta = residual[use, i]
            center = np.median(delta)
            preds[1][b, i] += center
            # Two pseudo-observations at zero residual regularize sparse regions.
            preds[2][b, i] += w @ delta / (w.sum(1) + 2)
            preds[3][b, i] += center + w @ (delta - center) / (w.sum(1) + 2)
    return np.stack(preds)


def score(target, donor, ensemble, train, test):
    p = np.concatenate(
        [transfer(target, base, train, test) for base in (donor, ensemble)]
    )
    y = target[test]
    p[:, :, 0] = p[:, :, 0].clip(-40, 0)
    err = abs(p - y)
    err[:, y[:, 0] <= -25, 1:] = np.nan
    return err


def report(label, err):
    print(label, err.shape[1], np.isfinite(err[0, :, 1]).sum())
    for name, row in zip(["level", "loss200", "loss600"], np.nanmean(err, 1).T):
        print(name, *(f"{x:.3f}" for x in row))


def timing(folder):
    sys.path.insert(0, str(HERE.parent))
    from prepare import KEYS as notes
    from prepare import clean, onset

    def losses(x):
        power = np.mean(x[:48000].reshape(20, -1) ** 2, axis=1)
        return 10 * np.log10(power[1] / power)

    rows = []
    for label, k in notes.items():
        if k not in OBS:
            continue
        data = np.load(folder / f"{label}.npz")
        for v, raw in zip(data["v"], data["x"]):
            filtered = clean(raw)
            start = max(0, onset(filtered) - 384)
            anchor = v in (30, 60, 90)
            rows.append((k, anchor, losses(raw[start:]), losses(filtered[start:])))
            if anchor:
                layer = [30, 60, 90].index(v)
                pcm = wav(folder / "I/src", k, layer)
                assert np.max(abs(losses(pcm)[:7] - rows[-1][-1][:7])) < 0.1
    assert len(rows) == 42
    for label, group in [
        ("all", rows),
        ("anchors", [r for r in rows if r[1]]),
        ("withheld", [r for r in rows if not r[1]]),
        *((k, [r for r in rows if r[0] == k]) for k in OBS),
    ]:
        for index in (2, 3):
            values = np.stack([r[index] for r in group])
            hits = values[:, 2:] >= 15
            crossing = np.where(hits.any(1), (hits.argmax(1) + 2) * 50, np.inf)
            print(
                label,
                "raw" if index == 2 else "filtered",
                "loss",
                np.median(values[:, 2:7], axis=0).round(2),
                "first 15dB",
                np.percentile(crossing, [0, 50, 100]),
            )


def main():
    if len(sys.argv) != 8:
        sys.exit("usage: resonance_study.py OUTER STEINWAY C5 C3 KAWAI META MX")
    outer, *middle = map(Path, sys.argv[1:])
    timing(middle[-1].parents[1])
    paths = [outer / "I/src", outer / "S/src", *middle[2:]]
    data = {
        n: measure(d, m, OBS if n == MX else KEYS)
        for n, d, m in zip(NAMES + [MX], paths, middle)
    }
    with (HERE / "validation.csv").open() as f:
        rows = list(csv.DictReader(f))
    print(
        "counts: level, loss. MAE: donor +bias +smooth +both | median +bias +smooth +both"
    )
    tests, errors = [], []
    for n in NAMES + [MX]:
        others = np.median([data[d] for d in NAMES if d != n], axis=0)
        if n == MX:
            mx_errors = []
            for k in OBS:
                test = valid & (key == k)
                train = valid & seen & ~test
                mx_errors.append(
                    score(data[n], data["meta-upright"], others, train, test)
                )
                strong = test & (data[n][:, 0] > -25)
                print(k, strong.sum(), np.median(data[n][strong, 1:], 0).round(2))
            report(n, np.concatenate(mx_errors, axis=1))
            break
        subset = [r for r in rows if r["target"] == n]
        (donor,) = {r["donor"] for r in subset}
        test = valid & np.isin(key, [int(r["key"]) for r in subset])
        assert not (test & seen).any()
        tests.append(key[test])
        errors.append(score(data[n], data[donor], others, valid & seen, test))
        report(n, errors[-1])
    keys = np.concatenate(tests)
    all_err = np.concatenate(errors, axis=1)
    report("all", all_err)
    for low, high in [(21, 47), (48, 83), (84, 108)]:
        report(low, all_err[:, (keys >= low) & (keys <= high)])


if __name__ == "__main__":
    main()
