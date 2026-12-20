"""Reproduce rigid-contact and action checks in docs/experiments/felt-evidence.md."""
from array import array
from itertools import accumulate
from math import gamma, isclose, pi, sqrt
from pathlib import Path
from statistics import median
import sys

# Stulov (2005), Fig. 4 and pp. 9–11. Durations as reported to 0.1 ms
# by Kartofelev and Stulov (2014), Fig. 1. Speeds are preset values.
MEASURED = ((0.74, 2.5), (1.00, 2.0), (1.31, 1.7))
POWER, EPSILON, TAU = 3.95, 0.992, 0.002  # relaxation in ms


def pulse(law, scale, speed, step):
    """Time to first zero force, peak compression, and rebound fraction.

    Use mm, ms and scale = instantaneous stiffness / mass in N/mm^p/g.
    Integrate the rigid-target ODE without gravity as in the fitted study.
    The memory variable is an exponential average of positive depth^p.
    """
    if law == 'memory':
        def rates(x, v, memory):
            z = max(x, 0.)**POWER
            return v, -scale * (z - EPSILON * memory), (z - memory) / TAU
    else:
        def rates(x, v, memory):
            if law == 'tangent':
                # First-order expansion of the memory term, in ms.
                a = max(x, 0.)**(POWER - 1) * (
                    (1 - EPSILON)*x + EPSILON*TAU*POWER*v)
            else:
                p, loss = law
                a = max(x, 0.)**p * (1 + loss*v/(1+abs(v)))
            return v, -scale * a, 0.

    x, v, memory, maximum = 0., speed, 0., 0.
    h = step/2
    for i in range(int(100/step)):
        x1, v1, m1 = rates(x, v, memory)
        x2, v2, m2 = rates(x+h*x1, v+h*v1, memory+h*m1)
        x3, v3, m3 = rates(x+h*x2, v+h*v2, memory+h*m2)
        x4, v4, m4 = rates(x+step*x3, v+step*v3, memory+step*m3)
        x += step * (x1 + 2*x2 + 2*x3 + x4)/6
        v += step * (v1 + 2*v2 + 2*v3 + v4)/6
        memory += step * (m1 + 2*m2 + 2*m3 + m4)/6
        maximum = max(maximum, x)
        if v < 0 and rates(x, v, memory)[1] >= 0:
            return (i+1)*step, maximum, -v/speed
    raise ArithmeticError("no release within 100 ms")


def calibrate(law):
    """Match the central 2 ms duration by varying stiffness/mass only."""
    low, high = 0.01, 1e5
    for _ in range(24):
        scale = sqrt(low * high)
        if pulse(law, scale, 1., .0005)[0] > 2.:
            low = scale
        else:
            high = scale
    return sqrt(low*high)


def report():
    # Cross-check the integrator on pure elastic contact for known
    # peak indentation, time to separation, and conservation of energy.
    for p in (2., 2.5, 3.):
        x = ((p+1)/2)**(1/(p+1))
        t = 2*x*sqrt(pi)*gamma(1+1/(p+1))/gamma(.5+1/(p+1))
        ms, depth, rebound = pulse((p, 0.), 1., 1., .0005)
        if not (abs(ms-t) <= .00051 and abs(depth-x) < 1e-6 and abs(rebound-1) < 1e-9):
            raise ArithmeticError("elastic check failed")

    memory_scale = calibrate('memory')
    for law in ((2., .5), (2.5, .5), (3., .5), (POWER, .5), 'memory', 'tangent'):
        # A first-order approximation has to work with the same parameters.
        scale = memory_scale if law in ('memory', 'tangent') else calibrate(law)
        print(f'{law} scale {scale:.6g}')
        for speed, observed in (*MEASURED, (.2, None), (.1, None), (.03, None)):
            coarse = pulse(law, scale, speed, .0005)
            ms, depth, rebound = pulse(law, scale, speed, .00025)
            if not (abs(coarse[0]-ms) <= .00051 and isclose(coarse[1], depth, abs_tol=1e-6)
                    and isclose(coarse[2], rebound, abs_tol=1e-6) and 0 < rebound <= 1):
                raise ArithmeticError("unresolved pulse")
            if law == 'tangent':
                reference = pulse('memory', scale, speed, .00025)
                relative = [abs(a/b - 1) for a, b in zip((ms, depth, rebound), reference)]
                if relative[0] > .005 or max(relative[1:]) > .0005:
                    raise ArithmeticError("unexpected approximation error")
            elif speed == 1 and abs(ms - observed) > .001:
                raise ArithmeticError("anchor mismatch")
            print(f'  {speed:.2f} m/s  {ms:.5f} ms  {depth:.5f} mm  '
                  f'rebound {rebound:.4f}  observed ms {observed}')


def width(acceleration, i, ms, baseline):
    """Time between 10% and 90% of local positive pulse area, in ms."""
    n = 20 * ms
    area = list(accumulate(max(0., a - baseline)
                           for a in acceleration[i-n:i+n+1]))

    def crossing(fraction):
        target = fraction * area[-1]
        j = next(j for j, a in enumerate(area) if a >= target)
        start = area[j-1] if j else 0.
        return (j + (target-start)/(area[j]-start)) / 20

    return crossing(.9) - crossing(.1)


def action(folder):
    """Use exactly the same event detector and velocities as the launch study."""
    from launch_evidence import peaks, stroke

    usable = []
    for run in range(1, 5):
        key, hammer = array('d'), array('d')
        with (folder / f'keystrokes_run{run}.csv').open() as f:
            header = next(f).split(',')
            if not header[2].startswith('Key Y') or not header[5].startswith('Hammer Y'):
                raise ValueError('Unexpected sensor channels')
            for line in f:
                fields = line.split(',')
                key.append(float(fields[2]))
                hammer.append(float(fields[5]))
        hits = peaks(hammer)
        if len(hits) != (19 if run == 1 else 20):
            raise ValueError('Unexpected contact count')
        within = [i for i in hits if max(map(abs, hammer[i-100:i+101])) <= 491]
        print('run, pulses, within nominal range', run, len(hits), len(within))
        for i in within:
            widths = [width(hammer, i, ms, g)
                      for ms, g in [(4, 0), (3, 0), (5, 0), (4, 9.81)]]
            usable.append((stroke(key, hammer, i)[1], hammer[i], *widths))
    usable.sort()
    half = len(usable)//2
    print('medians: velocity, peak, width (±4 ms, ±3 ms, ±5 ms, ±4 ms minus g)')
    for group in (usable[:half], usable[half:]):
        print(len(group), *(round(median(column), 4) for column in zip(*group)))


if __name__ == '__main__':
    report()
    if len(sys.argv) > 1:
        action(Path(sys.argv[1]))
