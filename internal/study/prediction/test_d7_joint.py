import csv
import unittest

from d7_joint import ROOT, validate


class JointControls(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        with (ROOT/"d7-joint.csv").open() as f:
            cls.rows = list(csv.DictReader(f))

    def test_archived_folds(self):
        self.assertEqual(len(validate(self.rows)), 504)

    def test_reject_solver_specific_bridge(self):
        rows = list(self.rows)
        idx = next(i for i, r in enumerate(rows) if r["Stage"] == "3" and r["Solver"] == "dwg")
        rows[idx] = dict(rows[idx], Mass=float(rows[idx]["Mass"])*.99)
        with self.assertRaises(AssertionError):
            validate(rows)

    def test_no_training_cost_on_held_strikes(self):
        rows = list(self.rows)
        idx = next(i for i, r in enumerate(rows) if r["Stage"] == "3" and r["Held"] == r["Velocity"])
        rows[idx] = dict(rows[idx], Spectral=1, JointCost=1)
        with self.assertRaises(AssertionError):
            validate(rows)

    def test_protect_controls(self):
        rows = list(self.rows)
        idx = next(i for i, r in enumerate(rows) if r["Stage"] == "2")
        rows[idx] = dict(rows[idx], MainDecay=float(rows[idx]["MainDecay"])+1)
        with self.assertRaises(AssertionError):
            validate(rows)


if __name__ == "__main__":
    unittest.main()
