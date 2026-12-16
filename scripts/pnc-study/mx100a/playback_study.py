#!/usr/bin/env python3
"""Numerical audit only. Run at repository root, see playback.md."""

import json
import os
import subprocess
import sys
import tempfile
from pathlib import Path

import numpy as np
from fit import BANKS, KEYS, OBS, STUDY, load

HERE = Path(__file__).resolve().parent
MX = HERE / "modal.json.gz"
RATE = 48000


def db(power):
    return 10 * np.log10(np.maximum(power, 1e-16))


def events():
    data = np.loadtxt("scripts/kawai-dwg/listen/prelude.txt", int)
    assert np.all(np.diff(data[:, 0]) >= 0)
    held, ringing = set(), set()
    pedal = False
    maximum = 0
    for _, k, v in data:
        if k == -1:
            pedal = bool(v)
            if not pedal:
                ringing = held.copy()
        elif v:
            assert k not in held and k in KEYS
            held.add(k)
            ringing.add(k)
        else:
            held.remove(k)
            if not pedal:
                ringing.remove(k)
        maximum = max(maximum, len(ringing))
    assert not held and not ringing
    notes = data[(data[:, 1] > 0) & (data[:, 2] > 0)]
    t, k, v = notes.T
    obs = np.isin(k, OBS)
    groups = np.split(obs, np.where(np.diff(t) > RATE * 0.05)[0] + 1)
    print(
        "events, attacks, observed, pitches, peak held+pedaled, pedal downs",
        len(data),
        len(k),
        obs.sum(),
        len(set(k)),
        maximum,
        sum((data[:, 1] < 0) & (data[:, 2] > 0)),
    )
    print(
        "groups, mixed, observed only",
        len(groups),
        sum(g.any() and not g.all() for g in groups),
        sum(g.all() for g in groups),
    )
    print(
        "velocity quartiles, above 80",
        np.percentile(v, [0, 25, 50, 75, 100]),
        sum(v > 80),
    )
    return notes


def verify(bank, donor):
    roots = json.loads((HERE / "sources.json").read_text())["meta-upright"]["roots"]
    sparse = load(STUDY)
    assert sorted(bank) == KEYS and sorted(sparse) == OBS
    for k in KEYS:
        source = (sparse if k in OBS else donor)[k]
        assert roots[str(k)] == [k] * 3
        assert len(bank[k]["Poles"]) == len(source["Poles"]) == 144
        for p, q in zip(bank[k]["Poles"], source["Poles"]):
            assert p["Hz"] == q["Hz"]
            if k in OBS:
                assert p["Rate"] == q["Rate"]


def strikes(exe, bank, notes):
    keys = np.arange(48, 84)
    vel = [32, 60, 80, 127]
    requests = {k: set(vel) if k in keys else set() for k in KEYS}
    for _, k, v in notes.tolist():
        requests[k].add(v)
    jobs = [
        {
            "Model": "modal",
            "Note": k,
            "Key": bank[k],
            "Rate": RATE,
            "Samples": RATE,
            "Vel": sorted(v),
        }
        for k, v in requests.items()
        if v
    ]
    data = np.frombuffer(
        subprocess.check_output([exe], input=json.dumps(jobs).encode()), "<f4"
    ).reshape(-1, RATE)
    assert np.isfinite(data).all()
    pairs = [(job["Note"], v) for job in jobs for v in job["Vel"]]
    audio = dict(zip(pairs, data, strict=True))
    power = np.array([np.mean(audio[k, v][:9600] ** 2) for _, k, v in notes])
    print(
        "observed fraction of summed attack energy",
        power[np.isin(notes[:, 1], OBS)].sum() / power.sum(),
    )
    print("first nine attacks dBFS", db(power[:9]))
    x = np.array([[audio[k, v] for v in vel] for k in keys])
    level = db(np.mean(x[:, :, :9600] ** 2, axis=2))
    loss = level - db(np.mean(x[:, :, 28800:38400] ** 2, axis=2))
    fft = abs(np.fft.rfft(x[:, :, :9600] * np.hanning(9600))) ** 2
    high = db(fft[:, :, 400:2400].sum(2) / fft[:, :, :2400].sum(2))
    pitch = []
    for key, a in zip(keys, x):
        f = 440 * 2 ** ((key - 69) / 12)
        lo, hi = round(0.96 * f * 8), round(1.04 * f * 8)
        spec = abs(np.fft.rfft(a * np.hanning(RATE), n=RATE * 8))[:, lo:hi]
        pitch.append(1200 * np.log2((lo + spec.argmax(1)) / (8 * f)))
    obs = np.isin(keys, OBS)
    seam = obs[1:] != obs[:-1]
    print("edge counts", sum(seam), sum(~seam))
    for label, y in zip(
        ["level", "loss", "high", "pitch"], [level, loss, high, np.array(pitch)]
    ):
        delta = abs(np.diff(y, axis=0))
        print(
            label,
            "median edge jumps at 32/60/80/127, seam vs rest",
            np.median(delta[seam], axis=0),
            np.median(delta[~seam], axis=0),
        )
        index = np.where(obs)[0]
        print(
            "  signed vs neighbors v60",
            (y[index] - (y[index - 1] + y[index + 1]) / 2)[:, 1],
        )
    print(
        "median 127-32 dB observed, rest",
        *(np.median(level[m, -1] - level[m, 0]) for m in (obs, ~obs)),
    )


