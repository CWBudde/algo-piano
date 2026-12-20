"""Check the C6 comparison and its training-only selection rule."""
import tempfile
import unittest
from pathlib import Path

import unison_report as report


class UnisonStudy(unittest.TestCase):
    archive = report.ROOT / "unison-study"

    def test_numeric_archive(self):
        report.verify(self.archive)

    def test_nested_selection(self):
        points, chosen = report.selection(self.archive)
        self.assertEqual([points[chosen[7,h]]["Mask"] for h in report.DYNAMICS], [5,7,6])
        for (c,h), i in chosen.items():
            if c >= 8:
                self.assertEqual(i, chosen[7,h])
            else:
                self.assertLessEqual(points[i]["Train"], points[chosen[0,h]]["Train"])
                self.assertEqual(points[i]["Mask"] & c, points[i]["Mask"])

    def test_reject_held_selection(self):
        points, chosen = report.selection(self.archive)
        chosen[7,32] = chosen[4,32]  # Better soft score, worse training score.
        with self.assertRaisesRegex(ValueError, "selection mismatch"):
            report.scores(self.archive, points, chosen)

    def test_screen(self):
        with tempfile.TemporaryDirectory() as tmp:
            src = Path(tmp)
            lines = (self.archive/"selection.csv").read_text().splitlines()
            fields = lines[-1].split(",")
            fields[-2] = "2.86"
            lines[-1] = ",".join(fields)
            (src/"selection.csv").write_text("\n".join(lines))
            with self.assertRaisesRegex(ValueError, "trial"):
                report.selection(src)

