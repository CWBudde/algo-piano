"""Prepare the outer 52 keys of each study bank in a scratch directory.

Place the Iowa MISpiano.html and Salamander recursive Git tree manifests
in the working directory as index and tree. Run with Python 3, curl and
ffmpeg. Pass I or S to select one bank. Rerunning reuses cached downloads.
"""
import argparse
import array
from concurrent.futures import ThreadPoolExecutor, as_completed
import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys
from urllib.parse import quote
import wave


REVISION = "3382bf9496bba2486f5ab0de55a264d1dfc38404"
OUTER = (*range(21, 48), *range(84, 109))
RATE = 48000


def sources(bank):
    result = {}
    if bank == "I":
        names = "C Db D Eb E F Gb G Ab A Bb B".split()
        pattern = r'href="(sound files/[^"]+Piano\.(pp|mf|ff)\.([A-G]b?)([0-8])\.aiff)"'
        for path, level, pitch, octave in re.findall(pattern, Path("index").read_text()):
            key = 12 * (int(octave) + 1) + names.index(pitch)
            layer = ["pp", "mf", "ff"].index(level)
            # Measured mf G7 through C8 are one key below their labels.
            if layer == 1 and 103 <= key <= 108:
                key -= 1
            result[key, layer] = ("https://theremin.music.uiowa.edu/" + quote(path), None)
    else:
        tree = json.loads(Path("tree").read_bytes())
        if tree["sha"] != REVISION:
            raise ValueError("Unexpected Salamander revision")
        prefix = f"https://raw.githubusercontent.com/sfzinstruments/SalamanderGrandPiano/{REVISION}/"
        for item in tree["tree"]:
            match = re.fullmatch(r"Samples/(C|D#|F#|A)([0-8])v(4|10|15)\.flac", item["path"])
            if match:
                key = 12 * (int(match[2]) + 1) + 3 * ["C", "D#", "F#", "A"].index(match[1])
                layer = ["4", "10", "15"].index(match[3])
                result[key, layer] = (prefix + quote(item["path"]), item["sha"])
    return result


def targets(bank):
    files = sources(bank)
    jobs = {}
    for key in OUTER:
        for layer in range(3):
            # Iowa lacks pp A0 and mf A0, Bb0 and C8 after remapping. Keep the same dynamic.
            anchor = min((n for n, l in files if l == layer), key=lambda n: (abs(n-key), n))
            if abs(anchor - key) > (2 if bank == "I" else 1):
                raise ValueError((bank, key, layer))
            job = (bank, anchor, layer, *files[anchor, layer])
            jobs.setdefault(job, []).append(key)
    return jobs


def fetch(path, url, sha):
    tmp = path.with_suffix(".part")
    # The lowest three Iowa ff takes have four seconds of leading silence.
    limit = 1768106 if path.name.endswith("0.aiff") and ".ff." in path.name else 1058506
    if not path.exists():
        byte_range = [] if sha else ["--range", f"0-{limit - 1}"]
        subprocess.run(["curl", "-fsSL", "--retry", "3", "--max-time", "480",
                        *byte_range, url, "-o", str(tmp)], check=True)
    data = (path if path.exists() else tmp).read_bytes()
    if sha:
        actual = hashlib.sha1(f"blob {len(data)}\0".encode() + data).hexdigest()
        if sha != actual:
            raise ValueError(f"Bad blob hash for {path}")
    else:
        if data[:4] != b"FORM" or len(data) < min(limit - 2, 8 + int.from_bytes(data[4:8], "big")):
            raise ValueError(f"Expected AIFF for {path}")
        # Close a partial AIFF at a complete stereo frame. Update the FORM,
        # COMM and SSND sizes so decoders do not see a truncated PCM packet.
        if len(data) < 8 + int.from_bytes(data[4:8], "big"):
            if data[90:94] != b"SSND" or data[20:22] != b"\0\2" or data[26:28] != b"\0\x10":
                raise ValueError(f"Unexpected AIFF layout in {path}")
            frames = (len(data) - 106) // 4
            data = bytearray(data[:106 + 4 * frames])
            for offset, size in [(4, len(data) - 8), (22, frames), (94, len(data) - 98)]:
                data[offset:offset+4] = size.to_bytes(4, "big")
            tmp.write_bytes(data)
            tmp.replace(path)
    if not path.exists():
        tmp.replace(path)


