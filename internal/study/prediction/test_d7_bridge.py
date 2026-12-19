import unittest

import numpy as np

from d7_bridge import RATES, features, pick, residue


class SympatheticAnalysisTests(unittest.TestCase):
    def test_select_only_with_training_neighbors(self):
        data = {}
        for rate in RATES:
            for k, v in ((97, 32), (97, 80), (97, 127), (98, 80), (98, 127)):
                data[80, k, v, "modal", rate] = dict(SrcLevel=0, Level=rate-4 if (k, v) == (97, 127) else 1000*rate)
        self.assertEqual(pick(data, 80), 4)

    def test_transfer_level_and_decay(self):
        t = np.arange(48000)/48000
        # The receiver component cancels in mono but survives pooling.
        main = np.sin(2*np.pi*2200*t)
        remote = .01*np.sin(2*np.pi*2375*t)
        remote[19200:] *= .1
        x = np.column_stack((main+remote, main-remote))
        for gain in (.01, 1):
            f, _, _ = features(gain*x)
            self.assertAlmostEqual(f["Level"], -40, places=4)
            self.assertAlmostEqual(f["Peak"], 2375)
            self.assertAlmostEqual(f["Decay"], -20, places=4)

    def test_delay_rank(self):
        y = np.exp(np.arange(160)[:, None]*np.array([.1j, .3j, .5j])).sum(axis=1, keepdims=True)
        self.assertLess(residue(y, 3), 1e-12)
        self.assertGreater(residue(y, 2), .1)


if __name__ == "__main__":
    unittest.main()
