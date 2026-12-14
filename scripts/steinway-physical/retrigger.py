"""Apply to generated study overlays after overlay.py, before go build."""
import re
import sys
from pathlib import Path
import subprocess

d = Path(sys.argv[1]).resolve()
control = d / "control.go"
ringing = d / "ringing.go"
cs, rs = control.read_text(), ringing.read_text()

def edit(s,a,b):
    if s.count(a) != 1:
        raise ValueError(f"{a!r} must occur exactly once")
    return s.replace(a,b)

cs=edit(cs,"type hammerStrike struct {","type hammerStrike struct {\nstudyStarted bool")
cs=edit(cs,"ev.excite(bank)", """
    if len(ev.pulse)>0 {
        if !ev.studyStarted {
            bank.studyRetrigger(note)
            ev.studyStarted=true
        }
        ev.excite(bank)
    }""")
rs=edit(rs,"type StringBank struct {","type StringBank struct {\nstudyTails [128]*studyRelease")
rs=edit(rs,"s *= t * t * t * (4 - 3*t + 14*t*t*(1-t)*(1-t))","""
    rise := t * t * t * (4 - 3*t + 14*t*t*(1-t)*(1-t))
    s *= rise
    if tail := sb.studyTails[note]; tail!=nil && tail.active {
        s += (1-rise)*tail.advance(g,sb.unisonCrossfeed,sb.bridgeCoupling)
    }""")
rs=edit(rs,"sb.attackAge[note] = -1","""sb.attackAge[note]=-1
    if tail:=sb.studyTails[note]; tail!=nil {tail.active=false}""")
rs=edit(rs,"sb.attackAge[note] = 0","""sb.attackAge[note]=0
    if tail:=sb.studyTails[note]; tail!=nil {tail.active=false}""")
rs+="""
// A retrigger adds a fresh excitation to an already ringing group.
// Preserve the old motion at full amplitude during the new radiation rise.
// Advance an independent copy of the old strings for just that interval.
// Neither the copy nor the rise feeds back into the bridge.
type studyRelease struct {
    active bool
    saved ringingGroup
}

func (sb *StringBank) studyRetrigger(note int) {
    // Impacts within the same rise share that ongoing attack.
    if sb.attackAge[note]!=-1 {return}
    t:=sb.studyTails[note]
    if t==nil {
        t=&studyRelease{}
        sb.studyTails[note]=t
    }
    switch src:=sb.activeGroup(note).(type){
    case *RingingStringGroup:
        dst,_:=t.saved.(*RingingStringGroup)
        if dst==nil{
            dst=&RingingStringGroup{strings:make([]*StringWaveguide,len(src.strings)),stringOut:make([]float32,len(src.stringOut))}
            for i,s:=range src.strings{dst.strings[i]=&StringWaveguide{delayLine:make([]float32,len(s.delayLine))}}
            t.saved=dst
        }
        strings,out:=dst.strings,dst.stringOut
        *dst=*src
        dst.strings,dst.stringOut=strings,out
        for i,s:=range src.strings{
            line:=dst.strings[i].delayLine
            *dst.strings[i]=*s
            dst.strings[i].delayLine=line
            copy(line,s.delayLine)
        }
    case *ModalStringGroup:
        dst,_:=t.saved.(*ModalStringGroup)
        if dst==nil{
            dst=&ModalStringGroup{soaBuf:make([]float32,len(src.soaBuf)),stringOut:make([]float32,len(src.stringOut))}
            t.saved=dst
        }
        buf,out:=dst.soaBuf,dst.stringOut
        *dst=*src
        dst.soaBuf,dst.stringOut=buf,out
        dst.restoreOwnSlices()
        // The group may be in an arena. Its current state is then in
        // the live slices, not necessarily in its backing array.
        copy(dst.re,src.re); copy(dst.im,src.im)
        copy(dst.cosW,src.cosW);copy(dst.sinW,src.sinW)
        copy(dst.decay,src.decay);copy(dst.gain,src.gain)
        copy(dst.decayDamped,src.decayDamped)
        copy(dst.decayUndamped,src.decayUndamped)
        clear(dst.acc)
    default:return
    }
    t.active=true
    sb.attackAge[note]=1
}

func (t *studyRelease) advance(live ringingGroup, unison, bridge float32) float32{
    if amount:=live.damperAmount();amount!=t.saved.damperAmount(){
        t.saved.setKeyDown(false)
        t.saved.setSustainAmount(1-amount)
    }
    return t.saved.processSample(unison,bridge)
}
"""
control.write_text(cs)
ringing.write_text(rs)
subprocess.run(["gofmt","-w",str(control),str(ringing)],check=True)
