import unittest

import numpy as np

from d7_bridge import features
from d7_reactive import select


class ReactiveAnalysisTests(unittest.TestCase):
    def test_select_training_neighbors_only(self):
        for held, train in ((32, 127), (80, 127), (127, 80)):
            data = {}
            for trial in range(3):
                for key, velocity in ((97, train), (98, train), (97, held), (97, 32)):
                    valid = key == 97 and velocity == train
                    data[held, key, velocity, "dwg", trial] = dict(
                        Level=trial if valid else 1000*abs(2-trial), SrcLevel=0,
                        Decay=-20 if trial == 0 else -12, SrcDecay=-12, MainChange=0)
            self.assertEqual(select(data, range(3), held, False), 0)
            self.assertEqual(select(data, range(3), held, True), 1)
            data[held, 97, train, "dwg", 1]["MainChange"] = -10
            self.assertEqual(select(data, range(3), held, True), 2)

    def test_sustain_follows_opening_peak(self):
        t = np.arange(48000)/48000
        main = np.sin(2*np.pi*2100*t)
        remote = .01*np.sin(2*np.pi*2375*t)
        main[19200:] *= .1
        remote[19200:] *= 30
        r, _, _ = features((main+remote)[:, None], main_decay=True)
        self.assertAlmostEqual(r["MainHz"], 2100)
        self.assertAlmostEqual(r["MainDecay"], -20, places=4)
        self.assertAlmostEqual(r["Decay"], 20*np.log10(30), places=4)


if __name__ == "__main__":
    unittest.main()
