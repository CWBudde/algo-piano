"""Audit calibration results and the paired comparisons without the private fits."""
import csv
import unittest
from statistics import fmean

import combined_report as report


class TestCombinedStudy(unittest.TestCase):
    def test_numeric_archive(self):
        report.verify(report.ROOT/"combined-study")

    def test_hidden_peak(self):
        levels = [0.]*125
        levels[7] = 4.
        spans = report.spans(levels)
        self.assertEqual(len(spans),31)
        self.assertEqual(max(spans),4.)
        self.assertEqual(spans[1],4.)
        self.assertEqual(sum(spans),4.)

    def test_comparison_to_level(self):
        with (report.ROOT/"mobility-study/scores.csv").open() as f:
            level = {(int(r["Key"]),int(r["Held"])):float(r["Score"])
                     for r in csv.DictReader(f) if (r["Trial"],r["Pass"])==("balance-03","after")}
        self.assertEqual(set(level),report.PAIRS)
        rows = report.predictions(report.ROOT/"combined-study")
        for arm,wins,reduction in [("contact",18,1.01071),("joint",19,.86684)]:
            changes = {k:fmean(rows[arm][k,h,h]["Score"]-level[k,h] for h in report.DYNAMICS)
                       for k in report.KEYS}
            self.assertEqual(sum(d<0 for d in changes.values()),wins)
            self.assertAlmostEqual(-100*fmean(changes.values())/fmean(level.values()),reduction,5)
            self.assertEqual(max(changes,key=changes.get),84)

    def test_controller_and_gaps(self):
        src = report.ROOT/"combined-study"
        starts = report.check_search(src,report.predictions(src))
        for arm in report.SWEEPS:
            rows = list(report.intervals(arm,src,starts))
            for channel in ("PitchBand","Wide"):
                counts = {region:sum(r[4] for r in rows if r[1]==region and r[3]==channel)
                          for region in ("quiet","full")}
                self.assertEqual(counts, {"quiet":20088, "full":9072})

