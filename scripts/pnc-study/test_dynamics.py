#!/usr/bin/env python3
"""Check the per-key curves without using the recording archive."""

import unittest
from pathlib import Path

import numpy as np

from dynamics import ANCHORS, bands, levels


class DynamicsTest(unittest.TestCase):
    def test_exact_balance(self):
        rows = {
            k: [{"velocity": v, "attack_rms": x} for v, x in zip([30, 60, 90], vals)]
            for k, vals in {"57": [2, 4, 8], "60": [1, 3, 7]}.items()
        }
        curves = levels(Path("Disk2"), rows)
        a, b = curves.values()
        np.testing.assert_allclose(a[ANCHORS - 1] / b[ANCHORS - 1], [2, 4 / 3, 8 / 7])
        self.assertAlmostEqual(a[0] * 32, a[31])
        self.assertTrue(np.all(np.diff(b) > 0))

    def test_uncertain_middle(self):
        # A quieter middle strike must not turn a velocity curve backwards.
        rows = {
            k: [{"velocity": v, "attack_rms": x} for v, x in zip([55, 61, 83], vals)]
            for k, vals in {"69": [0.5, 0.4, 1], "72": [0.3, 0.5, 1.1]}.items()
        }
        curves = levels(Path("Schimmel"), rows)
        for curve in curves.values():
            self.assertTrue(np.all(np.diff(curve) > 0))

    def test_timbre_independent_of_gain(self):
        t = np.arange(9600) / 48000
        x = np.sin(2 * np.pi * 440 * t) + 0.5 * np.sin(2 * np.pi * 880 * t)
        a, b = bands(np.array([x, 0.07 * x]), 69)
        np.testing.assert_allclose(a, b, atol=1e-12)
        np.testing.assert_allclose(a[:2], [0.8, 0.2], atol=0.001)


if __name__ == "__main__":
    unittest.main()
