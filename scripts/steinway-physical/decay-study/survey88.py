#!/usr/bin/env python3
import os
import subprocess
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

import numpy as np
from beat_fit import approved
from fit_dwg import FS, Target, read, render
from focus_score import levels

d = Path(os.environ["D"])
t = np.arange(1, 120, 2) / 10
ff = ["ffmpeg", "-v", "error", "-threads", "1", "-filter_threads", "1"]


def get(a, v):
    src = d / f"yamaha-c3/../raw/HEADROOM%20PIANO%20LEVEL{v}%20CLOSE%20{a}.flac"
    c = min(155, 155 * 2 ** (a // 12 - 5))
    raw = subprocess.check_output(
        ff
        + [
            "-i",
            src,
            "-af",
            f"highpass=f={c},highpass=f={c}",
            "-ar",
            "48000",
            "-ac",
            "1",
            "-f",
            "f32le",
            "-",
        ]
    )
    x = np.frombuffer(raw, "<f4").astype(float)
    p = (x[: min(len(x) // 96, 1000) * 96].reshape(-1, 96) ** 2).sum(1)
    onset = np.flatnonzero(
        np.min(np.lib.stride_tricks.sliding_window_view(p, 3), 1) >= p.max() * 0.23**2
    )[0]
    return x[max(0, onset - 4) * 96 :]


def check(a):
    xs = [get(a, v) for v in [1, 3, 5]]
    for n in range(max(a - 1, 21), min(a + 2, 109)):
        arr = []
        lengths = []
        corr = []
        for j, x in enumerate(xs):
            rate = round(FS * 2 ** ((n - a) / 12))
            if n != a:
                raw = subprocess.check_output(
                    ff
                    + [
                        "-f",
                        "f32le",
                        "-ar",
                        str(rate),
                        "-ac",
                        "1",
                        "-i",
                        "-",
                        "-ar",
                        "48000",
                        "-f",
                        "f32le",
                        "-",
                    ],
                    input=x[: 13 * FS].astype("<f4").tobytes(),
                )
                x = np.frombuffer(raw, "<f4").astype(float)
            lengths.append(len(x) / FS)
            x = np.pad(x[: FS * 12], (0, max(0, 12 * FS - len(x))))
            corr.append(
                np.corrcoef(x[: 5 * FS], read(d / f"yamaha-c3/I{n}-{j}.wav"))[0, 1]
            )
            arr.append(x)
        x = np.stack(arr)
        h = Target(d, "yamaha-c3", n).h
        h = h[: min(12, max(6, int(200 / h[0])))]
        h = h[h + 0.5 * h[0] < 23980]
        f = x.reshape(3, -1, 9600)
        w = np.hanning(9600)
        spec = abs(np.fft.rfft(f * w)) ** 2 * 2 / (9600 * (w @ w))

        def band(z, h=h, spec=spec):
            width = min(2, max(1, int(h[0] / 25) - 1))
            idx = np.rint((h + z * h[0]) / 5).astype(int)[:, None] + np.arange(
                -width, width + 1
            )
            return spec[:, :, idx].sum(-1)

        sig = band(0)
        bg = (band(0.5) + band(-0.5)) / 2
        clean = np.where(sig > 5 * bg, sig - bg, 0).sum(-1)
        ok = (
            (clean > np.mean(x[:, :4800] ** 2, 1)[:, None] * 1e-6)
            & (clean > 0.15 * np.mean(f * f, 2))
            & (t + 0.1 <= np.array(lengths)[:, None])
        )
        ref = levels(x, FS, t, h)
        y = render(d, n, [approved(n)], seconds=12)[0].astype(float)
        old = levels(y, FS, t, h)
        np.savez(d / f"{n}.npz", ok=ok, ref=ref, old=old, corr=corr, lengths=lengths)
        mask = ok & (t >= 2) & (t < 8)
        print(
            n,
            round(min(corr), 6),
            ok.sum(1),
            round(np.mean((old - ref)[mask]), 1) if mask.any() else "-",
            flush=True,
        )


if __name__ == "__main__":
    with ThreadPoolExecutor(4) as pool:
        list(pool.map(check, range(21, 109, 3)))
