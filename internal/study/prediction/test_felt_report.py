"""Public numerical checks of the physical launch and felt study."""
import unittest

import felt_report as report


class TestFeltStudy(unittest.TestCase):
    def test_numeric_archive(self):
        report.verify(report.ROOT/"felt-study")

    def test_same_launch(self):
        curves = report.attacks(report.ROOT/"felt-study/direct-final.csv",report.TARGET,127)
        results = report.stats("final",curves)
        self.assertLess(max(results[1:3]),2.75)
        self.assertEqual(results[3:5],[0,0])

    def test_regulation(self):
        root = report.ROOT/"felt-study"
        original = list(report.regulation(root/"untuned.csv"))
        guarded = list(report.regulation(root/"regulation.csv"))
        self.assertEqual(len(guarded),18)
        self.assertTrue(any(r[7]>0 for r in original))
        self.assertTrue(all(r[7]==0 for r in guarded))
        self.assertGreater(next(r[8] for r in guarded if r[1:3]==[4,"Wide"]),20)
