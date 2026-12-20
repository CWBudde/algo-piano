"""Bridge to the private keys-study Python synthesizers and fitted root index."""
import base64
import json
import sys

import numpy as np

sys.path.insert(0, ".")
from demo import banks, releases, keyoff, rel, near
from action import pedal


def pcm(samples):
    if not np.isfinite(samples).all():
        raise ValueError("nonfinite action")
    return base64.b64encode(samples.astype("<f4").tobytes()).decode()


sound, mode = sys.argv[1:]
keys = range(48, 84)
velocities = sorted({v for k, v in banks[sound]})
roots = sorted({near(sound, n, v) for n in keys for v in velocities})
actions = {}
if sound in releases:
    render = keyoff if sound.startswith("harpsi-") else rel
    actions = {n: pcm(render(sound, n, mode)) for n in keys}
if sound in ("cp80", "wurlitzer"):
    actions.update({i: pcm(pedal(sound, bool(i), i)) for i in range(2)})
print(json.dumps(dict(actions=actions, roots=[[k, v, banks[sound][k, v]] for k, v in roots])))
