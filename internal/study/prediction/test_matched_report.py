"""Numerical audit of the ordinary-field control and contact diagnostics."""
import unittest
from statistics import fmean

import matched_report as report


class MatchedStudy(unittest.TestCase):
    def test_numeric_archive(self):
        report.verify(report.ROOT/"matched-study")

    def test_shrink_choice(self):
        ramp = list(range(17))
        falling = ramp[::-1]
        self.assertEqual(report.shrink_choice([ramp,ramp]),(0,0))
        self.assertEqual(report.shrink_choice([falling,falling]),(16,16))
        self.assertEqual(report.shrink_choice([falling,[x/2 for x in ramp]]),(16,0))
        self.assertEqual(report.shrink_choice([[abs(x-3) for x in ramp]]*3),(3,3))

    def test_interaction(self):
        # Split an effect requiring both gaps equally between the gaps.
        effects = report.attribution([float(i&3==3) for i in range(16)])
        self.assertEqual(effects,[.5,.5,0.,0.])

    def test_c6_tradeoff(self):
        corners,grid = report.c6(report.ROOT/"matched-study",report.predictions(report.PARENT))
        good = [r for r in grid.values() if r["Peak"]<=2.85 and r["Quiet"]<=3]
        self.assertEqual(len(good),58)
        self.assertGreater(min(r["Soft"] for r in good),corners[0,32]["Score"]+.04)
        self.assertLess(min(good,key=lambda r:r["Train"])["Train"],
                        fmean(corners[15,v]["Score"] for v in (80,127)))

