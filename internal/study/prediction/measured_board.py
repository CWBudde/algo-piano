"""Reproduce the two independent figure checks in measured-board.md.

Requires Python 3.10+ and Poppler. Supply the two public reports as PDFs.
No recorded keys, fitted pianos or synthesized signals are used.
"""

import argparse
from bisect import bisect_left, bisect_right
from hashlib import sha256
from itertools import combinations
from math import hypot, sqrt
from pathlib import Path
from statistics import correlation, linear_regression, mean, median
import subprocess
from tempfile import TemporaryDirectory


def pixels(path, kind, expected):
    with path.open('rb') as f:
        if f.readline().strip() != kind or tuple(map(int, f.readline().split())) != expected:
            raise ValueError(f'Unexpected Poppler image layout in {path.name}')
        if f.readline().strip() != b'255':
            raise ValueError('Expected 8-bit image')
        return f.read()


def trace(suzuki, page, folder):
    """Digitize Suzuki Fig. 22 or 23, allowing for slight scan rotation."""
    subprocess.run(['pdftoppm', '-scale-to', '2520', '-f', str(page), '-l',
                    str(page), '-gray', '-singlefile', suzuki, folder / 'plot'], check=True)
    data = pixels(folder / 'plot.pgm', b'P5', (1783, 2520))
    # Work in 840-pixel page coordinates. x increases toward smaller ordinates,
    # y increases toward smaller frequencies. Top left plot value is (10 Hz, 1).
    if page == 40:
        x0, y0, span, unit = 136.9, 538.3, 288.4, 180.7
    else:
        x0, y0, span, unit = 153.6, 544.7, 289.2, 181.0

    def read(freq):
        y = y0 - (freq - 10) * span / 200
        ink = []
        for j in range(158 * 3, 348 * 3):
            x = j / 3
            row = round(3 * (y + .011 * (x - x0)))
            if data[row * 1783 + j] < 128:
                ink.append(x)
        # In Fig. 22 both lines approach one another above 100 Hz.
        # Approximate their outer envelope, inset by one pixel for line weight.
        x = min(ink) + 1 if page == 40 else median(ink)
        return 1 - (x - x0 - .011 * (y0 - y)) / unit

    return read


def block_error(points, width, feature):
    residuals = []
    for lo in range(100, 210, width):
        train = [(feature(f, b), z) for f, z, b in points if not lo <= f < lo + width]
        slope, intercept = linear_regression(*zip(*train))
        residuals.extend(slope * feature(f, b) + intercept - z
                         for f, z, b in points if lo <= f < lo + width)
    return sqrt(mean(e ** 2 for e in residuals))


def radiation(suzuki, folder):
    resistance, beta = (trace(suzuki, p, folder) for p in (40, 41))
    print('Suzuki Figs. 22–23, frequency in Hz, normalized resistance and beta')
    for f in (107, 116, 128, 136, 147, 168, 192):
        print(f, round(resistance(f), 4), round(beta(f), 4))
    for shift in (0, -1, 1):
        points = [(f, resistance(f), beta(f + shift)) for f in range(100, 210)]
        coeff = correlation(*zip(*[(z, b ** 2) for _, z, b in points]))
        print('Shift in Hz, correlation with beta squared', shift, round(coeff, 4))
        for width in (10, 20):
            print('Block width, RMSE with frequency and with beta squared', width,
                  round(block_error(points, width, lambda f, b: f), 4),
                  round(block_error(points, width, lambda f, b: b ** 2), 4))


# Table 4.2 (cm) and black marker centers from Figs. 6.5 and 6.6 (pixels).
KEYS = [41, 43, 46, 50, 54, 59, 65, 73, 83, 94]
DRIVES = [(30.5, 203), (35.5, 187), (43.5, 167), (52, 143.5), (62.6, 120.5),
          (71.5, 103), (81.5, 84.5), (93, 69.5), (109, 56.5), (125.5, 48.5)]
MARKS = [
    [(170, 316), (199, 405), (247, 517), (297, 649), (359, 778),
     (412, 875), (471, 978), (539, 1063), (633, 1135), (731, 1180)],
    [(155, 308), (187, 402), (236, 520), (289, 659), (354, 795),
     (411, 898), (473, 1007), (544, 1096), (643, 1172), (747, 1220)],
]


def geometry():
    def miss(i, left, right):
        t = (KEYS[i] - KEYS[left]) / (KEYS[right] - KEYS[left])
        return hypot(*(a + t * (b - a) - c for a, b, c in
                       zip(DRIVES[left], DRIVES[right], DRIVES[i])))

    inner = range(1, len(DRIVES) - 1)
    for label, errors in [('endpoints', [miss(i, 0, -1) for i in inner]),
                          ('bracketing', [miss(i, i-1, i+1) for i in inner])]:
        print('Bridge interpolation, median/max cm', label, median(errors), max(errors))


