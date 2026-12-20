"""Necessary MIDI resolution for monotone travel through measured speed probes."""
import math


def intervals(samples, limit=3.0):
    """Lower bound on the number of bins for every suffix of a grid.

    Each sample is a vector of levels (keys and channels). A bin may
    contain *no* pair whose absolute change exceeds limit in any channel,
    even between MIDI samples. Its boundaries can occur anywhere. For
    two observations separated by d dB, at least ceil(d/limit)-1 bin
    boundaries must lie strictly between them. Add such requirements
    only on disjoint open intervals, maximizing over partitions. We make
    no continuity or slope estimate from the samples.
    """
    if not samples or not samples[0] or limit <= 0:
        raise ValueError("empty grid or invalid tolerance")
    n = len(samples)
    need = [1]*n
    for i in range(n-2, -1, -1):
        need[i] = max(need[j] + max(0, math.ceil(max(abs(a-b) for a,b in
                      zip(samples[i], samples[j], strict=True))/limit)-1)
                      for j in range(i+1, n))
    return need


def bounds(raw):
    """Count only grid speeds common to every split or within a split."""
    rows = {}
    for trial in ("grid", "gravity"):
        for (key, held), series in raw[trial].items():
            for i, row in enumerate(series):
                rows[trial, held, key, i] = row
    for trial in ("grid", "gravity"):
        for held in (32, 80, 127, 0):
            keys = sorted((k,v) for k,v in raw[trial] if not held or held == v)
            for view in ("Wide", "PitchBand", "Both"):
                channels = ("Wide", "PitchBand") if view == "Both" else (view,)
                last = min(raw["original"][k,v][-1]["Speed"] for k,v in keys)
                speeds = [r["Speed"] for r in raw[trial][keys[0]] if r["Speed"] <= last]
                samples = [[rows[trial,v,k,i][c] for k,v in keys for c in channels]
                           for i in range(len(speeds))]
                for speed, need in zip(speeds, intervals(samples)):
                    yield trial, held, view, speed, speeds[-1], need


def curve(anchor, exponent, minimum, initial):
    """Return contact speeds for a cubic in log release speed below 32."""
    barrier = 2*9.81*.0012
    high = math.sqrt(anchor**2+barrier)
    end = 31*exponent/32 * (anchor/high)**2
    rise = math.log(high/minimum)
    # Certify a positive derivative on the entire segment by the
    # nonnegative Bernstein coefficients of the derivative.
    if min(initial*rise, end, (3-initial)*rise-end) <= 0:
        return None
    def speed(t):
        log_ratio = t*rise+t*t*(t-1)*(end-rise)+(initial-1)*rise*t*(1-t)**2
        return math.sqrt((minimum*math.exp(log_ratio))**2-barrier)
    return [speed(i/31) for i in range(32)]


def screen(raw, gap=.0012, allowed=None):
    """Worst within-step span, including intervening grid samples.

    Linear interpolation between 5 mm/s speed probes is only used to
    screen control laws. The selected law needs a fresh direct solve.
    Each key and split must share the same two global parameters.
    """
    table = []
    for (key, held), rows in raw["gravity"].items():
        channels = [[r[ch] for r in rows] for ch in ("Wide", "PitchBand")]
        table.append((key, held, channels))
    for mm in range(180, 451, 5):
        for factor in range(1, 16):
            if allowed is not None and (mm, factor/10) not in allowed:
                continue
            indices = {}
            for v in (32, 80, 127):
                anchor = raw["original"][25, v][-1]["Speed"]
                points = curve(anchor, 1.25 if v == 127 else 1, mm/1000, factor/10)
                if points is None:
                    break
                indices[v] = [math.sqrt(u*u+19.62*(.0012-gap))*200-2 for u in points]
            if len(indices) != 3:
                continue
            by_key = {}
            for key, held, channels in table:
                worst = by_key.setdefault(key, [0., 0.])
                for column, xs in enumerate(channels):
                    last = None
                    for y in indices[held]:
                        i = math.floor(y)
                        z = xs[i]+(y-i)*(xs[i+1]-xs[i])
                        if last is not None:
                            subset = [last, z, *xs[lo:i+1]]
                            worst[column] = max(worst[column], max(subset)-min(subset))
                        last, lo = z, i+1
            yield mm, factor/10, by_key

def regulation(raw, fits):
    """Stress the nominal passing controls at eight more let-off distances."""
    passing = {(m,f) for m,f,levels in fits if max(map(max,levels.values())) <= 2.75}
    for i in range(9):
        gap = .0012 if i == 4 else .0254/32*(1+i/8)
        for m,f,levels in screen(raw, gap, passing):
            yield m,f,round(1000*gap,8),round(max(map(max,levels.values())),8)
