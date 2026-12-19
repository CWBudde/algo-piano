"""Pack calibrated, single-strike CPB1 sweeps into an adaptive CPB2 bank."""
import argparse
import csv
import gzip
import math
from pathlib import Path
import struct


def load(path):
    blob = path.read_bytes()
    data = gzip.decompress(blob)
    magic, voices, rows = struct.unpack_from("<4sHH", data)
    if magic != b"CPB1" or not 1 <= voices == rows <= 88:
        raise ValueError("expected one CPB1 strike per key")
    # Keep credits in gzip Extra and Comment. Reject unsupported header flags.
    if blob[3] & ~20:
        raise ValueError("unexpected gzip metadata")
    end = 10
    if blob[3] & 4:
        end += 2 + struct.unpack_from("<H", blob, end)[0]
    if blob[3] & 16:
        end = blob.index(0, end) + 1
    pos = 8 + rows * 55
    strikes = {}
    for i in range(rows):
        row = data[8 + 55*i:8 + 55*(i+1)]
        key = row[0]
        if key in strikes or data[pos] != key or any(
            struct.unpack_from("<H", row, offset)[0] != i for offset in (1, 19, 37)
        ):
            raise ValueError("unexpected strike order or layer mapping")
        modes, knots, bands = struct.unpack_from("<HHH", data, pos+11)
        stop = pos + 33 + 4*knots
        meta = bytearray(data[pos:stop])
        times = bytearray()
        values = []
        pos = stop
        for _ in range(modes):
            count = struct.unpack_from("<H", data, pos+8)[0]
            meta.extend(data[pos:pos+10])
            pos += 10
            start = pos
            for _ in range(count-1):
                while data[pos] >= 128:
                    pos += 1
                pos += 1
            times.extend(data[start:pos])
            scale = struct.unpack_from("<f", data, pos)[0]
            controls = struct.unpack_from(f"<{2*count}e", data, pos+4)
            pos += 4 + 4*count
            peak = max(map(abs, controls)) or 1
            meta.extend(struct.pack("<f", scale*peak/511))
            values.extend(511 + round(511*x/peak) for x in controls)
        stop = pos + 4 + knots*bands
        meta.extend(data[pos:stop])
        pos = stop
        strikes[key] = row, meta, times, values
    if pos != len(data):
        raise ValueError("invalid CPB1 length")
    return blob[:end], strikes


def pack(baseline, sweep, tolerance):
    header, original = load(baseline)
    budgets = sorted(int(p.stem) for p in sweep.glob("*.csv") if p.stem.isdigit())
    if not budgets or budgets[-1] != 2048:
        raise ValueError("expected 2048.csv reference scores")
    banks = {2048: original}
    scores = {}
    for budget in budgets:
        if budget != 2048:
            credit, bank = load(sweep / f"{budget}.bin.gz")
            if credit != header or list(bank) != list(original):
                raise ValueError("inconsistent attribution or keyboard")
            banks[budget] = bank
        with (sweep / f"{budget}.csv").open() as f:
            rows = [list(map(float, r)) for r in csv.reader(f)]
        if len(rows) != len(original) or any(
            len(r) != 3 or not all(map(math.isfinite, r)) for r in rows
        ):
            raise ValueError("expected overall, attack and decay errors per key")
        scores[budget] = rows

    rows, meta, times, low, high = (bytearray() for _ in range(5))
    for i, key in enumerate(original):
        budget = next(b for b in budgets if all(
            x <= ref+tolerance for x, ref in zip(scores[b][i], scores[2048][i])
        ))
        row, strike, deltas, codes = banks[budget][key]
        if len(codes) != 2*budget:
            raise ValueError("score and bank budget mismatch")
        print(key, budget)
        rows.extend(row)
        meta.extend(strike)
        times.extend(deltas)
        for code in codes:
            shift = 2*(len(low) % 4)
            if not shift:
                high.append(0)
            high[-1] |= (code >> 8) << shift
            low.append(code & 255)
    count = len(original)
    raw = (struct.pack("<4sHH", b"CPB2", count, count) + rows
           + struct.pack("<II", len(times), len(low)) + times + low + high + meta)
    return header + gzip.compress(raw, compresslevel=9, mtime=0)[10:]


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("baseline", type=Path)
    parser.add_argument("sweep", type=Path)
    parser.add_argument("output", type=Path)
    parser.add_argument("--tolerance", type=float, default=0.3)
    args = parser.parse_args()
    data = pack(args.baseline, args.sweep, args.tolerance)
    with args.output.open("xb") as f:
        f.write(data)
