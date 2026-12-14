"""Stage trimmed Steinway B WAVs and measured partial frequencies."""
import json
import os
from pathlib import Path
import wave

dest = Path(os.environ["D"]) / "src"
source = Path.home() / ".cache/pianojudge"
for key in range(48, 84):
    for layer in range(3):
        name = f"I{key}-{layer}"
        path = (source / "octave" if key < 60 else source) / (name + ".wav")
        data = path.read_bytes()
        with wave.open(str(path)) as wav:
            if (wav.getframerate(), wav.getsampwidth(), wav.getnchannels()) != (48000, 2, 1):
                raise ValueError(f"{path} requires mono PCM16 at 48 kHz")
            if wav.getnframes() < 240000 or data[36:40] != b"data":
                raise ValueError(f"{path} requires five seconds and a 44-byte WAV header")
        voice = name + ".voice.json"
        modes = json.loads((source / "refine/polish" / voice).read_bytes())["Modes"]
        if len(modes) != 12:
            raise ValueError(f"{voice} requires 12 modes")
        (dest / path.name).write_bytes(data)
        (dest / voice).write_text(json.dumps({"Modes": [{"Hz": m["Hz"]} for m in modes]}))
