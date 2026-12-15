"""Build the offline A0–C8 verification binary without changing the shipped engine."""
import json
from pathlib import Path
import subprocess
import sys

out = Path(sys.argv[1]).resolve()
out.mkdir(parents=True, exist_ok=True)
overlay = {}


def stage(path, text):
    target = out / Path(path).name
    target.write_text(text)
    overlay[str(Path(path).resolve())] = str(target)


bank = Path("internal/physicalfit/bank.go")
s = bank.read_text().replace('"embed"', '"os"')
s = s[:s.index("//go:embed")] + s[s.index("type Pole"):]
s = s.replace("files.Open(name", 'os.Open("banks/" + name')
s = s.replace("n := 48; n <= 83", "n := 21; n <= 108")
stage(bank, s)

p = Path("piano/fitted.go")
s = p.read_text().replace("p.MinNote < 48 || p.MaxNote > 83", "p.MinNote < 21 || p.MaxNote > 108")
s = s.replace("C3–B5", "A0–C8")
# Use the same rank limit as the offline solver on short waveguides.
start = s.index("func projectStrike(")
end = s.index("// Read all incident", start)
kernel = s[start:end].replace("for i, f := range hz {", """used := 1
    for i, f := range hz {
        if f >= .44*math.Min(44100,sr) || 2*(i+1)+1>len(kernel) {break}
        used++""")
kernel = kernel.replace("range omega {", "range omega[:used] {")
kernel = kernel.replace("< N;", "< used;").replace("i := N - 1;", "i := used - 1;")
stage(p, s[:start] + kernel + s[end:])

v = Path("internal/webvoice/physical.go")
s = v.read_text().replace('"github.com/cwbudde/algo-piano/internal/compact"', "")
stage(v, s.replace("compact.MinNote, compact.MaxNote", "21, 108"))
stage("check88.go", Path(__file__).with_name("full_check.go.in").read_text())
config = out / "check.json"
config.write_text(json.dumps({"Replace": overlay}))
subprocess.run(["go", "build", "-ldflags=-s", "-overlay=" + str(config),
                "-o", str(out / "check88"), "./check88.go"], check=True)
