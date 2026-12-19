import csv
import unittest

from d7_tension import ROOT, validate


class TensionControls(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        with (ROOT/"d7-tension.csv").open() as f:
            cls.rows = list(csv.DictReader(f))

    def test_archived_folds(self):
        self.assertEqual(len(validate(self.rows)), 504)

    def test_changed_wire_or_bridge(self):
        idx = next(i for i, r in enumerate(self.rows) if r["Stage"] == "3" and r["Solver"] == "dwg")
        for field in ("Wire1", "Tension2", "Ratio", "Frequency", "AxisCents"):
            rows = list(self.rows)
            rows[idx] = dict(rows[idx], **{field: float(rows[idx][field])+.001})
            with self.subTest(field=field), self.assertRaises(AssertionError):
                validate(rows)

    def test_no_shape_loss_on_held_strike(self):
        rows = list(self.rows)
        idx = next(i for i, r in enumerate(rows) if r["Stage"] == "3" and r["Held"] == r["Velocity"])
        rows[idx] = dict(rows[idx], ShapeCost=.01)
        with self.assertRaises(AssertionError):
            validate(rows)


if __name__ == "__main__":
    unittest.main()
