"""Calibrate candidate strikes with the player and write web and outer-key banks."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import tempfile

from pack import write_bank


def build(work):
    folder = Path(__file__).resolve().parent
    root = folder.parents[1]
    overlay = work/'overlay.json'
    overlay.write_text(json.dumps({'Replace': {
        str(root/'internal/compact/calibrate_test.go'): str(folder/'calibrate.go.in'),
        str(root/'internal/compact/measure_test.go'): str(folder/'measure.go.in')}}))
    exe = work/'calibrate'
    subprocess.run(['go', 'test', '-c', '-overlay='+str(overlay), '-o', exe,
                    './internal/compact'], cwd=root, check=True)
    return exe


def pack(directory, variant, exe):
    folder = directory/variant
    if variant == 'source':
        folder.mkdir(exist_ok=True)
    anchors = json.loads((directory/'anchors.json').read_text())
    subprocess.run([exe, '-test.run=^TestCalibrateCompact$'], check=True,
                   env=dict(os.environ, COMPACT_INPUT=str(directory.resolve()),
                            COMPACT_VARIANT=variant))
    if variant == 'source':
        return
    levels = json.loads((folder/'levels.json').read_text())
    for web in (True, False):
        voices, rows = {}, {}
        for n in sorted(map(int, anchors)):
            if (48 <= n <= 83) != web:
                continue
            row = []
            for layer, root in enumerate(anchors[str(n)]):
                key = f'{root}-{layer}'
                idx = voices.setdefault(key, len(voices))
                row.append((idx, *levels[str(n)][layer]))
            rows[n] = row
        if rows:
            dest = folder/('web.bin.gz' if web else 'outer.bin.gz')
            write_bank(dest, [(folder/(k+'.bin')).read_bytes() for k in voices], rows)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('directories', nargs='+', type=Path)
    parser.add_argument('--variants', nargs='+', default=['binary', '32', '64', '128'])
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(dir=Path.home()/'.cache') as tmp:
        exe = build(Path(tmp))
        for directory in args.directories:
            for variant in args.variants:
                pack(directory, variant, exe)