def coordinate(marks, axis):
    pairs = [(point[axis], pixel[axis]) for point, pixel in zip(DRIVES, marks)]
    a, b = linear_regression(*zip(*pairs))
    if max(abs(a * x + b - y) for x, y in pairs) > 2:
        raise ValueError('Check drive marker registration')
    return lambda x: round(a * x + b)


def color(raw, x, y, extend):
    # Median over nine small offsets reduces the effect of thin outlines.
    rgb = []
    for j in (-4, 0, 4):
        for i in (-4, 0, 4):
            if not (0 <= x + i < 878 and 0 <= y + j < len(raw) // (3 * 878)):
                raise ValueError('Grid crosses panel edge')
            t = ((y + j) * 878 + x + i) * 3
            rgb.append(raw[t:t+3])
    red, green, blue = map(median, zip(*rgb))
    # A monotone proxy along blue-white-yellow-red, with an alternate
    # ordering of warm colors to check the sensitivity to this assumption.
    score = red - blue
    if extend and red > blue:
        score += max(0, 200 - green)
    return score


def ranks(values):
    ordered = sorted(values)
    return [(bisect_left(ordered, x) + bisect_right(ordered, x)) / (2 * len(values))
            for x in values]


def interior(delta):
    # Coarse common interior from the two plot outlines, with a stepped
    # right boundary. Exclude all markers in every panel before ranking.
    boundary = [(70, 136), (80, 124), (90, 112), (110, 100),
                (132, 94), (162, 90), (202, 86), (241, 80)]
    for y in range(52 + delta, 241, 4):
        limit = next(xmax for ymax, xmax in boundary if y <= ymax)
        for x in range(10 + delta, limit + 1, 4):
            if all(hypot(x - u, y - v) >= 3 for u, v in DRIVES):
                yield x, y


def spatial(images, marks, delta, extend):
    dx, dy = coordinate(marks, 0), coordinate(marks, 1)
    places = list(interior(delta))
    fields = [ranks([color(img, dx(x), dy(y), extend) for x, y in places]) for img in images]
    pairs = [correlation(a, b) for a, b in combinations(fields, 2)]
    held, pooled, nearest, nearby, coverage = [], [], [], [], []
    for i, field in enumerate(fields):
        others = [v for j, v in enumerate(fields) if j != i]
        prediction = ranks([median(col) for col in zip(*others)])
        held.append(correlation(field, prediction))
        pooled.append(correlation(field, ranks([mean(col) for col in zip(*others)])))
        u, v = DRIVES[i]
        distances = sorted((hypot(s - u, t - v), j)
                           for j, (s, t) in enumerate(DRIVES) if j != i)
        neighbors = [fields[j] for _, j in distances[:2]]
        nearest.append(correlation(field, ranks([mean(col) for col in zip(*neighbors)])))
        local = [hypot(x - u, y - v) < 30 for x, y in places]
        nearby.append(mean(flag for flag, rank in zip(local, field) if rank > .9))
        coverage.append(mean(local))
    print('Grid shift, extended color scale, grid size', delta, extend, len(places))
    print('Pairwise median, held min/median/max, local share of top decile, area share',
          *(round(x, 4) for x in (median(pairs), min(held), median(held),
                                  max(held), median(nearby), median(coverage))))
    print('Median correlations with means over nine and nearest two, local wins against each baseline',
          round(median(pooled), 4), round(median(nearest), 4),
          *(sum(a > b for a, b in zip(nearest, control)) for control in (held, pooled)))


def patterns(plath, folder):
    subprocess.run(['pdfimages', '-f', '119', '-l', '120', plath, folder / 'map'], check=True)
    for group, height in enumerate([1559, 1277]):
        print('Plath Fig.', '6.5' if group == 0 else '6.6')
        images = [pixels(folder / f'map-{10 * group + i:03}.ppm', b'P6', (878, height))
                  for i in range(10)]
        for delta, extend in [(0, True), (2, True), (0, False)]:
            spatial(images, MARKS[group], delta, extend)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('suzuki', type=Path)
    parser.add_argument('plath', type=Path)
    args = parser.parse_args()
    for path, digest in [
        (args.suzuki, '0b0ecd491b98ca82ac7e2c6d59fd45023a94e39807b4e8b5c97f790bc84d013e'),
        (args.plath, '0506189ee75421f59be9b4bd56ecf9ba714c537e5380d1f814c5f76345ef433b'),
    ]:
        if sha256(path.read_bytes()).hexdigest() != digest:
            raise ValueError(f'Expected the PDF version specified in measured-board.md for {path}')
    with TemporaryDirectory() as work:
        radiation(args.suzuki, Path(work))
        geometry()
        patterns(args.plath, Path(work))
