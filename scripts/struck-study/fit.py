"""Run the historical strike matrix through the shared Go solver."""
import os
import subprocess
import gzip
import json
import tempfile
import wave
from pathlib import Path
import numpy as np

here = Path(__file__).resolve().parent
root = Path(os.environ["D"]).resolve()
sr = 48000
counts = (16, 32, 64, 144)


def prepare(folder, key, files):
    (folder/'src').mkdir(exist_ok=True, parents=True)
    for i, f in enumerate(files):
        raw = subprocess.check_output(['ffmpeg','-loglevel','error','-i',f,'-ac','1','-ar',str(sr),'-f','f32le','-'])
        x = np.frombuffer(raw, '<f').astype(float)
        start = max(0, np.argmax(abs(x) > .02*abs(x).max()) - 48)
        x = x[start:]
        print(folder.name, key, f.name, round(len(x)/sr,3), start, flush=True)
        (folder/"src"/f"I{key}-{i}.length").write_text(str(len(x)))
        x = np.pad(x, (0,max(0,6*sr-len(x))))
        with wave.open(str(folder/'src'/f'I{key}-{i}.wav'),'wb') as w:
            w.setparams((1,2,sr,0,'NONE',''))
            w.writeframes(np.rint(x/abs(x).max()*32000).astype('<i2').tobytes())


def run(name, sources):
    from concurrent.futures import ThreadPoolExecutor
    folder = root/name
    for key, files in sources.items():
        prepare(folder,key,files)
    binary = root/'pianolab'
    subprocess.run(['go', 'build', '-o', binary, './cmd/pianolab'],
                   cwd=here.parents[1], check=True)

    def job(args):
        key, count = args
        # The study only reads raw poles. The velocity labels are unused.
        inputs = [folder/'src'/f'I{key}-{i}.wav' for i in range(len(sources[key]))]
        velocities = ','.join(str(i+1) for i in range(len(inputs)))
        with tempfile.TemporaryDirectory(dir=root) as work:
            bank = Path(work)/'fit.json.gz'
            subprocess.run([binary, 'fit', name, '--notes', str(key), '--prepared',
                            '--velocities', velocities, '--modes', str(count),
                            '--out', bank, *inputs], check=True)
            with gzip.open(bank) as f:
                poles = json.load(f)['zones'][0]['poles']
        (folder/f'{key}-{count}.json').write_text(json.dumps({'Poles': poles}))

    with ThreadPoolExecutor(6) as pool:
        list(pool.map(job, [(key,c) for c in counts for key in sources]))


if __name__ == '__main__':
    refs = {n: sorted(root.glob(f'j*/j*/A_{n:03d}_*.flac'),reverse=True) for n in (45,55,65)}
    assert all(len(v)==5 for v in refs.values())
    run('train', {n:v[::2] for n,v in refs.items()})
    run('rhodes',refs)
