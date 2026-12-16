"""Check the offline study outputs, interpolation anchors and bypass."""
import csv
import json
import re
import wave
import numpy as np
from evaluate import root, strike, velocities, counts

for n in (45,55,65):
    for c in counts:
        p = json.loads((root/'train'/f'{n}-{c}.json').read_text())['Poles']
        assert len(p)==c
        for v in velocities:
            assert np.array_equal(strike(p,v),strike(p,v,bark=0,bark_db=0))
        for i,v in enumerate(velocities[::2]):
            expected = [complex(q['X'][i],q['Y'][i]) for q in p]
            np.testing.assert_allclose(strike(p,v,1), expected, atol=1e-12)
        assert not np.array_equal(strike(p,103.5),strike(p,103.5,1))
        assert not np.array_equal(strike(p,120),strike(p,120,bark_db=3))
        assert np.array_equal(strike(p,60),strike(p,60,bark_db=3))

folder = root/'listen'
paths = re.findall('data-file="([^"]+)"',(folder/'index.html').read_text())
assert len(paths)==len(set(paths))==264
levels = {}
for path in paths:
    with wave.open(str(folder/path)) as w:
        assert (w.getframerate(),w.getnchannels(),w.getsampwidth())==(48000,1,2)
        x = np.frombuffer(w.readframes(w.getnframes()),'<i2').astype(float)
        assert 4*48000 <= len(x) <= 10*48000 and 0<abs(x).max()<32767
        levels.setdefault(path.rsplit('-',1)[0],[]).append(np.std(x[:9600])**2+np.mean(x[:9600])**2)
assert len(levels)==48
assert max(10*np.log10(max(v)/min(v)) for v in levels.values())<.01
with (root/'measurements.csv').open() as f:
    rows = list(csv.reader(f))[1:]
    assert len(rows)==216 and all(np.isfinite(float(x)) for row in rows for x in row[1:] if x)
print('Verified 264 WAVs, 48 comparison groups, 216 measurements and Rhodes controls.')
