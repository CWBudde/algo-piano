"""Render one Rhodes strike from the three-layer bank."""
import argparse
import sys
import signal
import json
import subprocess
import numpy as np
from evaluate import root, counts, strike, rms, listen

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("key",type=int,choices=[45,55,65])
parser.add_argument("velocity",type=int)
parser.add_argument("--modes",type=int,choices=counts,default=64)
parser.add_argument("--bark",type=float,default=0,help="upper-partial response curve, 0 to 1")
parser.add_argument("--bark-db",type=float,default=0,help="extra upper-partial gain at hard strikes")
args = parser.parse_args()
if not 1<=args.velocity<=127 or not 0<=args.bark<=1 or not -24<=args.bark_db<=24:
    parser.error("Use velocity 1–127, bark 0–1 and bark-db between -24 and 24")
bank = json.loads((root/'train'/f'{args.key}-{args.modes}.json').read_text())
poles = bank['Poles']
for p,z in zip(poles,strike(poles,args.velocity,args.bark,args.bark_db)):
    p.update(X=[z.real],Y=[z.imag])
raw = subprocess.check_output([root/'render'],input=json.dumps(bank).encode())
x = np.frombuffer(raw,'<f8')
signal.signal(signal.SIGPIPE, signal.SIG_DFL)
listen(sys.stdout.buffer,x*min(.12/rms(x[:9600]),.95/max(abs(x))))
