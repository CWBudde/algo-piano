import contextlib
import csv
import io
import unittest

import numpy as np

from d7_c7 import BANDS, HZ, breakdown, main_level, split_main, summarize
from d7_level import ROOT, validate


class LevelTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        with (ROOT/"d7-level.csv").open() as f:
            cls.rows = list(csv.DictReader(f))

    def test_control_replay_and_frame_scores(self):
        data = validate(self.rows)
        self.assertEqual(len(data), 882)
        with (ROOT/"d7-level-c7.csv").open() as f, contextlib.redirect_stdout(io.StringIO()):
            summarize(csv.DictReader(f), data)

    def test_level_and_storage_checks(self):
        for key, velocity, field in ((96, 80, "TrainingRatioErrorDB"), (96, 80, "FixedLevelCost"),
                                     (96, 127, "TrainingPeakDB"), (96, 127, "C7Stored400"),
                                     (98, 80, "FixedLevelCost"), (96, 32, "FixedLevelCost")):
            rows = list(self.rows)
            i = next(i for i, r in enumerate(rows) if r["Stage"] == "6" and r["Held"] == "127"
                     and int(r["Velocity"]) == velocity and int(r["Key"]) == key)
            rows[i] = dict(rows[i], **{field: float(rows[i][field])+1})
            with self.subTest(field=field, key=key, v=velocity), self.assertRaises(AssertionError):
                validate(rows)


class C7BreakdownTests(unittest.TestCase):
    def test_band_level_and_shape(self):
        ref = np.zeros((2, len(HZ)))
        ref[:, np.argmin(abs(HZ-2110))] = 1
        after = 2*ref
        after[1] = np.roll(ref[1], 1)
        old, new, parts = breakdown(ref, ref, after)
        block = np.column_stack([old, new, main_level(ref), main_level(ref), main_level(after), parts])
        np.testing.assert_allclose(split_main(block, ref), [[1, 0], [0, np.sqrt(2)]], atol=1e-12)

    def test_signed_changes_and_silence(self):
        x = np.zeros((2, len(HZ)))
        a, b = x.copy(), x.copy()
        a[0, np.argmin(abs(HZ-2375))] = 3
        b[0, np.argmin(abs(HZ-2110))] = 2
        old, new, parts = breakdown(x, a, b)
        np.testing.assert_allclose(parts.sum(axis=1), new-old)
        self.assertAlmostEqual(parts[0, BANDS.index("Hz2050_2170")], 4/5)
        self.assertAlmostEqual(parts[0, BANDS.index("Hz2351_2400")], -9/5)
        self.assertTrue((parts[1] == 0).all())


if __name__ == "__main__":
    unittest.main()
