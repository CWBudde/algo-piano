import csv
import unittest

from d7_spatial import ROOT, validate


class SpatialControls(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        with (ROOT/"d7-spatial.csv").open() as f:
            cls.rows = list(csv.DictReader(f))

    def test_complete_comparison(self):
        self.assertEqual(len(validate(self.rows)), 630)

    def test_frozen_mechanics_and_shared_shapes(self):
        for stage, fields in (("3", ("BandDrive", "Slope1")),
                              ("4", ("Q2", "Tension1", "RadiationRatio", "Slope2", "Curve1", "TailCost"))):
            i = next(i for i, r in enumerate(self.rows)
                     if r["Stage"] == stage and r["Key"] != "98" and r["Velocity"] == r["Held"])
            for field in fields:
                rows = list(self.rows)
                rows[i] = dict(rows[i], **{field: float(rows[i][field])+.125})
                with self.subTest(stage=stage, field=field), self.assertRaises(AssertionError):
                    validate(rows)


if __name__ == "__main__":
    unittest.main()
