"""Fetch only selected CC0 strikes from the same VCSL revision as Kawai."""
from concurrent.futures import ThreadPoolExecutor
from urllib.parse import quote
from subprocess import run as command
from fit import root, run

rev = 'c1ea7bcc3c7309650ab0da9d15c9cd1fbc4a4c7e'
base = f'https://raw.githubusercontent.com/sgossner/VCSL/{rev}/Idiophones/Struck%20Idiophones/'
groups = {}
for mallet, levels in [('hard',(2,3)),('soft',(1,2))]:
    groups[mallet] = {key:[f'Vibraphone/{mallet.title()} Mallets/Vibes_{mallet}_{note}_v{v}_rr1_Main.wav'
                           for v in levels] for key,note in [(45,'A2'),(55,'G3'),(69,'A4')]}
groups['bells'] = {key:[f'Tubular Bells 2/TB_hit_{note}_v{v}_1.wav' for v in (2,4)]
                   for key,note in [(60,'C4'),(67,'G4'),(72,'C5')]}
groups['glock'] = {key:[f'Glockenspiel/glock_{v}_{note}_01.wav' for v in ('soft','medium','loud')]
                   for key,note in [(67,'G4'),(79,'G5'),(84,'C6')]}


def fetch(path):
    dest = root/path
    dest.parent.mkdir(parents=True,exist_ok=True)
    command(['curl','-fsSL','--retry','3',base+quote(path),'-o',dest],check=True)


if __name__ == '__main__':
    import sys
    if '--fetch' in sys.argv:
        with ThreadPoolExecutor(4) as pool:
            list(pool.map(fetch,[p for group in groups.values() for paths in group.values() for p in paths]))
    else:
        for name,group in groups.items():
            run(name,{key:[root/p for p in paths] for key,paths in group.items()})