def prepare(job, notes):
    bank, anchor, layer, url, sha = job
    path = Path(bank, "raw", url.rsplit("/", 1)[1])
    if bank == "I" and anchor < 24 and layer == 2:
        path = path.with_name("long-" + path.name)
    fetch(path, url, sha)
    # Keep Iowa's rumble cutoff below the lowest pitch of each bass octave.
    filt = "anull"
    if bank == "I":
        cutoff = min(155, 155 * 2 ** (anchor // 12 - 5))
        filt = f"highpass=f={cutoff},highpass=f={cutoff}"
    ffmpeg = ["ffmpeg", "-v", "error", "-threads", "1", "-filter_threads", "1"]
    late = bank == "I" and anchor < 24 and layer == 2
    raw = subprocess.check_output(ffmpeg + ["-t", "9.9" if late else ("5.9" if bank == "I" else "8"), "-i", str(path), "-af", filt,
                                            "-ar", str(RATE), "-ac", "1", "-f", "f32le", "-"])
    samples = array.array("f", raw)
    # Three consecutive 2 ms frames above 23% of the maximum frame RMS.
    power = [sum(x*x for x in samples[i:i+96]) for i in range(0, min(len(samples), 288000 if late else 96000)-95, 96)]
    threshold = max(power) * .23**2
    onset = next(i for i in range(len(power)-2) if min(power[i:i+3]) >= threshold)
    start = max(0, onset-4) * 96
    trimmed = samples[start:start + 6*RATE]
    gain = 30000 / max(map(abs, trimmed))
    original = array.array("h", (round(x*gain) for x in trimmed)).tobytes()
    for key in notes:
        pcm = original
        if key != anchor:
            rate = round(RATE * 2 ** ((key-anchor)/12))
            pcm = subprocess.check_output(ffmpeg + ["-f", "s16le", "-ar", str(rate), "-ac", "1",
                                                    "-i", "-", "-ar", str(RATE), "-f", "s16le", "-"],
                                          input=original)
        # Some treble takes finish before the 3.5 s Modal analysis window.
        frames = len(pcm) // 2
        if frames < RATE // 5 or max(map(abs, trimmed[:9600])) < 0.4 * max(map(abs, trimmed)):
            raise ValueError(f"Missing attack in {path}")
        output = Path(bank, "src", f"I{key}-{layer}.wav")
        temp = output.with_suffix(".part")
        with wave.open(str(temp), "wb") as w:
            w.setparams((1, 2, RATE, 0, "NONE", "NONE"))
            w.writeframes(pcm.ljust(7*RATE, b"\0"))
        temp.replace(output)
        print(bank, key, layer, anchor, start, frames, url, flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("bank", nargs="?", choices=["I", "S"])
    parser.add_argument("--workers", type=int, default=6)
    args = parser.parse_args()
    if sys.byteorder != "little":
        raise ValueError("Little endian host required")
    failed = []
    with ThreadPoolExecutor(args.workers) as pool:
        futures = {}
        for bank in args.bank or "IS":
            for folder in ("raw", "src"):
                Path(bank, folder).mkdir(parents=True, exist_ok=True)
            for job, notes in targets(bank).items():
                futures[pool.submit(prepare, job, notes)] = job
        for future in as_completed(futures):
            try:
                future.result()
            except Exception as exc:
                failed.append(futures[future])
                print("failed", futures[future], repr(exc), file=sys.stderr, flush=True)
    if failed:
        sys.exit(f"{len(failed)} failed sources. Rerun to retry.")


if __name__ == "__main__":
    main()
