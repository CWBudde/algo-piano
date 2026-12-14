"""Run regression tests against both isolated engine builds."""
import json
import os
from pathlib import Path
import subprocess

d = Path(os.environ["D"])
for model in ["dwg", "modal"]:
    folder = d if model == "dwg" else d / "modal"
    overlay = json.loads((folder / "overlay.json").read_bytes())
    for test in (["audit", "dwg"] if model == "dwg" else ["audit"]):
        name = f"{test}_test.go"
        overlay["Replace"][str(Path("piano", "study_" + name).resolve())] = str(d / name)
    config = folder / "tests.json"
    config.write_text(json.dumps(overlay))
    with open(folder / "tests.log", "w") as log:
        subprocess.run(["go", "test", "-tags", "asm", "-overlay=" + str(config),
                        "-count=1", "-v", "-run", "^Test(AuditLinear|AuditNoise|AuditHeld|PitchAudit|ProjectionAudit|StabilityAudit)$", "./piano"],
                       stdout=log, check=True, env=dict(os.environ, MODEL=model))
