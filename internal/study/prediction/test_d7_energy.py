import csv
import unittest

import numpy as np

from d7_energy import RATE, ROOT, bridge_response, radiation, spectral_work, validate


class TransferDiagnostics(unittest.TestCase):
    def test_midpoint_response(self):
        # Directly integrate the two midpoint equations at a fixed input.
        r = dict(Frequency=2200, Q=142.7, Mass=2.56)
        t = 2*np.tan(np.pi*r["Frequency"]/RATE)
        d = t/r["Q"]
        phase = 2*np.pi*2375*np.arange(RATE)/RATE
        p = q = 0.
        y = np.zeros(RATE)
        for i, u in enumerate(np.cos(phase)):
            mid = (2*p-t*q+u/r["Mass"])/(2+d+.5*t*t)
            p, q = 2*mid-p, q+t*mid
            y[i] = mid
        # The final 200 ms span 475 cycles, well after the transient.
        gain = np.sqrt(2*np.mean(y[-9600:]**2))
        self.assertAlmostEqual(gain, bridge_response(r, 2375), places=8)

    def test_signed_work_and_band_edges(self):
        t = 2*np.pi*np.arange(RATE)/RATE
        a, b = np.cos(2351*t), np.sin(2399*t)
        effort = a+b+np.cos(2400*t)
        x = np.zeros((8, RATE))
        x[:4] = effort, 2*a-b, b, 2*a
        r = spectral_work(x, 2400)
        self.assertAlmostEqual(r["BandDrive"], RATE)
        self.assertAlmostEqual(r["Drive"], 1.5*RATE)
        self.assertAlmostEqual(r["BandWork"], .5*RATE)
        self.assertAlmostEqual(r["BandWire"], 1.5*RATE)

    def test_opposed_wires_and_axes(self):
        t = 2*np.pi*np.arange(RATE)/RATE
        x = np.sin(2375*t)
        r = radiation(np.stack([np.sin(2100*t)+.1*x, x, -.5*x, -.25*x, -.1*x]), 1)
        self.assertGreater(r["WireBound"], r["AxisBound"]+5)
        self.assertGreater(r["AxisBound"], r["Receiver"]+10)
        self.assertGreaterEqual(r["Aligned"], r["Dry"])

    def test_archive_balances(self):
        with (ROOT/"d7-energy.csv").open() as a, (ROOT/"d7-energy-windows.csv").open() as b:
            rows, windows = list(csv.DictReader(a)), list(csv.DictReader(b))
        data, times = validate(rows, windows)
        self.assertEqual((len(data), len(times)), (108, 756))
        windows[0]["D7Back"] = float(windows[0]["D7Back"])+1e-6
        with self.assertRaises(AssertionError):
            validate(rows, windows)


if __name__ == "__main__":
    unittest.main()
