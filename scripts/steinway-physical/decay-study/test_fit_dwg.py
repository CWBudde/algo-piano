#!/usr/bin/env python3
"""Check fit invariants and, with a scratch renderer, real velocity separation."""

import os
import unittest
from pathlib import Path

import numpy as np
from fit_dwg import TEST, TRAIN, N, bank, quality, render, update


class JointFit(unittest.TestCase):
    def test_selection(self):
        base = np.ones((3, 9))
        valid, cost = quality(base, base)
        self.assertTrue(valid)
        # Withheld measurements and the diagnostic three-second value cannot select a fit.
        m = base.copy()
        m[:, 6:] = 1e6
        self.assertEqual(quality(m, base), (valid, cost))
        self.assertFalse((TRAIN & TEST).any())
        for col, limit in enumerate([0.28, 0.010, 0.025, 0.5, 0.35, 0.7]):
            m = base.copy()
            m[1, col] += limit + 0.0001
            self.assertFalse(quality(m, base)[0])

    def test_force_order(self):
        key = bank("yamaha-c3")["69"]
        x = np.zeros(9 + 3 * N)
        zero = update(key, x)
        for field in ("Loops", "Force"):
            self.assertEqual(zero[field], key[field])
        x[9 : 9 + N] = 0.2
        y = update(key, x)
        delta = (np.array(y["Force"]) - key["Force"]).reshape(3, 3, 12, 2)
        self.assertTrue(np.all(delta[0, :, :2]))
        self.assertFalse(np.any(delta[1:]))
        self.assertFalse(np.any(delta[:, :, 2:]))
        self.assertEqual(key, bank("yamaha-c3")["69"])

    @unittest.skipUnless(os.getenv("DWG_TEST_DIR"), "requires globalfit renderer")
    def test_simultaneous_differences(self):
        key = bank("yamaha-c3")["69"]
        x = np.zeros(9 + 3 * N)
        x[9::N] = 0.012
        rows = [update(key, x)]
        for i in range(3):
            single = np.zeros_like(x)
            single[9 + i * N] = 0.012
            rows.append(update(key, single))
        waves = render(Path(os.environ["DWG_TEST_DIR"]), 69, rows, seconds=0.5)
        for j in range(3):
            np.testing.assert_array_equal(waves[0, j], waves[j + 1, j])


if __name__ == "__main__":
    unittest.main()
