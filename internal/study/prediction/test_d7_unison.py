import csv
import unittest

from d7_unison import ROOT, validate


class JointUnisonControls(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        with (ROOT/"d7-unison.csv").open() as f:
            cls.rows = list(csv.DictReader(f))

    def test_complete_comparison(self):
        self.assertEqual(len(validate(self.rows)), 756)

    def test_no_motion_between_velocities_or_solvers(self):
        idx = next(i for i, r in enumerate(self.rows)
                   if r["Stage"] == "5" and r["Held"] == r["Velocity"] and r["Solver"] == "dwg")
        for field in ("Wire1", "Tension1", "BridgeRatio", "RadiationRatio", "Frequency"):
            rows = list(self.rows)
            rows[idx] = dict(rows[idx], **{field: float(rows[idx][field])+.001})
            with self.subTest(field=field), self.assertRaises(AssertionError):
                validate(rows)

    def test_stale_tension_across_whole_split(self):
        rows = [dict(r, Tension1=float(r["Tension1"])+.0001)
                if r["Stage"] == "5" and r["Held"] == "127" else r for r in self.rows]
        with self.assertRaises(AssertionError):
            validate(rows)

    def test_exclude_held_complexity(self):
        rows = list(self.rows)
        idx = next(i for i, r in enumerate(rows)
                   if r["Stage"] == "5" and r["Held"] == r["Velocity"] == "127")
        rows[idx] = dict(rows[idx], TailCost=.1)
        with self.assertRaises(AssertionError):
            validate(rows)


if __name__ == "__main__":
    unittest.main()
