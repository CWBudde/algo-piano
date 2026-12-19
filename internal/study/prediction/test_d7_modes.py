import unittest

import numpy as np

from d7_modes import (CENTER, FUTURE, PREFIX, RATE, baseband, basis, equal_split,
                      frequencies, lower_bounds, measure, poles, response, stack)


class RingDownTests(unittest.TestCase):
    def setUp(self):
        offsets = np.array([-9, -7, -1, 2, 14, 17])
        self.z = 2j*np.pi*offsets-np.array([6, 8, 5, 7, 6, 10])
        rng = np.random.default_rng(42)
        self.drive = rng.standard_normal((6, 4))+1j*rng.standard_normal((6, 4))
        self.mix = rng.standard_normal((6, 2))+1j*rng.standard_normal((6, 2))

    def test_six_components(self):
        a = self.drive[:, :, None]*self.mix[:, None, :]
        raw = np.real(np.exp(np.arange(RATE)[:, None]*(self.z+2j*np.pi*CENTER)/RATE) @ a.reshape(6, -1))
        y = baseband(raw, CENTER)
        z = poles(y, 6)
        np.testing.assert_allclose(z, self.z, atol=1e-4)
        v, fractions = response(z, y)
        np.testing.assert_allclose(fractions, 1, atol=1e-7)
        np.testing.assert_allclose(v[:, 1]/v[:, 0], self.mix[:, 1]/self.mix[:, 0], atol=1e-5)
        self.assertLess(measure(z, y[:, :2], v)["forecast"], 1e-4)

    def test_rank_bound(self):
        y = basis(self.z, 160) @ self.drive
        bounds = lower_bounds(y)
        self.assertLess(bounds["6"], 1e-12)
        self.assertGreater(bounds["3"], 0)
        for r in range(1, 6):
            self.assertLessEqual(bounds[str(r)], measure(self.z[:r], y)["projection"])

    def test_prefix_independence(self):
        raw = np.ones((RATE, 2))
        baseline = baseband(raw, CENTER)
        raw[int(.46*RATE):] = 0
        changed = baseband(raw, CENTER)
        np.testing.assert_array_equal(changed[:PREFIX], baseline[:PREFIX])
        np.testing.assert_array_equal(changed[FUTURE:], 0)
        # Reversing the later phase must spoil the forecast even if
        # amplitudes can be fitted perfectly in either interval alone.
        y = basis(self.z, 160) @ self.drive[:, :2]
        y[FUTURE:] *= -1
        e = measure(self.z, y)
        self.assertAlmostEqual(e["forecast"], 2)
        self.assertLess(e["future_floor"], 1e-10)

    def test_split_and_gain(self):
        a = frequencies(self.z).reshape(3, 2)
        b = frequencies(equal_split(self.z)).reshape(3, 2)
        np.testing.assert_allclose(a.prod(axis=1), b.prod(axis=1))
        np.testing.assert_allclose(b[:, 1]/b[:, 0], b[0, 1]/b[0, 0])
        y = basis(self.z, 160) @ self.drive
        x = stack({"a": y, "b": 7*y}, ["a", "b"])
        np.testing.assert_allclose(x[:, :4], x[:, 4:])


if __name__ == "__main__":
    unittest.main()
