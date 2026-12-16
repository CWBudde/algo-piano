#!/usr/bin/env python3
"""Replay the same MIDI through stock and joint DWG, with constant passage gains."""

import gzip
import json
import os
import re
import subprocess
import sys
import wave
from pathlib import Path

import numpy as np
from fit_dwg import bank, render

HERE = Path(__file__).resolve().parent


def performance(d):
    # Reuse the full-keyboard pedal, repeat and release checks, DWG only.
    test = (HERE.parent / "globalfit/performance_test.go.in").read_text()
    (d / "previous.json").write_text(json.dumps(bank("yamaha-c3")))
    old = 'original := fullRangePiano(t, model, "meta-upright", rate)'
    assert old in test and "StringModelDWG, StringModelModal" in test
    test = test.replace("StringModelDWG, StringModelModal", "StringModelDWG").replace(
        old,
        """
                prior := *p
                prior.fit = nil
                raw, err := os.ReadFile(filepath.Join(os.Getenv("GLOBAL_DIR"), "previous.json"))
                if err != nil { t.Fatal(err) }
                if err := json.Unmarshal(raw, &prior.fit); err != nil { t.Fatal(err) }
                original := NewPiano(rate, 16, &prior)""",
    )
    temp = d / "performance_test.go"
    temp.write_text(test)
    overlay = {
        "Replace": {
            str(Path("piano/global_performance_test.go").resolve()): str(temp.resolve())
        }
    }
    (d / "play.json").write_text(json.dumps(overlay))
    subprocess.run(
        [
            "go",
            "test",
            "-tags",
            "asm",
            f"-overlay={d}/play.json",
            "./piano",
            "-count=1",
            "-run",
            "^TestGlobalPerformance$",
            "-v",
        ],
        check=True,
        env=dict(
            os.environ,
            GLOBAL_DIR=str(d.resolve()),
            GLOBAL_MIDI=str(HERE.parent / "midi.json"),
        ),
    )


def loudness(x):
    p = subprocess.run(
        [
            "ffmpeg",
            "-hide_banner",
            "-f",
            "f32le",
            "-ar",
            "48000",
            "-ac",
            "1",
            "-i",
            "-",
            "-af",
            "ebur128=peak=true",
            "-f",
            "null",
            "-",
        ],
        input=x.astype("<f4").tobytes(),
        stderr=subprocess.PIPE,
        check=True,
    )
    s = p.stderr.decode().split("Summary:")[-1]
    return np.array(
        [
            float(re.search(pattern, s)[1])
            for pattern in [r"I:\s*([-\d.]+) LUFS", r"Peak:\s*([-\d.]+) dBFS"]
        ]
    )


def export(out, name, audio, tags=("stock", "joint")):
    assert np.isfinite(audio).all() and np.max(abs(audio)) > 0
    before = np.array([loudness(x) for x in audio])
    target = min(-22.0, np.min(before[:, 0] - before[:, 1]) - 2.0)
    results = []
    for tag, x, db in zip(tags, audio, before[:, 0], strict=True):
        y = x * 10 ** ((target - db) / 20)
        # Quiet sustained blocks can cross the absolute loudness gate.
        # Measure again after scaling and before writing the 16-bit pair.
        for _ in range(5):
            measured, _peak = loudness(np.rint(y * 32767) / 32768.0)
            if abs(measured - target) < 0.05:
                break
            y *= 10 ** ((target - measured) / 20)
        assert np.max(abs(y)) < 0.96
        path = out / f"{name}-{tag}.wav"
        with wave.open(str(path), "wb") as f:
            f.setparams((1, 2, 48000, 0, "NONE", "NONE"))
            f.writeframes(np.rint(y * 32767).astype("<i2").tobytes())
        with wave.open(str(path)) as f:
            z = np.frombuffer(f.readframes(len(y)), "<i2") / 32768.0
        assert len(y) == len(z)
        results.append(loudness(z))
    print(name, results)
    assert abs(results[0][0] - results[1][0]) < 0.2 and max(x[1] for x in results) < -1


def main(d, out):
    performance(d)
    write_comparison(d, out)


def write_comparison(d, out):
    out.mkdir(parents=True, exist_ok=False)
    passage = np.stack(
        [np.fromfile(d / f"dwg-{tag}.f32", "<f4") for tag in ("original", "study")]
    )
    assert passage.shape == (2, 1833600) and not np.array_equal(*passage)
    export(out, "prelude", passage)
    stock = bank("yamaha-c3")
    joint = json.loads(gzip.decompress((d / "dwg-study.json.gz").read_bytes()))
    clips = []
    for n in (63, 65, 69, 76):
        y = render(d, n, [stock[str(n)], joint[str(n)]], [80])[:, 0].copy()
        y[:, -2400:] *= np.linspace(1, 0, 2400)
        clips.append(np.pad(y, ((0, 0), (0, 12000))))
    export(out, "notes", np.concatenate(clips, axis=1))
    (out / "listen.html").write_bytes((HERE / "listen.html.in").read_bytes())


if __name__ == "__main__":
    main(*map(Path, sys.argv[1:]))
