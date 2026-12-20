"""Regression checks for C6 contact feasibility and selection."""
import shutil
import tempfile
import unittest
from pathlib import Path

import c6_inverse_report as study
from unison_report import verify


class C6Inverse(unittest.TestCase):
    archive = study.ROOT/"c6-inverse-study"

    def test_archive(self):
        verify(self.archive,study.report)

    def corrupt(self, name, key, field, value, reason):
        with tempfile.TemporaryDirectory() as tmp:
            src = Path(tmp)/"study"
            shutil.copytree(self.archive,src)
            path = src/f"{name}.csv"
            lines = path.read_text().splitlines()
            i = next(i for i,s in enumerate(lines) if s.startswith(key+","))
            row = lines[i].split(",")
            row[lines[0].split(",").index(field)] = value
            lines[i] = ",".join(row)
            path.write_text("\n".join(lines)+"\n")
            with self.assertRaisesRegex(ValueError,reason):
                study.report(src)

    def test_hammer(self):
        self.corrupt("mechanics","1,32,32","Departure","0.8","momentum")
        self.corrupt("mechanics","2,80,80","Felt","-1","energy")
        self.corrupt("mechanics","1,127,127","Mass","0.01","fixed launch")

    def test_selection(self):
        self.corrupt("search","1,32,0","Objective","0","selection objective")
        self.corrupt("search","2,32,0","Objective","0","selection objective")
        self.corrupt("measure","1,32,80","Upper","0.12","spectral guard")
        self.corrupt("measure","1,80,80","Level","20","level guard")

    def test_interference(self):
        self.corrupt("time","1,9","Interference","0","wire decomposition")
        self.corrupt("curve","0,32,32,9","ErrorDB","0","control drift")

