import csv
import unittest

import numpy as np

from d7_mobility import (FS, ROOT, finite_velocity, level_data, modes,
                         response, validate)


class MobilityTest(unittest.TestCase):
    def test_reciprocal_passive_response(self):
        f = np.array([1850., 2200.])
        t = 2*np.tan(np.pi*f/FS)
        d = t/np.array([120., 300.])
        np.testing.assert_allclose(response(f, t, d).diagonal(), 1/d)
        c = np.array([[.2, -.1], [.1, .3], [-.3, .4]])
        for y in response(np.arange(1800, 3001, 25), t, d):
            matrix = (c*y) @ c.T
            np.testing.assert_allclose(matrix, matrix.T)
            self.assertGreaterEqual(np.linalg.eigvalsh(matrix.real).min(), -1e-12)

    def test_unfinished_ring(self):
        t, d = modes(dict(Frequency=2200, Frequency2=1850, Q=120, Q2=420))
        p, q = np.zeros(2), np.zeros(2)
        force = np.zeros((128, 2))
        force[0] = [1., -.3]
        mid = []
        for u in force:
            velocity = (2*p-t*q+u)/(2+d+.5*t*t)
            mid.append(velocity)
            p, q = 2*velocity-p, q+t*velocity
        f = np.fft.rfftfreq(len(force), 1/FS)[1:-1]
        drive = np.fft.rfft(force, axis=0)[1:-1]
        measured = np.fft.rfft(mid, axis=0)[1:-1]
        self.assertGreater(np.linalg.norm(response(f, t, d)*drive-measured), 1)
        np.testing.assert_allclose(finite_velocity(drive, f, t, d, p, q), measured, atol=1e-12)

    def test_archived_replay(self):
        with (ROOT/"d7-level.csv").open() as f:
            refs = level_data(csv.DictReader(f))
        with (ROOT/"d7-mobility.csv").open() as f:
            rows = list(csv.DictReader(f))
        data = validate(rows, refs)
        self.assertEqual(len(data), 288)
        self.assertEqual(sum(h == v for h, _, v, _, _ in data), 96)
        for field in ("GainDB", "C95_1", "MainImag", "WorkDB"):
            with self.subTest(field=field), self.assertRaises(AssertionError):
                validate([dict(rows[0], **{field: 42}), *rows[1:]], refs)
        with self.assertRaises(AssertionError):
            validate(rows[:-1], refs)
