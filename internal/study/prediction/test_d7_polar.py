import csv
import unittest
from itertools import product

import numpy as np

from d7_bridge import OTHERS, SOLVERS, VEL, receiver_modes
from d7_modes import BASE_RATE, CENTER
from d7_polar import ROOT, validate


class PolarMeasurements(unittest.TestCase):
    def test_six_components(self):
        # Independent excitation of six known components, with no side
        # channel containing the answers passed into the estimator.
        t = np.arange(160)/BASE_RATE
        hz = np.array([2358, 2361, 2372, 2376, 2387, 2390])
        y = np.exp(t[:, None]*(2j*np.pi*(hz-CENTER)-6))
        data, traces, recorded = {}, {}, {}
        for v, s in product(VEL, SOLVERS):
            for i, k in enumerate(OTHERS):
                idx = v, k, v, s, 2
                data[idx] = dict(Wires=3, Ratio=.35)
                recorded[k, v] = y[:, i:i+1]
                traces[idx] = np.tile(recorded[k, v], (1, 2))
        modes = receiver_modes(data, traces, recorded, (0, 2), "Stage")
        for m in modes:
            self.assertEqual(m["Order"], 6)
            np.testing.assert_allclose([m[f"Hz{i+1}"] for i in range(6)], hz, atol=1e-6)
            self.assertLess(m["MaxShiftHz"], 1e-6)
            self.assertGreater(m["ModelSixth"], .01)
            self.assertLess(m["ModelTail6"], 1e-10)


class PolarControls(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        with (ROOT/"d7-polar.csv").open() as f:
            cls.rows = list(csv.DictReader(f))

    def test_archived_folds(self):
        self.assertEqual(len(validate(self.rows)), 378)

    def test_fixed_calibration_and_common_axes(self):
        idx = next(i for i, r in enumerate(self.rows) if r["Stage"] == "2" and r["Solver"] == "dwg")
        for field in ("Frequency", "AxisCents", "StringHz", "SideEnergy"):
            rows = list(self.rows)
            rows[idx] = dict(rows[idx], **{field: 1 if field == "StringHz" else 0})
            with self.subTest(field=field), self.assertRaises(AssertionError):
                validate(rows)
