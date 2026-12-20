"""Locate the loud C7 regression in the actual whole-note spectral score."""
import argparse
import base64
import csv
from itertools import product
import json
from pathlib import Path

import numpy as np

from d7_bridge import ROOT, SOLVERS, write
from d7_level import STAGES, validate
from d7_modes import treble_audio, treble_start

# Split the 1024 scored bins into disjoint regions. Boundaries surround
# the first two fitted bridge frequencies, the C7 main peak and D7.
EDGES = (0, 1850, 2050, 2170, 2300, 2351, 2400, 3000, 12000)
BANDS = tuple(f"Hz{lo}_{hi}" for lo, hi in zip(EDGES, EDGES[1:]))
HZ = np.arange(1024)*48000/4096
FRAME_COUNT = 22


def spectra(x):
    # One RMS gain per take over the first 200 ms. Stereo channels share
    # their gain, then pool power in each bin as in independent.go.
    x = x/np.sqrt(np.mean(x[:9600]**2))
    frames = np.lib.stride_tricks.sliding_window_view(x, 4096, axis=0)[::2048]
    a = np.fft.rfft(frames*np.hanning(4096), axis=-1)[:, :, :1024]
    return np.sqrt(np.mean(abs(a)**2, axis=1))


def breakdown(ref, before, after):
    """Additive changes in Euclidean distance, without a residual term."""
    a, b = (pred-ref for pred in (before, after))
    norm = lambda x: np.linalg.norm(x, axis=1)
    scale = np.maximum(1, norm(ref))
    denom = scale*(norm(a)+norm(b))
    delta = np.divide(b*b-a*a, denom[:, None], out=np.zeros_like(b), where=denom[:, None] > 0)
    parts = np.column_stack([delta[:, (HZ >= lo) & (HZ < hi)].sum(axis=1)
                             for lo, hi in zip(EDGES, EDGES[1:])])
    assert np.allclose(parts.sum(axis=1), (norm(b)-norm(a))/scale, atol=1e-12, rtol=0)
    return norm(a)/scale, norm(b)/scale, parts


def main_level(x):
    return 10*np.log10((x[:, (HZ >= 2050) & (HZ < 2170)]**2).sum(axis=1)/4096**2)


def references(iowa):
    x = treble_audio(iowa/"Piano.ff.C7.aiff", filtered=True)
    start = treble_start(x)
    x = x[start:start+48000]
    return {"Mono": spectra(x.mean(axis=1, keepdims=True)), "Power": spectra(x)}


def measure(folder, iowa):
    refs = references(iowa)
    models = {}
    with (folder/"runs.jsonl").open() as f:
        for line in f:
            r = json.loads(line)
            if r["Held"] == r["Velocity"] == 127 and r["Key"] == 96 and r["Stage"] in (4, 5, 6):
                signal = np.frombuffer(base64.b64decode(r["Data"], validate=True), "<f8")[:48000]
                models[r["Solver"], r["Stage"]] = spectra(signal[:, None])
    rows = []
    for solver, stage, (channel, ref) in product(SOLVERS, (5, 6), refs.items()):
        a, b = models[solver, stage-1], models[solver, stage]
        old, new, parts = breakdown(ref, a, b)
        levels = np.column_stack([main_level(y) for y in (ref, a, b)])
        for i in range(FRAME_COUNT):
            rows.append(dict(Solver=solver, Stage=stage, Channel=channel, Frame=i, Before=old[i],
                             After=new[i], SourceDB=levels[i, 0], BeforeDB=levels[i, 1],
                             AfterDB=levels[i, 2], **dict(zip(BANDS, parts[i]))))
    return rows


def split_main(block, ref):
    # For one band, squared error = (norm(model)-norm(source))²
    # + 2 norm(model) norm(source) (1-cosine similarity).
    # Divide the difference by the same denominator as breakdown().
    assert np.allclose(block[:, 2], main_level(ref), atol=1e-10, rtol=0)
    source, before, after = (4096*10**(block[:, i]/20) for i in (2, 3, 4))
    denom = np.maximum(1, np.linalg.norm(ref, axis=1))**2 * (block[:, 0]+block[:, 1])
    change = (after-source)**2 - (before-source)**2
    level = np.divide(change, denom, out=np.zeros_like(change), where=denom > 0)
    return np.column_stack([level, block[:, 5+BANDS.index("Hz2050_2170")]-level])


def summarize(rows, data, refs=None):
    groups = {}
    for r in rows:
        key = r["Solver"], int(r["Stage"]), r["Channel"], int(r["Frame"])
        assert key not in groups
        groups[key] = [float(r[f]) for f in ("Before", "After", "SourceDB", "BeforeDB", "AfterDB", *BANDS)]
    assert set(groups) == set(product(SOLVERS, (5, 6), ("Mono", "Power"), range(FRAME_COUNT)))
    error = 0.
    for stage in (5, 6):
        matrices, splits = [], []
        for solver, channel in product(SOLVERS, ("Mono", "Power")):
            block = np.array([groups[solver, stage, channel, i] for i in range(FRAME_COUNT)])
            assert np.isfinite(block).all()
            assert np.allclose(block[:, 5:].sum(axis=1), block[:, 1]-block[:, 0], atol=1e-12, rtol=0)
            for col, s in enumerate((stage-1, stage)):
                ref = data[127, 96, 127, solver, s][channel]
                error = max(error, abs(block[:, col].mean()-ref))
            matrices.append(block)
            if refs is not None:
                splits.append(split_main(block, refs[channel]))
        a = np.mean(matrices, axis=0)
        print(STAGES[stage-1], "to", STAGES[stage], "whole distance change", np.mean(a[:, 1]-a[:, 0]))
        print("band contributions", *BANDS)
        print(*np.round(a[:, 5:].mean(axis=0), 7))
        if splits:
            print("main band level and shape contributions", *np.mean(splits, axis=(0, 1)))
        print("frame start/end, contribution to whole, main band dB source/before/after, contributions by band")
        for lo, hi in ((0, 5), (5, 10), (10, 15), (15, 22)):
            part = a[lo:hi]
            print(lo, hi-1, round(float((part[:, 1]-part[:, 0]).sum()/FRAME_COUNT), 7),
                  *np.round(part[:, 2:5].mean(axis=0), 3), *np.round(part[:, 5:].sum(axis=0)/FRAME_COUNT, 7))
    print("Maximum disagreement with Go", error)
    assert error < 1e-9


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--work", type=Path)
    parser.add_argument("--iowa", type=Path)
    args = parser.parse_args()
    folder = args.work or ROOT
    with (folder/"d7-level.csv").open() as f:
        strikes = validate(csv.DictReader(f))
    path = folder/"d7-level-c7.csv"
    if args.work:
        if not args.iowa:
            parser.error("--work needs --iowa")
        frames = measure(folder, args.iowa)
        summarize(frames, strikes, references(args.iowa))
        write(path, frames)
    else:
        with path.open() as f:
            summarize(csv.DictReader(f), strikes, references(args.iowa) if args.iowa else None)
