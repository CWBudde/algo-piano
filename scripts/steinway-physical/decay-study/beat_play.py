#!/usr/bin/env python3
"""Replay the approved Yamaha C3 and the two-note experiment in a scratch directory."""

import json
import os
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from tempfile import TemporaryDirectory

import numpy as np
from focus_pedal import check


def drain(stream):
    with stream:
        return stream.read()


def play(d):
    src = Path(__file__).resolve().parent
    # Reuse the damper-linked overlay, including independent old tails on retrigger.
    check(d)
    overlay = json.loads((d / "pedal.json").read_text())
    template = (src.parent / "globalfit/performance_test.go.in").read_text()
    helper = template[template.index("func passage(") :]
    test = d / "beat_play_test.go"
    test.write_text((src / "beat_play_test.go.in").read_text() + "\n" + helper)
    overlay["Replace"][str(Path("piano/beat_play_test.go").resolve())] = str(test)
    file = d / "beat_play.json"
    file.write_text(json.dumps(overlay))
    env = dict(
        os.environ,
        FOCUS_DIR=str(d),
        GLOBAL_DIR=str(d),
        GLOBAL_MIDI=str(src.parent / "midi.json"),
    )
    cmd = ["go", "test", "-tags", "asm", f"-overlay={file}", "./piano"]
    subprocess.run(
        [
            *cmd,
            "-run",
            "^$",
            "-bench",
            "^BenchmarkBeatDense$",
            "-benchtime",
            "600x",
            "-count=5",
        ],
        env=env,
        check=True,
    )

    # Drain both passages while the test runs. Keep them in memory until
    # Go has discarded the temporary linked binary to bound scratch space.
    names = ("approved.f32", "experiment.f32")
    with TemporaryDirectory(dir=d) as tmp, ThreadPoolExecutor(max_workers=2) as pool:
        env["GLOBAL_DIR"] = tmp
        keepers = []
        futures = []
        try:
            for name in names:
                path = Path(tmp) / name
                os.mkfifo(path)
                keepers.append(os.open(path, os.O_RDWR))
                futures.append(pool.submit(drain, path.open("rb")))
            subprocess.run(
                [*cmd, "-count=1", "-run", "^TestBeatPassage$", "-parallel=2", "-v"],
                env=env,
                check=True,
            )
        finally:
            for fd in keepers:
                os.close(fd)
        raw = [future.result() for future in futures]
    a, b = [np.frombuffer(data, "<f4").astype(float) for data in raw]
    if a.shape != (1833600,) or b.shape != a.shape or not np.isfinite([a, b]).all():
        raise ValueError("invalid length or nonfinite audio")
    rms = np.sqrt(np.mean(np.square([a, b, b - a]), axis=1))
    if not (rms > 0).all():
        raise ValueError("silent or identical render")
    print("RMS dBFS approved, experiment, difference", 20 * np.log10(rms), flush=True)
    print("peak before matching", np.max(np.abs([a, b]), axis=1), flush=True)
    for name, data in zip(names, raw):
        (d / name).write_bytes(data)


if __name__ == "__main__":
    play(Path(sys.argv[1]).resolve())
