from pathlib import Path
import json
d=Path(__file__).resolve().parent
r={}
for name in ['params','control','ringing','string_waveguide','study']:
 p=Path('piano',name+'.go').resolve()
 r[str(p)]=str(d/p.name)
 if name=='study':continue
 s=p.read_text()
 def edit(a,b):
  global s
  assert s.count(a)==1,a
  s=s.replace(a,b)
 if name=='params':edit('type Params struct {','type Params struct {\nStudy map[int]*StudyNote')
 if name=='ringing':
  edit('detunes, gains := unisonForNote(note, params)','''detunes, gains := unisonForNote(note, params)
  if params!=nil && params.Study[note]!=nil && params.Study[note].Spatial {
    detunes=[]float32{-1,0,1};gains=[]float32{.33333334,.33333334,.33333334}
  }''')
  edit('type StringBank struct {','type StringBank struct {\nstudy bool')
  edit('sb.initDistanceMap()', '''if params!=nil && params.Study!=nil {sb.calibrate(params)}
 sb.initDistanceMap()''')
  edit('attackSamples :=','if sb.study {attackSec=.021}\nattackSamples :=')
 if name=='string_waveguide':
  edit('delayLength float32','delayLength float32\nthiran bool\nphaseA,phaseX,phaseY float32\nstudyA,studyB float32\nstudyX,studyY [6]float32')
  edit('delayedSample := s.readDelayFractional(s.delayLength)','''var delayedSample float32
 if s.thiran {
 x:=s.delayLine[(s.writePos+delayHeadroom)%len(s.delayLine)]
 delayedSample=s.phaseX+s.phaseA*(x-s.phaseY)
 s.phaseX,s.phaseY=x,delayedSample
 }else{ delayedSample=s.readDelayFractional(s.delayLength)}''')
  edit('a := s.dispersionCoeff', """if s.thiran && s.studyA!=0 {
  for i:=range s.studyX {
   y:=s.studyB*input+s.studyX[i]
   s.studyX[i]=s.studyY[i]+s.studyA*(input-y)
   s.studyY[i]=input-s.studyB*y
   input=y
  }
  return input
 }
 a := s.dispersionCoeff""")
 if name=='control':
  edit('type hammerStrike struct {','type hammerStrike struct {\npulse []float32\nweight [12]float32\n spatial [3][]float32')
  edit('// Initialize attack noise burst if enabled.', '''if h.params!=nil && h.params.Study[note]!=nil {strike.prepare(h,velocity)}
 // Initialize attack noise burst if enabled.''')
  edit('if ev.hammer.InContact() {','''if ev.pulse!=nil {
 ev.excite(bank)
 alive=len(ev.pulse)>0
 }else if ev.hammer.InContact() {''')
 (d/p.name).write_text(s)
r[str(Path('runstudy.go').resolve())]=str(d/'main.go')
(d/'overlay.json').write_text(json.dumps({'Replace':r}))
