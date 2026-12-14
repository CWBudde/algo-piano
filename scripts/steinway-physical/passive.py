"""Call after overlay.py, passing the path of its generated ringing.go."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
needle='func (g *RingingStringGroup) processSample(unisonCrossfeed float32, bridgeCoupling float32) float32 {'
assert s.count(needle)==1 and 'studyScatter' not in s
s=s.replace(needle,needle+"""
 if len(g.strings)>0 && g.strings[0].thiran {
   return g.studyScatter(unisonCrossfeed,bridgeCoupling)
 }""")
s+="""
// Read all incident string waves before reflecting any back through
// their delay lines. InjectForceNext incurs a full sample plus fractional
// delay, which can turn either dissipation term into positive feedback.
func (g *RingingStringGroup) studyScatter(cross,bridge float32)float32{
 var sample float32
 for i,s:=range g.strings {
  x:=s.delayLine[(s.writePos+delayHeadroom)%len(s.delayLine)]
  y:=s.phaseX+s.phaseA*(x-s.phaseY)
  s.phaseX,s.phaseY=x,y
  g.stringOut[i]=y
  sample+=y*g.stringGain(i)
 }
 for i,s:=range g.strings {
  y:=g.stringOut[i]
  if len(g.strings)>1 {
   y+=g.stringGain(i)*(cross*(sample-y)-bridge*sample)
  }
  s.delayLine[s.writePos]=s.processDCBlock(s.processLoopLoss(s.processDispersion(y)))
  s.writePos=(s.writePos+1)%len(s.delayLine)
 }
 return sample
}
"""
p.write_text(s)
