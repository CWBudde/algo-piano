#!/usr/bin/env python3
"""Package synchronized, fixed-gain MP3s into an offline comparison."""

import base64
import re
import subprocess
import sys
from pathlib import Path


def meter(path, raw=False):
    audio = ["-f", "f32le", "-ar", "48000", "-ac", "2"] if raw else []
    result = subprocess.run(
        [
            "ffmpeg",
            "-hide_banner",
            *audio,
            "-i",
            path,
            "-af",
            "ebur128=peak=true",
            "-f",
            "null",
            "-",
        ],
        check=True,
        capture_output=True,
        text=True,
    )
    s = result.stderr.split("Summary:")[-1]
    return tuple(
        float(re.search(pattern, s)[1])
        for pattern in [r"I:\s+(-?[\d.]+) LUFS", r"Peak:\s+(-?[\d.]+) dBFS"]
    )


def package(folder, dest, *, decay=False):
    dest.mkdir(parents=True, exist_ok=False)
    page = Path(__file__).with_name("compare.html.in").read_text()
    if decay:
        page = (
            page.replace("A · Original", "A · Previous")
            .replace("B · Revised", "B · Long decay")
            .replace(
                'data-time="0">0:00 · Opening octaves',
                'data-time="5.25">0:05 · Right hand',
            )
            .replace(
                'data-time="5.25">0:05 · Mixed chords',
                'data-time="34.2">0:34 · Final chord',
            )
            .replace(
                "Listen for how long the upper A rings in the opening, then how evenly the following chords fade.",
                "Switch during the right-hand melody. At the final chord, listen to the high E as the lower notes continue ringing.",
            )
        )
    levels = []
    for src, name in [("old", "original"), ("new", "revised")]:
        raw = folder / (src + ".f32")
        assert raw.stat().st_size == 40 * 48000 * 2 * 4
        loudness, peak = meter(raw, True)
        gain = -21 - loudness
        assert peak + gain < -2
        path = dest / (name + ".mp3")
        subprocess.run(
            [
                "ffmpeg",
                "-v",
                "error",
                "-n",
                "-f",
                "f32le",
                "-ar",
                "48000",
                "-ac",
                "2",
                "-i",
                raw,
                "-af",
                f"volume={gain:.2f}dB",
                "-b:a",
                "320k",
                path,
            ],
            check=True,
        )
        level, true_peak = meter(path)
        print(name, "gain", gain, "LUFS", level, "dBTP", true_peak)
        assert true_peak < -1 and abs(level + 21) < 0.3
        levels.append(level)
        page = page.replace(
            "__" + name.upper() + "__", base64.b64encode(path.read_bytes()).decode()
        )
    assert abs(levels[0] - levels[1]) < 0.2
    (dest / "index.html").write_text(page)


if __name__ == "__main__":
    package(Path(sys.argv[1]), Path(sys.argv[2]), decay="--decay" in sys.argv[3:])
