import csv
import unittest

from d7_excitation import ROOT, identity, level_data, validate


class ExcitationTest(unittest.TestCase):
    def test_force_flow_and_work(self):
        with (ROOT/"d7-level.csv").open() as f:
            refs = level_data(csv.DictReader(f))
        with (ROOT/"d7-mobility.csv").open() as f:
            mobility = {identity(r): r for r in csv.DictReader(f)}
        with (ROOT/"d7-excitation.csv").open() as f:
            rows = list(csv.DictReader(f))
        data = validate(rows, refs, mobility)
        self.assertEqual(len(data), 72)
        self.assertEqual(sum(h == v for h, _, v, _, _ in data), 24)
        for field in ("Impulse", "ShapeDB", "FlowDB", "AllReturnWork", "MaxSpeedError"):
            with self.subTest(field=field), self.assertRaises(AssertionError):
                validate([dict(rows[0], **{field: 42}), *rows[1:]], refs, mobility)
        with self.assertRaises(AssertionError):
            validate(rows[:-1], refs, mobility)
