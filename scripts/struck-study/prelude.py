"""Compatibility entry point for the original Prelude export commands."""
import argparse
from pathlib import Path
import subprocess

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("bank", nargs="?", default="rhodes")
parser.add_argument("output", nargs="?", default="")
args = parser.parse_args()
root = Path(__file__).resolve().parents[2]
bank = str(Path(args.bank).resolve()) if args.bank.endswith(".json.gz") else args.bank
output = str(Path(args.output).resolve()) if args.output else ""
subprocess.run(["go", "run", "./cmd/pianolab", "render", "demo", bank,
                "--reuse", "--out", output], cwd=root, check=True)
