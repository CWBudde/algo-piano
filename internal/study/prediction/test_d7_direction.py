import csv
import unittest

from d7_direction import ROOT, validate


class DirectionControls(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        with (ROOT/"d7-direction.csv").open() as f:
            cls.rows = list(csv.DictReader(f))

    def test_complete_panel(self):
        self.assertEqual(len(validate(self.rows)), 882)

    def test_projection_or_tension_changed_with_velocity(self):
        idx = next(i for i, r in enumerate(self.rows)
                   if r["Stage"] == "6" and r["Solver"] == "dwg" and r["Velocity"] == r["Held"])
        for field in ("RadiationRatio", "BridgeRatio", "Tension1", "AxisCents"):
            rows = list(self.rows)
            rows[idx] = dict(rows[idx], **{field: float(rows[idx][field])+.001})
            with self.subTest(field=field), self.assertRaises(AssertionError):
                validate(rows)

    def test_no_feedback_from_radiation(self):
        rows = list(self.rows)
        idx = next(i for i, r in enumerate(rows) if r["Stage"] == "5")
        rows[idx] = dict(rows[idx], SideReceiverEnergy=float(rows[idx]["SideReceiverEnergy"])*.99)
        with self.assertRaises(AssertionError):
            validate(rows)


if __name__ == "__main__":
    unittest.main()
