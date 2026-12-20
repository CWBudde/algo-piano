import csv
import unittest

from d7_spatial_joint import ROOT, validate


class JointSpatialControls(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        with (ROOT/"d7-spatial-joint.csv").open() as f:
            cls.rows = list(csv.DictReader(f))

    def test_complete_comparison(self):
        self.assertEqual(len(validate(self.rows)), 756)

    def test_reject_modified_controls_and_held_data(self):
        for stage, fields in (("3", ("BandWork",)), ("4", ("Slope2",)),
                              ("5", ("Tension1", "BridgeRatio", "Slope1", "Frequency2", "TailCost"))):
            i = next(i for i, r in enumerate(self.rows)
                     if r["Stage"] == stage and r["Key"] != "98" and r["Velocity"] == r["Held"])
            for field in fields:
                rows = list(self.rows)
                rows[i] = dict(rows[i], **{field: float(rows[i][field])+.125})
                with self.subTest(stage=stage, field=field), self.assertRaises(AssertionError):
                    validate(rows)

    def test_reject_changed_damping_or_invalid_search_steps(self):
        for field, value in (("Q", 17), ("Q2", 73), ("Frequency2", 2561), ("Mass", 3), ("Curve2", 2)):
            rows = [dict(r, **{field: value}) if r["Stage"] == "5" else r for r in self.rows]
            with self.subTest(field=field), self.assertRaises(AssertionError):
                validate(rows)


if __name__ == "__main__":
    unittest.main()