def playback(folder):
    overlay = folder / "listen-overlay.json"
    overlay.write_text(
        json.dumps(
            {
                "Replace": {
                    str(Path("piano/mx100a_test.go").resolve()): str(
                        HERE / "listen_test.go.in"
                    )
                }
            }
        )
    )
    subprocess.run(
        ["go", "test", f"-overlay={overlay}", "-c", "-o", folder / "listen", "./piano"],
        check=True,
    )
    stream = subprocess.check_output(
        [folder / "listen", "-test.run", "^TestMX100A$"],
        cwd="piano",
        env=dict(os.environ, MX_AUDIO="/dev/stdout", MX_BANK=str(MX)),
    )
    assert stream[40 * RATE * 8 :].strip() == b"PASS"
    raw = np.frombuffer(stream, "<f4", count=40 * RATE * 2).reshape(-1, 2).astype(float)
    print("raw peak", abs(raw).max())
    paths = [
        "out/mx100a-modal.mp3",
        "out/algo-piano-meta-upright-modal-rachmaninoff.mp3",
    ]
    for path in paths:
        result = subprocess.run(
            [
                "ffmpeg",
                "-hide_banner",
                "-i",
                path,
                "-af",
                "ebur128=peak=true",
                "-f",
                "null",
                "-",
            ],
            capture_output=True,
            check=True,
        )
        print(path, result.stderr.decode().split("Summary:")[-1])
        x = (
            np.frombuffer(
                subprocess.check_output(
                    ["ffmpeg", "-v", "error", "-i", path, "-f", "f32le", "-"]
                ),
                "<f4",
            )
            .reshape(-1, 2)
            .astype(float)
        )
        print(
            "sample peak, L/R correlation, final second RMS dBFS",
            abs(x).max(),
            np.corrcoef(x.T)[0, 1],
            db(np.mean(x[-RATE:] ** 2)),
        )
        if path == paths[0]:

            def blocks(y):
                return y.reshape(80, -1)

            a, b = blocks(raw), blocks(x)
            level = db(np.mean(a * a, axis=1))
            change = db(np.mean(b * b, axis=1)) - level
            active = level > -60
            corr = np.sum(a * b, axis=1) / np.maximum(
                1e-14, np.linalg.norm(a, axis=1) * np.linalg.norm(b, axis=1)
            )
            print(
                "active blocks, correlation percentiles",
                active.sum(),
                np.percentile(corr[active], [0, 50, 100]),
            )
            print(
                "gain percentiles, opening 5s and following 10s medians",
                np.percentile(change[active], [0, 50, 100]),
                np.median(change[:10]),
                np.median(change[10:30]),
            )


def main():
    np.set_printoptions(precision=2, suppress=True)
    notes = events()
    if "--demo" in sys.argv:
        with tempfile.TemporaryDirectory(dir="/tmp") as tmp:
            playback(Path(tmp))
    bank = load(MX)
    donor = load(BANKS / "modal-meta-upright.json.gz")
    verify(bank, donor)
    for name, b in [("MX", bank), ("Meta", donor)]:
        print(name)
        strikes(Path(sys.argv[1]) / "render", b, notes)


if __name__ == "__main__":
    main()
