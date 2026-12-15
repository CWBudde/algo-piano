"""Stage Salamander targets for the fixed-name Steinway study binaries."""
import json
import os
from pathlib import Path
import subprocess
import wave

dest = Path(os.environ["D"]) / "src"
source = Path.home() / ".cache/pianojudge"
for key in range(48, 84):
    anchor = 3 * ((key + 1) // 3)
    rate = round(48000 * 2 ** ((key - anchor) / 12))
    for layer in range(3):
        name = f"S{anchor}-{layer}"
        target = f"I{key}-{layer}"
        path = source / (name + ".wav")
        with wave.open(str(path)) as wav:
            if (wav.getframerate(), wav.getsampwidth(), wav.getnchannels()) != (48000, 2, 1):
                raise ValueError(path)
        pcm = subprocess.check_output([
            "ffmpeg", "-v", "error", "-i", str(path),
            "-af", f"asetrate={rate},aresample=48000", "-f", "s16le", "-"
        ])
        if len(pcm) < 2 * 48000 * 3.5:
            raise ValueError(path)
        with wave.open(str(dest / (target + ".wav")), "wb") as wav:
            wav.setparams((1, 2, 48000, 0, "NONE", "NONE"))
            wav.writeframes(pcm)
        voice = source / "refine/polish" / (name + ".voice.json")
        modes = json.loads(voice.read_bytes())["Modes"]
        if len(modes) != 12:
            raise ValueError(voice)
        data = {"Modes": [{"Hz": m["Hz"] * rate / 48000} for m in modes]}
        (dest / (target + ".voice.json")).write_text(json.dumps(data))
