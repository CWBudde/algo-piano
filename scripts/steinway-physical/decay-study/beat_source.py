#!/usr/bin/env python3
"""Measure low-order complex partials in the uncropped F4 and E5 references."""

import csv
import sys
from pathlib import Path

import numpy as np
from focus_long import FS, NAME, Target, original
from scipy.signal import find_peaks


def extract(x, hz):
    """Demodulate every 50 ms, centered in a 250 ms Hann window."""
    t = np.arange(4, 215) / 20
    window = np.hanning(FS // 4)
    idx = np.arange(len(window)) - len(window) // 2
    kernel = np.exp(-2j * np.pi * hz[:, None] * idx / FS) * window * (2 / window.sum())
    z = x[:, (t * FS).round().astype(int)[:, None] + idx] @ kernel.T
    return t, z * np.exp(-2j * np.pi * t[:, None] * hz)


def spectrum(z, t, hz):
    """Maxima in descending level order. Padding interpolates the spectrum."""
    late = z[t > 2]
    amp = abs(np.fft.fftshift(np.fft.fft(late * np.hanning(len(late)), 4000)))
    peaks = find_peaks(amp)[0]
    idx = peaks[np.argsort(-amp[peaks])[:3]]
    return hz + (idx - 2000) * 0.005, 20 * np.log10(amp[idx] / amp.max())


def events(t, z, center, windows):
    db = 20 * np.log10(abs(z) / np.sqrt(2))
    peak_hz, peak_db = spectrum(z, t, center)
    # Phase relative to a stationary sinusoid at the strongest late peak.
    residual = z * np.exp(-2j * np.pi * (peak_hz[0] - center) * t)
    for name, lo, hi in windows:
        sign = 1 if name.startswith("dip") else -1
        i = np.argmin(np.where((t >= lo) & (t <= hi), db * sign, np.inf))
        angle = np.angle(residual[i + 3] * residual[i - 3].conjugate(), deg=True)
        yield [
            name,
            t[i],
            round(db[i], 2),
            round(angle, 1),
            *peak_hz.round(3),
            *peak_db[1:].round(1),
        ]


def main(d):
    writer = csv.writer(sys.stdout, lineterminator="\n")
    writer.writerow(
        [
            "midi",
            "velocity",
            "partial",
            "event",
            "time_s",
            "db",
            "residual_deg",
            "hz1",
            "hz2",
            "hz3",
            "rel2_db",
            "rel3_db",
        ]
    )
    plans = {
        65: {
            2: [
                ("dip1", 2.6, 3.3),
                ("crest1", 3.6, 4.2),
                ("dip2", 4.4, 5),
                ("crest2", 5.2, 6),
            ],
            3: [("crest1", 2.6, 3.4), ("dip2", 4.1, 5.05)],
        },
        76: {
            1: [
                ("dip1", 2.6, 3.3),
                ("crest1", 3.3, 3.9),
                ("dip2", 5, 5.6),
                ("crest2", 7, 7.8),
            ]
        },
    }
    for n, partials in plans.items():
        h = Target(d, NAME, n).h[:3]
        x = original(d, n)
        x /= np.sqrt(np.mean(x[:, :4800] ** 2, axis=1, keepdims=True))
        t, y = extract(x, h)
        for k, windows in partials.items():
            for v, z in zip([32, 80, 127], y[:, :, k - 1]):
                for row in events(t, z, h[k - 1], windows):
                    writer.writerow([n, v, k, *row])


if __name__ == "__main__":
    main(Path(sys.argv[1]))
