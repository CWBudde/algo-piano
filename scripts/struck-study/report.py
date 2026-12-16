"""Create the local level-matched listening index and combined measurements."""
import csv
from collections import defaultdict
from statistics import mean
from fit import root,counts

names = dict(train='Rhodes · held out',rhodes='Rhodes · fitted',hard='Vibraphone · hard',
             soft='Vibraphone · soft',bells='Tubular bells',glock='Glockenspiel')
out = root/'listen'
html = ['''<!doctype html><meta charset="utf-8"><title>Measured Modal listening study</title>
<style>body{background:#121c24;color:#edf4ee;max-width:980px;margin:4em auto;font:16px system-ui}
button{color:inherit;background:#283a45;padding:8px 12px;border:0;border-radius:4px;cursor:pointer}
button:hover,button.active{background:#abecce;color:#122320}td{padding:3px}td:first-child{width:125px}
a,h2{color:#abecce}footer{position:sticky;bottom:0;background:#121c24;padding:1em 0}
audio{vertical-align:middle;width:54%}</style>
<h1>Measured Modal listening study</h1>
<p>Choose a strike to play from the beginning. Levels match over the first 200 ms.
Layers run from soft to loud. Pitch names follow the source files.</p>
<p>Rhodes recordings adapted from Jeff Learman’s <a href="https://github.com/sfzinstruments/jlearman.jRhodes3d">jRhodes3d</a>
(<a href="https://creativecommons.org/licenses/by/4.0/">CC BY 4.0</a>).
Metals from <a href="https://github.com/sgossner/VCSL">VCSL</a> (CC0).
Trimmed, mono, resampled, level matched and faded.</p>''']
stats = defaultdict(list)
with (root/'measurements.csv').open('w') as f:
    writer = csv.writer(f,lineterminator='\n')
    for name,title in names.items():
        html.append(f'<h2>{title}</h2><table>')
        with (root/f'{name}.csv').open() as src:
            rows = csv.reader(src)
            header = next(rows)
            if name=='train':
                writer.writerow(header)
            clips = defaultdict(list)
            for group,key,layer,count,*values in rows:
                stats[group,int(count)].append(values)
                writer.writerow([group,key,layer,count,*[round(float(x),5) if x else '' for x in values]])
                clips[key,layer].append((group+count,(group+' ' if name=='train' else '')+count))
        for (key,layer),items in clips.items():
            n = int(key)
            note = 'C C# D D# E F F# G G# A A# B'.split()[n%12]+str(n//12-1)
            html.append(f'<tr><td>{note} · layer {layer}</td>')
            for suffix,label in [('ref','Original')]+items:
                path = f'{name}-{key}-{layer}-{suffix}.wav'
                assert (out/path).is_file()
                html.append(f'<td><button data-file="{path}">{label}</button></td>')
            html.append('</tr>')
        html.append('</table>')
html.append('''<footer><audio controls></audio> <span>Choose a recording</span></footer>
<script>
const player=document.querySelector('audio')
document.querySelectorAll('button').forEach(b=>b.onclick=()=>{
 document.querySelector('.active')?.classList.remove('active')
 b.classList.add('active')
 player.src=b.dataset.file
 document.querySelector('span').textContent=b.dataset.file
 player.play()
})
</script>''')
(out/'index.html').write_text('\n'.join(html))
for (g,c),rows in stats.items():
    print(g,c,*[round(mean(float(x) for x in col if x),2) for col in zip(*rows)])
