import csv
import unittest

from d7_complexity import ROOT, validate


class ComplexityControls(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        with (ROOT/"d7-complexity.csv").open() as f:
            cls.rows = list(csv.DictReader(f))

    def test_all_stages(self):
        self.assertEqual(len(validate(self.rows)), 1260)

    def test_no_held_direct_or_soft_cost(self):
        for h, k, v in (("80", "95", "80"), ("32", "98", "127"), ("127", "95", "32")):
            rows = list(self.rows)
            idx = next(i for i, r in enumerate(rows)
                       if (r["Held"], r["Key"], r["Velocity"], r["Stage"]) == (h, k, v, "9"))
            rows[idx] = dict(rows[idx], TailCost=.1)
            with self.subTest(h=h), self.assertRaises(AssertionError):
                validate(rows)

    def test_pooled_measurement_and_weight(self):
        rows = list(self.rows)
        idx = next(i for i, r in enumerate(rows) if r["Stage"] == "7" and float(r["TargetTail3"]) > 0)
        for f in ("TrainTail3", "TargetTail3", "TailCost"):
            rows[idx] = dict(self.rows[idx], **{f: float(self.rows[idx][f])+.001})
            with self.subTest(field=f), self.assertRaises(AssertionError):
                validate(rows)


if __name__ == "__main__":
    unittest.main()
