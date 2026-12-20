"""Regression checks for the C6 response and mechanical limits."""
import tempfile
import unittest
from pathlib import Path

import c6_response_report as study
from unison_report import verify


class C6Response(unittest.TestCase):
    archive = study.ROOT/"c6-response-study"

    def test_archive(self):
        verify(self.archive, study.report)

    def test_physical_limits(self):
        curve, _ = study.levels(self.archive)
        soft, medium, loud = study.work(self.archive, curve)
        self.assertLess(soft[5], 1)
        self.assertLess(soft[7], soft[8])
        self.assertGreater(medium[5], 1)
        self.assertGreater(loud[8], loud[9])

    def corrupt(self, name, field, value, fn, reason):
        with tempfile.TemporaryDirectory() as tmp:
            src = Path(tmp)
            lines = (self.archive/name).read_text().splitlines()
            row = lines[2].split(",")
            row[lines[0].split(",").index(field)] = value
            lines[2] = ",".join(row)
            (src/name).write_text("\n".join(lines))
            with self.assertRaisesRegex(ValueError, reason):
                fn(src)

    def test_force_budget(self):
        self.corrupt("errors.csv", "Pull", "0.05", lambda src: list(study.bounds(src)), "push budget")
        self.corrupt("errors.csv", "Lower", "0", lambda src: list(study.bounds(src)), "projection certificate")

    def test_reference(self):
        self.corrupt("levels.csv", "HammerDB", "0", study.levels, "hammer drift")
        self.corrupt("levels.csv", "RecordedDB", "0", study.levels, "source")

    def test_work(self):
        curve, _ = study.levels(self.archive)
        self.corrupt("checks.csv", "StopImpulse", "0", lambda src: list(study.work(src, curve)), "hammer budget")

