"""Select one noise fit per recorded strike, then recalibrate the combined layers."""
import argparse
import csv
import os
import subprocess
from collections import defaultdict
from pathlib import Path
import tempfile

from banks import build, pack


def choose(options):
    # Compare against quantizing the existing 128-band fit. Constrain regressions
    # in individual metrics, even if another metric would compensate.
    base = options['binary']
    def cost(name):
        spectrum, attack, log_db, decay = options[name]
        bands = 128 if name == 'binary' else int(name)
        return spectrum + .5*attack + log_db + 2*decay + .2*bands/128

    limits = (.5, .5, .3, .15)
    allowed = [name for name in ('32', '64', '128', 'binary')
               if all(x <= y+d for x, y, d in zip(options[name], base, limits))]
    return min(allowed, key=cost)


def select(directory, exe):
    metrics = directory/'metrics.csv'
    if not metrics.exists():
        output = subprocess.check_output([exe, '-test.run=^TestMeasure$'], text=True,
                                         env=dict(os.environ, COMPACT_INPUT=str(directory.resolve())))
        with metrics.open('x') as f:
            for line in sorted(output.splitlines()):
                if line.count(',') == 7:
                    print(line, file=f)
    records = defaultdict(dict)
    with metrics.open() as f:
        for root, layer, name, *metrics in csv.reader(f):
            records[(int(root), int(layer))][name] = tuple(map(float, metrics[:4]))
    dest = directory/'selected'
    dest.mkdir()
    with (dest/'choices.csv').open('x', newline='') as f:
        out = csv.writer(f, lineterminator='\n')
        out.writerow(['root', 'layer', 'variant'])
        for (root, layer), options in sorted(records.items()):
            name = choose(options)
            out.writerow([root, layer, name])
            strike = f'{root}-{layer}.bin'
            (dest/strike).write_bytes((directory/name/strike).read_bytes())
    pack(directory, 'selected', exe)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('directories', nargs='+', type=Path)
    parser.add_argument('--benchmark', action='store_true')
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(dir=Path.home()/'.cache') as tmp:
        exe = build(Path(tmp))
        for folder in args.directories:
            select(folder, exe)
            if args.benchmark:
                pack(folder, 'source', exe)
                subprocess.run([exe, '-test.run=^TestMeasure$'], check=True,
                               env=dict(os.environ, COMPACT_INPUT=str(folder.resolve()),
                                        COMPACT_BENCH='1', GOMAXPROCS='1'))
