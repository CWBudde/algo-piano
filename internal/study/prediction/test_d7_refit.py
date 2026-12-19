import csv
import unittest

from d7_refit import ROOT, validate


class RefitControls(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        with (ROOT/"d7-refit.csv").open() as f:
            cls.rows = list(csv.DictReader(f))

    def test_archived_folds(self):
        self.assertEqual(len(validate(self.rows)), 378)

    def test_reject_inconsistent_mechanics(self):
        for field in ("HammerKg", "DampingScale", "Frequency", "TrainCost"):
            rows = list(self.rows)
            idx = next(i for i, r in enumerate(rows) if r["Stage"] == "2" and r["Velocity"] == r["Held"])
            rows[idx] = dict(rows[idx], **{field: float(rows[idx][field])+.001})
            with self.subTest(field=field), self.assertRaises(AssertionError):
                validate(rows)

    def test_require_complete_panel(self):
        with self.assertRaises(AssertionError):
            validate(self.rows[:-1])


if __name__ == "__main__":
    unittest.main()
