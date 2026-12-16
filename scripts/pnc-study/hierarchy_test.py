#!/usr/bin/env python3
"""Synthetic invariance and interpolation checks for the strike hierarchy."""

import unittest
from pathlib import Path

import numpy as np

from hierarchy import ANCHORS, pool, volume
from hierarchy_report import balance


class HierarchyTest(unittest.TestCase):
    def setUp(self):
        self.keys = np.array([57, 60, 64, 69, 72, 76])

    def test_pitch_velocity_interaction(self):
        data = (self.keys[:, None] - 60) * np.array([-0.02, 0.01, 0.04])
        for local in (True, False):
            np.testing.assert_allclose(pool(self.keys, data, local), data, atol=1e-12)

    def test_partial_pooling(self):
        data = np.zeros((6, 3, 12))
        data[1, 1, 3] = 4
        shared = pool(self.keys, data, False)
        local = pool(self.keys, data, True)
        np.testing.assert_allclose(local - shared, 0.8 * (data - shared))
        self.assertLess(shared[1, 1, 3], 0.3)
        self.assertEqual(local[1, 0, 3], 0)

    def test_monotonic_levels(self):
        # A steep rise concentrated on the highest key can make
        # extrapolated shared soft and middle anchors cross.
        data = {
            str(k): [
                {"velocity": v, "attack_rms": a}
                for v, a in zip([30, 60, 90], [1, 1.001 if k < 69 else 2, 3])
            ]
            for k in self.keys
        }
        for local in (True, False):
            curves = volume(data, Path("Disk2"), local)
            for x in curves.values():
                self.assertTrue(np.all(np.diff(x) > 0))
                self.assertAlmostEqual(x[0] * 32, x[ANCHORS[0] - 1])

    def test_balance_is_relative(self):
        a = np.array([1.0, 2.0, 4.0])[:, None]
        np.testing.assert_allclose(balance(a), balance(3 * a), atol=1e-12)
        self.assertAlmostEqual(balance(a)[2], 20 * np.log10(2))


if __name__ == "__main__":
    unittest.main()
