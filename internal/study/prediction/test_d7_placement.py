import csv
import unittest

from d7_placement import (ROOT, VEL, check_grid, frontier, level_data, pair,
                          select, validate)


class PlacementTest(unittest.TestCase):
    def test_select_and_frontier(self):
        rows = [dict(Transfer=a, Decay=b) for a, b in
                [(8, 3), (2, 4), (5, 3), (6, 2), (7, 2), (5, 3)]]
        self.assertIs(select(rows), rows[2])
        self.assertEqual(list(frontier(rows)), [rows[3], rows[2], rows[1]])
        self.assertIs(select(rows[:2]), rows[0])

    def test_replay(self):
        with (ROOT/"d7-level.csv").open() as f:
            archived = level_data(csv.DictReader(f))
        with (ROOT/"d7-placement.csv").open() as f, (ROOT/"d7-placement-grid.csv").open() as g:
            strikes, grid = list(csv.DictReader(f)), list(csv.DictReader(g))
        data, groups = validate(strikes, grid, archived)
        for h in VEL:
            rows = groups[h]
            self.assertGreaterEqual(len(rows), 18*18)
            self.assertEqual(pair(select(rows)), pair(data[h, 98, h, "dwg", 7]))
            with self.assertRaises(AssertionError):
                check_grid(rows[:-1], pair(rows[0]))
        for field in ("Q2", "StringHz", "Mass", "Frequency", "BridgeRatio", "Slope1"):
            with self.subTest(field=field), self.assertRaises(AssertionError):
                validate([dict(strikes[0], **{field: 42}), *strikes[1:]], grid, archived)
        with self.assertRaises(AssertionError):
            validate(strikes, [dict(grid[0], Transfer=100), *grid[1:]], archived)
