from pathlib import Path
import json
d=Path(__file__).resolve().parent
r={}
for name in ['params','control','ringing','modal_group','study']:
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
  edit('type StringBank struct {','type StringBank struct {\nstudy bool')
  edit('sb.initDistanceMap()', '''if params!=nil && params.Study!=nil {sb.calibrate(params)}
 sb.initDistanceMap()''')
  edit('attackSamples :=','if sb.study {attackSec=.016}\nattackSamples :=')
 if name=='modal_group':
  edit("modeStart[i+1] = modeStart[i] + int32(count)",'''if params!=nil && params.Study[note]!=nil{
 count=(len(params.Study[note].Poles)+len(detunes)-1-i)/len(detunes)
 }
 modeStart[i+1] = modeStart[i] + int32(count)''')
 if name=='control':
  edit('type hammerStrike struct {','type hammerStrike struct {\npulse []float32\nweight []complex64')
  edit('// Initialize attack noise burst if enabled.', '''if h.params!=nil && h.params.Study[note]!=nil {strike.prepare(h,velocity)}
 // Initialize attack noise burst if enabled.''')
  edit('if ev.hammer.InContact() {','''if ev.pulse!=nil {
 ev.excite(bank)
 alive=len(ev.pulse)>0
 }else if ev.hammer.InContact() {''')
 (d/p.name).write_text(s)
r[str(Path('runstudy.go').resolve())]=str(d/'main.go')
(d/'overlay.json').write_text(json.dumps({'Replace':r}))
