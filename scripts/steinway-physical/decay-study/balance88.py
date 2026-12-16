#!/usr/bin/env python3
"""Compare the earlier keyboard study with local changes on rough edges and long keys."""

import json
from concurrent.futures import ThreadPoolExecutor

import numpy as np
from focus_score import levels
from refine88 import baseline, edges, prior, targets
from sweep88 import d, job, mean, play, t, train
from verify_dwg import GOAL, V


def load(n):
    x = dict(np.load(d / f"{n}.npz"))
    if n in targets or str(n) in prior:
        x["lev"] = np.load(d / f"grid{n}.npz")["lev"]
        x["cfg"] = json.loads((d / f"grid{n}.json").read_text())
    else:
        x["lev"] = x["old"][None, :, :50]
        x["cfg"] = [baseline(n)]
    x["b"] = int(str(n) in prior)
    x["res"] = x["lev"] - x["ref"][:, :50]
    x["mask"] = (x["ok"] & train)[:, :50]
    return x


def choose(data):
    prev = None
    total = None
    links = []
    for n, x in data.items():
        b = x["b"]
        r = x["res"]
        mask = x["mask"]
        early = abs(r[:, :, 1:5]).mean((1, 2))
        err = mean(abs(r), mask)
        late = mean(abs(r), x["ok"][:, :50] & (t[:50] >= 8)).mean(1)
        vel = mean(abs(np.diff(r, axis=1)), mask[1:] & mask[:-1]).mean(1)
        cost = (
            err.mean(1)
            + 0.25 * late
            + 0.25 * vel
            + early
            + 2 * np.maximum(0, early - early[0] - 0.25)
        )
        cost += 0.12 * (np.arange(len(cost)) != b)
        invalid = (
            (err > err[b] + 0.85).any(1)
            | (late > late[b] + 0.75)
            | (early > early[0] + 0.5)
        )
        if n not in targets:
            invalid[:] = True
        invalid[b] = False
        cost[invalid] = np.inf
        if prev is not None:
            both = mask & prev["mask"]
            edge = mean(abs(r[:, None] - prev["res"][None, :]), both).mean(-1)
            ref = edge[b, prev["b"]]
            via = total[None, :] + 0.4 * edge + 2 * np.maximum(0, edge - ref - 0.25)
            if n - 1 in edges:
                via += 1.2 * np.maximum(0, edge - edge[0, 0])
            cost += via.min(1)
            links.append(via.argmin(1))
        total = cost
        prev = x
    path = [total.argmin()]
    for z in reversed(links):
        path.append(z[path[-1]])
    return dict(zip(data, map(int, reversed(path))))


def check(pair):
    n, c = pair
    stats = []
    for sr, field in [(48000, "Adjust"), (44100, "Adjust44")]:
        k = c["key"]
        raw = play([job(n, c, V, sr, 0.2, True)])[0, :, 0]
        k[field] = [0.0, *(GOAL * np.array(k[field][1:]) / np.sqrt(raw)).tolist()]
        power, peaks = play([job(n, c, V, sr, 0.2, True)])[0].T
        dev = float(abs(10 * np.log10(power / GOAL**2)).max())
        step = float(np.diff(10 * np.log10(power)).min())
        w = play([job(n, c, [1, 32, 56, 79, 80, 81, 103, 127], sr, 12)])[0].astype(
            float
        )
        peak = float(max(abs(w).max(), peaks.max()))
        m = levels(w, sr, t, None)
        end = float(np.max(10 * np.log10(np.mean(10 ** (m[:, -5:] / 10), 1))))
        assert dev < 0.01 and step > 0 and peak < 1 and end < -10, (
            n,
            sr,
            dev,
            step,
            peak,
            end,
        )
        stats.append([sr, dev, step, peak, end])
        if sr == 48000:
            y = m[[1, 4, 7]]
    np.savez(d / f"checked{n}.npz", y=y, stats=stats)
    return n, c


if __name__ == "__main__":
    data = {n: load(n) for n in range(21, 109)}
    path = choose(data)
    (d / "choice.json").write_text(json.dumps(path))
    final = dict(prior)
    changes = []
    for n, x in data.items():
        i = path[n]
        if i == x["b"]:
            continue
        cfg = x["cfg"][i]
        print(n, i, cfg["rate"], cfg["shift"], flush=True)
        if not i:
            final.pop(str(n))
        else:
            changes.append((n, cfg))
    with ThreadPoolExecutor(4) as pool:
        for n, c in pool.map(check, changes):
            final[str(n)] = c
    (d / "refined.json").write_text(json.dumps(final, allow_nan=False))
