"""Add the final modal gain pass to the extended full-keyboard study."""
from pathlib import Path
import subprocess

base = Path("scripts/steinway-physical")
dwg = (base / "dwg/main.go.in").read_text()
modal = base / "modal/main.go.in"
s = modal.read_text()
helpers = dwg[dwg.index("func raw("):dwg.index("func evaluate(")]
helpers = helpers.replace("fft.", "algofft.").replace("root, n, l", 'd+"src/", n, l')
s = s.replace('case "align":', '''case "polish":
        parallel(func(n int) { polish(n,b[n]) })
        save(d+"aligned.json", b)
    case "align":''')
s += "\n" + helpers + Path(__file__).with_name("full_polish.go.in").read_text().removeprefix("package main")
modal.write_bytes(subprocess.check_output(["gofmt"], input=s.encode()))
