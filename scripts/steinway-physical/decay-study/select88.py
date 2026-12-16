#!/usr/bin/env python3
"""Choose per-note parameters jointly, penalizing errors in adjacent-note contrasts."""

import json

import numpy as np
from sweep88 import configs, d, mean, screen, train

notes = list(range(21, 109))


def load(n):
    x = dict(np.load(d / f"{n}.npz"))
    if screen(x):
        x.update(dict(np.load(d / f"fit{n}.npz")))
        x["cfg"] = json.loads((d / f"fit{n}.json").read_text())
    else:
        x["cfg"] = [next(configs(n))]
        x["lev"] = x["old"][None, :, :40]
    x["res"] = x["lev"] - x["ref"][:, :40]
    return x


def choose(data, allowed=True):
    links = []
    prev = None
    total = None
    for x in data.values():
        r = x["res"]
        mask = (x["ok"] & train)[:, :40]
        mae = mean(abs(r), mask).mean(1)
        vel = mean(abs(np.diff(r, axis=1)), mask[1:] & mask[:-1]).mean(1)
        axis = np.array([c["rate"] > 0 for c in x["cfg"]])
        best_single = mae[~axis].min()
        x["single"] = best_single
        x["axis"] = mae[axis].min() if axis.any() else np.nan
        cost = mae + 0.15 * vel
        # The extra axis must earn at least half a dB over a simpler treatment.
        cost[1:][mae[1:] > mae[0] - 0.5] = np.inf
        cost[axis & ((mae > best_single - 0.5) | (not allowed))] = np.inf
        if prev is not None:
            both = mask & (prev["ok"] & train)[:, :40]
            diff = r[:, None] - prev["res"][None, :]
            edge = mean(abs(diff), both).mean(-1)
            via = total[None, :] + 0.25 * edge
            links.append(via.argmin(1))
            cost += via.min(1)
        total = cost
        prev = x
    path = [total.argmin()]
    for link in reversed(links):
        path.append(link[path[-1]])
    return dict(zip(data, reversed(path)))


if __name__ == "__main__":
    data = {n: load(n) for n in notes}
    path = choose(data)
    for n, i in path.items():
        x = data[n]
        if not screen(x):
            continue
        cfg = x["cfg"][i]
        print(
            n,
            i,
            cfg["rate"],
            cfg["shift"],
            np.round(
                [x["err"][0].mean(), x["single"], x["axis"], x["err"][i].mean()], 2
            ),
        )
    (d / "path.json").write_text(json.dumps({n: int(i) for n, i in path.items()}))
