"""Integrity checks for the measured bridge study. No private inputs."""
import unittest
from pathlib import Path

import mobility_diagnostics as probes
import mobility_report as report

HERE = Path(__file__).parent


class TestMobilityStudy(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.raw = {name: report.decode(header, (HERE/"mobility-study"/(name+".csv")).read_bytes())
                   for name, header in report.RAW.items()}

    def test_selection(self):
        derived = report.derive(self.raw)
        for name, rows in derived.items():
            self.assertEqual(report.encode(report.DERIVED[name], rows),
                             (HERE/"mobility-study"/(name+".csv")).read_bytes())

        # Changing held errors, even drastically, must leave every
        # training-selected source and its training cost unchanged.
        altered = [dict(r, Score=1., Mono=1., Power=1.) for r in self.raw["scores"]]
        other = report.derive(dict(self.raw, scores=altered))
        self.assertEqual([r[:-1] for r in derived["selection"]],
                         [r[:-1] for r in other["selection"]])

    def test_budget(self):
        scores = list(self.raw["scores"])
        i = next(i for i, r in enumerate(scores)
                 if r["Trial"] == "balance-03" and r["Pass"] == "solo")
        scores[i] = dict(scores[i], Train=scores[i]["Train"]+1)
        with self.assertRaisesRegex(ValueError, "repair budget"):
            report.validate(dict(self.raw, scores=scores))

    def test_energy(self):
        work = list(self.raw["work"])
        work[0] = dict(work[0], Work=work[0]["Work"]+1)
        with self.assertRaisesRegex(ValueError, "energy imbalance"):
            report.validate(dict(self.raw, work=work))

    def test_velocity_boundaries(self):
        # The 15→16 and 16→17 steps belong to separate summaries.
        levels = {(b,k,v,s): (0. if s<16 else 7. if s==16 else 4., 0.)
                  for b in probes.CONDITIONS for k in probes.TREBLE
                  for v in probes.DYNAMICS for s in probes.SPEEDS}
        for row in probes.steps(levels):
            self.assertEqual(row[3:10], [7, 3, 16, 1, 0, 3, 1])

    def test_connected(self):
        root = HERE/"mobility-diagnostics"
        rows = list(probes.connected(root))
        self.assertEqual(probes.encode(probes.OUTPUT, rows), (root/"output.csv").read_bytes())
        cells = [r for r in rows if r[0] == "level" and r[3] == "Fundamental"]
        self.assertEqual(len(cells), 72)
        self.assertLess(max(r[5] for r in cells), 3)
        self.assertGreater(max(r[4] for r in cells), 3)


if __name__ == "__main__":
    unittest.main()
