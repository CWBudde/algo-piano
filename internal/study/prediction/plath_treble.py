"""Measure six treble notes in Niko Plath's CC BY 4.0 dataset, doi:10.5281/zenodo.3271370."""

import argparse
import csv
import io
import zipfile
from pathlib import Path
from urllib.request import Request, urlopen

import numpy as np


KEYS = (81, 84, 88, 93, 98, 101)
STAGES = (7, 8)
FS = 50000
MS = FS // 1000
URL = "https://zenodo.org/api/records/3271370/files/Data.zip/content"
ZIP_SIZE = 4611115433
CENTRAL_DIR = 4610921091
CHANNELS = ("acceleration", "velocity", "left", "right", "ears")


def stem(stage, midi, take):
    sep = "__" if stage == 7 else "_"
    return f"D1_PROD0{stage}_{midi - 20}{sep}0000_M000{take}"


def copy_range(file, start, end):
    expected = f"bytes {start}-{end - 1}/{ZIP_SIZE}"
    req = Request(URL, headers={"Range": f"bytes={start}-{end - 1}"})
    with urlopen(req, timeout=120) as response:
        if response.status != 206 or response.headers.get("Content-Range") != expected:
            raise ValueError(f"server did not return {expected}")
        data = response.read(end - start + 1)
        if len(data) != end - start:
            raise ValueError(f"incomplete range {expected}")
    file.seek(start)
    file.write(data)
    file.flush()


def fetch(path):
    # Sparse ZIP64 archive. Refuse changes to the record layout or any larger download.
    with path.open("xb+") as file:
        copy_range(file, CENTRAL_DIR, ZIP_SIZE)
        with zipfile.ZipFile(file) as archive:
            for stage in STAGES:
                for midi in KEYS:
                    items = [archive.getinfo(stem(stage, midi, take) + ext)
                             for take in range(5) for ext in (".csv", ".txt")]
                    start = end = items[0].header_offset
                    for item in items:
                        if item.header_offset != end or item.flag_bits:
                            raise ValueError("unexpected ZIP layout")
                        end += 30 + len(item.filename) + item.compress_size
                    if end - start > 27_000_000:
                        raise ValueError("unexpected download size")
                    copy_range(file, start, end)


def taper(x):
    return 0.5 - 0.5 * np.cos(np.pi * np.clip(x, 0, 1))


def bands(midi, n):
    f = np.fft.rfftfreq(n, 1 / FS)
    h1 = 442 * 2 ** ((midi - 69) / 12)
    highpass = taper((f - 60) / 40)
    return {
        "wide": highpass * taper((12500 - f) / 1000),
        "low": highpass * taper((min(1200, 0.85 * h1) + 40 - f) / 80),
        "h1": taper((0.08 - abs(f / h1 - 1)) / 0.02),
    }


def metrics(y):
    # -100 to 3900 ms from key-bed peak. Paired channels share the time axis.
    def power(start, end):
        return y[(100 + start) * MS:(100 + end) * MS].mean(axis=0)

    attack = power(-10, 190)
    middle = power(200, 500)
    late = power(500, 1000)
    pre = power(-80, -30)
    tail = power(2500, 3500)
    c = np.vstack((np.zeros(len(CHANNELS)), y[90 * MS:290 * MS].cumsum(axis=0)))
    c /= c[-1]
    peak = c[10 * MS:] - c[:-10 * MS]
    return {
        "peak10_pct": 100 * peak.max(axis=0),
        "peak10_start_ms": peak.argmax(axis=0) / MS - 10,
        "half_ms": (c >= 0.5).argmax(axis=0) / MS - 10,
        "attack_pre_db": 10 * np.log10(attack / pre),
        "middle_attack_db": 10 * np.log10(middle / attack),
        "late_attack_db": 10 * np.log10(late / attack),
        "late_after_onset_db": 10 * np.log10(late / power(100, 200)),
        "late_pre_db": 10 * np.log10(late / pre),
        "late_tail_db": 10 * np.log10(late / tail),
        "attack_power": attack,
    }


def measure(x, midi):
    if (x.ndim != 2 or x.shape[1] != 5 or not np.isfinite(x).all()
            or np.max(abs(np.diff(x[:, 0]) - 1 / FS)) > 1e-9):
        raise ValueError("unexpected response data")
    zero = np.argmax(abs(x[:, 1]))
    force = abs(x[zero, 1])
    if abs(x[zero, 0]) > 0.01 or zero < 100 * MS or len(x) < zero + 3900 * MS:
        raise ValueError("unexpected trigger or duration")
    raw = x[zero - 100 * MS:zero + 3900 * MS, 2:].copy()
    raw -= raw.mean(axis=0)
    edge = taper(np.arange(20 * MS) / (20 * MS))[:, None]
    raw[:len(edge)] *= edge
    raw[-len(edge):] *= edge[::-1]
    spectrum = np.fft.rfft(raw, axis=0)
    velocity = np.zeros(len(spectrum), complex)
    velocity[1:] = spectrum[1:, 0] / (2j * np.pi * np.fft.rfftfreq(len(raw), 1 / FS)[1:])
    spectrum = np.column_stack((spectrum[:, 0], velocity, spectrum[:, 1:]))
    result = {}
    for band, filt in bands(midi, len(raw)).items():
        power = np.fft.irfft(spectrum * filt[:, None], axis=0) ** 2
        result[band] = metrics(np.column_stack((power, power[:, 2:].mean(axis=1))))
    wide = result["wide"]["attack_power"]
    for row in result.values():
        attack = row.pop("attack_power")
        row["force_N"] = np.full(len(CHANNELS), force)
        row["attack_wide_db"] = 10 * np.log10(attack / wide)
    return result


def rows(path):
    with zipfile.ZipFile(path) as archive:
        for stage in STAGES:
            for midi in KEYS:
                takes = []
                for take in range(5):
                    data = archive.read(stem(stage, midi, take) + ".csv")
                    x = np.loadtxt(io.BytesIO(data), delimiter=";", skiprows=1)
                    takes.append(measure(x, midi))
                for band in takes[0]:
                    stats = {k: np.stack([t[band][k] for t in takes]) for k in takes[0][band]}
                    # Calculate paired differences within a take before aggregation.
                    for metric in ("peak10_pct", "late_attack_db", "late_after_onset_db"):
                        values = stats[metric]
                        stats[metric + "_vs_velocity"] = values - values[:, [CHANNELS.index("velocity")]]
                    if not all(np.isfinite(v).all() for v in stats.values()):
                        raise ValueError("nonfinite summary")
                    for i, channel in enumerate(CHANNELS):
                        row = dict(stage=stage, midi=midi, band=band, channel=channel, takes=len(takes))
                        for k, v in stats.items():
                            row[k] = np.median(v[:, i])
                        for k in ("peak10_pct_vs_velocity", "late_attack_db_vs_velocity",
                                  "late_pre_db", "late_tail_db"):
                            row[k + "_min"] = stats[k][:, i].min()
                            row[k + "_max"] = stats[k][:, i].max()
                        yield {k: f"{v:.3f}" if isinstance(v, np.floating) else v for k, v in row.items()}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("archive", type=Path)
    parser.add_argument("output", type=Path)
    parser.add_argument("--fetch", action="store_true", help="create a private sparse ZIP via HTTP ranges")
    args = parser.parse_args()
    if args.fetch:
        fetch(args.archive)
    results = list(rows(args.archive))
    with args.output.open("x", newline="") as file:
        writer = csv.DictWriter(file, results[0], lineterminator="\n")
        writer.writeheader()
        writer.writerows(results)


if __name__ == "__main__":
    main()
