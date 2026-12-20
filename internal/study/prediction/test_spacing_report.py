"""Regression checks for measured and training-selected C6 spacing."""
import tempfile
import unittest
from pathlib import Path

import spacing_report as report


class SpacingStudy(unittest.TestCase):
    archive = report.base.ROOT / "spacing-study"

    def test_numeric_archive(self):
        report.base.verify(self.archive, report.report)

    def test_selection(self):
        points, chosen = report.selection(self.archive)
        for h in report.DYNAMICS:
            ref = points[chosen[0,h]]
            valid = [p for p in points.values() if p["Held"] == h and report.feasible(p, ref)]
            self.assertEqual(min(p["Train"] for p in valid), points[chosen[2,h]]["Train"])
            self.assertEqual(points[chosen[1,h]]["Round"], -1)
        chosen[2,32] = chosen[1,32]
        with self.assertRaisesRegex(ValueError, "selection mismatch"):
            report.base.scores(self.archive, points, chosen)

    def test_omitted_strike(self):
        with tempfile.TemporaryDirectory() as tmp:
            src = Path(tmp)
            data = (self.archive/"source.csv").read_text()
            (src/"source.csv").write_text(data.replace("32,80,1,", "32,32,1,", 1))
            with self.assertRaisesRegex(ValueError, "pole set"):
                report.poles(src)

    def test_wrong_spacing(self):
        with tempfile.TemporaryDirectory() as tmp:
            src = Path(tmp)
            (src/"source.csv").write_bytes((self.archive/"source.csv").read_bytes())
            rows = (self.archive/"selection.csv").read_text().splitlines()
            for row, error in [(2, "wrong measured spacing"), (7, "grid mismatch")]:
                changed = rows.copy()
                fields = changed[row].split(",")
                fields[4] = "3.7"
                changed[row] = ",".join(fields)
                (src/"selection.csv").write_text("\n".join(changed))
                with self.assertRaisesRegex(ValueError, error):
                    report.selection(src)

