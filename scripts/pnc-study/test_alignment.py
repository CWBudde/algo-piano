#!/usr/bin/env python3
import unittest

import numpy as np

from alignment import analyze


class AlignmentTest(unittest.TestCase):
    sr = 48000

    def setUp(self):
        rng = np.random.default_rng(42)
        t = np.arange(2 * self.sr) / self.sr
        self.solos = np.array(
            [
                (
                    np.sin(2 * np.pi * f * t)
                    + 0.4 * np.sin(2 * np.pi * 2.003 * f * t)
                    + 0.25 * rng.normal(size=len(t)) * np.exp(-t * 15)
                )
                * np.exp(-t * 2)
                for f in (220, 261.63, 329.63)
            ]
        )

    def test_linear_null(self):
        # Generate the mixture independently of the alignment implementation.
        lags = np.array([-156.5, 0.0, 1751.25])
        gains = np.array([0.63, 1.4, 0.94])
        t = np.arange(self.solos.shape[1])
        chord = sum(
            g * np.interp(t - lag, t, x, left=0, right=0)
            for x, lag, g in zip(self.solos, lags, gains)
        )
        # np.interp sets the first boundary-crossing sample to zero.
        chord[1751] += 0.75 * gains[2] * self.solos[2, 0]
        result = analyze(chord, self.solos)
        for i in range(3):
            self.assertAlmostEqual(
                result[f"lag_ms_{i + 1}"] * self.sr / 1000, lags[i], places=4
            )
            self.assertAlmostEqual(result[f"gain_{i + 1}"], gains[i], places=5)
        self.assertLess(result["fit_test_db"], -110.0)
        self.assertLess(result["timing_test_db"], result["raw_test_db"])
        self.assertGreater(result["timing_test_db"], -20.0)

    def test_held_out_change(self):
        chord = self.solos.sum(axis=0)
        chord[self.sr // 3 :] *= 0.5
        result = analyze(chord, self.solos)
        self.assertLess(result["fit_train_db"], -110.0)
        self.assertAlmostEqual(result["fit_test_db"], 0.0, places=6)

    def test_periodic_ambiguity(self):
        t = np.arange(2 * self.sr) / self.sr
        tones = np.sin(2 * np.pi * np.array([200.0, 300.0, 400.0])[:, None] * t)
        result = analyze(tones.sum(axis=0), tones)
        for i in range(3):
            self.assertLess(result[f"margin_{i + 1}"], 1e-6)

    def test_boundary(self):
        offset = round(self.sr * 0.060)
        chord = self.solos[1:].sum(axis=0)
        chord[offset:] += self.solos[0, :-offset]
        result = analyze(chord, self.solos)
        self.assertEqual(result["bound_1"], 1)
        self.assertAlmostEqual(result["lag_ms_1"], 60.0, places=4)


if __name__ == "__main__":
    unittest.main()
