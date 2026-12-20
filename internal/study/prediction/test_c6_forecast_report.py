"""Check the C6 forecast ledger and guard against misleading projections."""
import tempfile
import unittest
from pathlib import Path

import c6_forecast_report as study
from unison_report import verify


class C6Forecast(unittest.TestCase):
    archive = study.ROOT / "c6-forecast-study"

    def test_archive(self):
        verify(self.archive, study.report)

    def test_tail_bounds(self):
        rows = list(study.energies(self.archive))
        self.assertEqual(len(rows), 18)
        for h, basis, ch, prefix, whole, forecast, replay, floor, outside, excess in rows:
            self.assertLessEqual(floor, min(forecast, replay))
            self.assertAlmostEqual(outside, 100*floor**2)
            self.assertAlmostEqual(excess, 100*(1-(floor/forecast)**2))
            if basis == "recording" and ch == "mid":
                self.assertLess(outside, 5)
                self.assertLess(prefix, .1)
                self.assertGreater(forecast, 1)

    def corrupt(self, name, line, field, value, func, message):
        with tempfile.TemporaryDirectory() as tmp:
            src = Path(tmp)
            lines = (self.archive/name).read_text().splitlines()
            row = lines[line].split(",")
            row[lines[0].split(",").index(field)] = value
            lines[line] = ",".join(row)
            (src/name).write_text("\n".join(lines))
            with self.assertRaisesRegex(ValueError, message):
                list(func(src))

    def test_wrong_errors(self):
        self.corrupt("energy.csv", 1, "Difference", "0", study.energies, "prefix projection")
        self.corrupt("energy.csv", 2, "Difference", "0", study.energies, "full projection")
        self.corrupt("energy.csv", 3, "Excess", "0", study.energies, "tail projection")

    def test_wrong_window(self):
        self.corrupt("levels.csv", 1, "Frame", "4", study.levels, "overlapping window")
        self.corrupt("levels.csv", 1, "RecordedDB", "50", study.levels, "soft source changed")

