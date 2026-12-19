import csv
import unittest

from d7_pair import ROOT, validate


class PairControls(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        with (ROOT/"d7-pair.csv").open() as f:
            cls.rows = list(csv.DictReader(f))

    def test_complete_comparison(self):
        self.assertEqual(len(validate(self.rows)), 756)

    def test_frozen_parameters_and_held_exclusions(self):
        idx = next(i for i, r in enumerate(self.rows)
                   if r["Stage"] == "5" and r["Held"] == r["Velocity"] == "127")
        for field in ("Frequency2", "Q", "Tension1", "BridgeRatio", "RadiationRatio", "TailCost"):
            rows = list(self.rows)
            rows[idx] = dict(rows[idx], **{field: float(rows[idx][field])+.001})
            with self.subTest(field=field), self.assertRaises(AssertionError):
                validate(rows)

    def test_second_mode_energy_is_counted_once(self):
        idx = next(i for i, r in enumerate(self.rows) if r["Stage"] == "5")
        for field in ("Loss2", "Storage2"):
            rows = list(self.rows)
            rows[idx] = dict(rows[idx], **{field: 2*float(rows[idx]["Input"])})
            with self.subTest(field=field), self.assertRaises(AssertionError):
                validate(rows)

    def test_mechanical_baseline_matches_energy_audit(self):
        idx = next(i for i, r in enumerate(self.rows) if r["Stage"] == "3" and r["Key"] != "98")
        rows = list(self.rows)
        rows[idx] = dict(rows[idx], BandDrive=float(rows[idx]["BandDrive"])*1.01)
        with self.assertRaises(AssertionError):
            validate(rows)


if __name__ == "__main__":
    unittest.main()
