import unittest

import numpy as np

import body


class TrebleBodyTest(unittest.TestCase):
    def test_fixed_lag_in_later_windows(self):
        x = np.random.default_rng(42).standard_normal((54000, 2))
        y = np.roll(x, 73, axis=0)
        y[body.PAD+10240+73:body.PAD+24576+73] *= -1
        lag, *correlations = body.compare(x, y)
        self.assertEqual(lag, 73)
        np.testing.assert_allclose(correlations, [1, 1, -1, 1], atol=1e-10)
        self.assertEqual(body.compare(y, x)[0], -73)

    def test_band_and_delay(self):
        t = 2*np.pi*np.arange(48000)/48000
        x = np.column_stack((np.sin(400*t), np.sin(880*t)))
        y = body.bandpass(x)[2400:-2400]
        np.testing.assert_allclose(y[:, 0], x[2400:-2400, 0], atol=1e-4)
        self.assertLess(abs(y[:, 1]).max(), 1e-4)

    def test_two_rates(self):
        t = np.arange(22)*2048/48000
        def decay(seconds):
            x = 10**(-6*t/seconds)
            return x/x[:2].mean()
        y = (0.99*decay(0.35)+0.01*decay(1.5))
        floor = np.linspace(.00001, .001, 18)
        observations = y[None, :]*(1-floor[:, None])+floor[:, None]
        for cap in (0, 0.85, 6):
            params, loss, withheld = body.fit(observations, floor, cap)
            if cap == 6:
                np.testing.assert_allclose(params, (0.35, 1.5, -20))
                self.assertLess(loss, 1e-8)
                self.assertLess(max(withheld), 1e-8)
            else:
                self.assertGreater(min(withheld), .1)

    def test_archive(self):
        strikes, pairs, shares = body.load(body.ROOT)
        body.verify(strikes, pairs, shares)
        with self.assertRaises(AssertionError):
            body.verify(strikes[1:], pairs, shares)
        with self.assertRaises(AssertionError):
            body.verify(strikes, pairs[:-1], shares)
        with self.assertRaises(AssertionError):
            body.verify(strikes, pairs, shares[1:])


if __name__ == "__main__":
    unittest.main()
