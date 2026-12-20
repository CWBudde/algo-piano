"""Integrity checks for the launch study, with no recording dependencies."""
import math
import unittest

from launch_bound import curve, intervals
from launch_report import ROOT, verify


class TestLaunch(unittest.TestCase):
    def test_exact_limit(self):
        self.assertEqual(intervals([[0], [3], [6], [9]]), [3, 2, 1, 1])
        self.assertEqual(intervals([[1], [4.0001]]), [2, 1])

    def test_hidden_dip(self):
        # Endpoints match. Each flank requires three interior boundaries.
        self.assertEqual(intervals([[0], [-10], [0]]), [7, 4, 1])

    def test_disjoint_channels(self):
        self.assertEqual(intervals([[0, 0], [7, 0], [7, 7]])[0], 5)
        with self.assertRaises(ValueError):
            intervals([[0], [1, 1]])

    def test_control(self):
        for anchor, exponent in ((4*32/127, 1), (5*(32/127)**1.25, 1.25)):
            for minimum, initial in ((.22, .6), (.435, .2)):
                xs = curve(anchor, exponent, minimum, initial)
                self.assertAlmostEqual(xs[-1], anchor)
                self.assertAlmostEqual(math.hypot(xs[0], math.sqrt(19.62*.0012)), minimum)
                self.assertTrue(all(b>a for a,b in zip(xs,xs[1:])))
            self.assertIsNone(curve(anchor, exponent, .4, 4))

    def test_archive(self):
        verify(ROOT/"launch-study")
