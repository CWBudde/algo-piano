from pathlib import Path
from statistics import mean,median
from math import sqrt,log10,isfinite,log2
import array,json,sys
def rms(x):
 return sqrt(sum(z*z for z in x)/len(x))
def db(x):
 return 20*log10(max(x,1e-14))
def show(k,x):
 print(k, 'mean median min max',*[round(a(x),6) for a in (mean,median,min,max)])
a=json.load(open('aligned.json'))
assert len(a)==36
show('First fitted pole deviation, cents',[1200*log2(v['Poles'][0]['Hz']/(440*2**((int(n)-69)/12))) for n,v in a.items()])
e=[ln.split() for ln in open('poles.log')]
for k in ['omp','optimized']:show(k+' 3.5s weighted residual dB',[float(r[2]) for r in e if r[0]==k])
f=[ln.split() for ln in open('align.log')]
for i,k in [(3,'original'),(4,'aligned')]:show(k+' correlation',[float(r[i]) for r in f])
if Path('sweep.log').exists():
 s=[ln.split() for ln in open('sweep.log')]
 if len(s)==72:
  for sr in [44100,48000]:
   x=[float(r[3]) for r in s if r[2]==str(sr)]
   show(str(sr)+' minimum adjacent velocity rise, dB',x)
   assert min(x)>0
assert sys.byteorder=='little'
metrics=[]
source=Path('src') if Path('src').is_dir() else Path('../src')
for n in range(48,84):
 for l in range(3):
  b=f'I{n}-{l}'
  y=array.array('f',Path('eval/'+b+'.raw').read_bytes())
  x=array.array('h',(source/(b+'.wav')).read_bytes()[44:44+192000])
  assert len(y)==len(x)==96000
  gain=rms(y[:9600])/rms(x[:9600])
  r=rms([a*gain-b for a,b in zip(x,y)])
  metrics.append((db(r/rms(y)),abs(db(rms(y[48000:])/rms(x[48000:])/gain)),max(map(abs,y)),abs(db(rms(y[:9600])/[.26,.55,1][l]/(3000/32768)))))
assert all(isfinite(x) for m in metrics for x in m)
for name,t in zip(['2s waveform residual dB','late level MAE dB','abs peak','200ms anchor level absolute error dB'],zip(*metrics)):
 show(name,t)
