#!/usr/bin/env python3
"""Check missing-row isolation, break behavior and velocity holdouts."""

import unittest

import numpy as np
from curves import curve, seed, warp
from levels import law
from study import bank, refresh


class GlobalFit(unittest.TestCase):
    def test_mask(self):
        y = np.arange(88, dtype=float)
        mask = y % 7 != 2
        y[~mask] = np.nan
        np.testing.assert_allclose(curve(y, 1, keep=mask), np.arange(88), atol=1e-8)

    def test_register_break(self):
        y = np.r_[np.zeros(75), np.ones(13) * 12]
        np.testing.assert_allclose(curve(y, 1, breaks=[75]), y, atol=1e-8)

    def test_velocity_is_withheld(self):
        x = np.ones((88, 4, 50)) * np.array([0.1, 0.2, 0.4, 1])[None, :, None]
        before = law(x)
        x[:, 1] = np.nan
        for tag, values in law(x).items():
            np.testing.assert_array_equal(values, before[tag])
            self.assertTrue((np.diff(values) > 0).all())

    def test_identity(self):
        dwg = bank("dwg")
        s = seed(dwg)
        for k in dwg:
            refresh(k)
        for a, b in zip(dwg, warp("dwg", dwg, s, s), strict=True):
            np.testing.assert_allclose(a["Hz"], b["Hz"], rtol=1e-10)
            np.testing.assert_allclose(a["Loops"], b["Loops"])
        modal = bank("modal")
        self.assertEqual(modal, warp("modal", modal, s, s))


if __name__ == "__main__":
    unittest.main()
