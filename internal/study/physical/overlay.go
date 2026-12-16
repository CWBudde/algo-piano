package physical

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

var (
	iterations = regexp.MustCompile(`c\.MaxIterations = [0-9]+`)
	seeds      = regexp.MustCompile(`seed := int64\(([0-9]+) \+ n\)`)
)

func run(out io.Writer, env []string, name string, args ...string) {
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr = out, os.Stderr
	cmd.Env = append(os.Environ(), env...)
	kit.Check(cmd.Run())
}

// goTool runs the Go toolchain in the working directory.
func goTool(env []string, args ...string) { run(os.Stdout, env, "go", args...) }

// Edits shared by both engines.
var (
	noteParams  = edit{"type Params struct {", "type Params struct {\nStudy map[int]*StudyNote"}
	bankFlag    = edit{"type StringBank struct {", "type StringBank struct {\nstudy bool"}
	bankLevels  = edit{"sb.initDistanceMap()", "if params!=nil && params.Study!=nil {sb.calibrate(params)}\n sb.initDistanceMap()"}
	strikeSetup = edit{"// Initialize attack noise burst if enabled.", `if h.params!=nil && h.params.Study[note]!=nil {strike.prepare(h,velocity)}
 // Initialize attack noise burst if enabled.`}
	strikePulse = edit{"if ev.hammer.InContact() {", `if ev.pulse!=nil {
 ev.excite(bank)
 alive=len(ev.pulse)>0
 }else if ev.hammer.InContact() {`}
)

func attackFade(seconds string) edit {
	return edit{"attackSamples :=", "if sb.study {attackSec=" + seconds + "}\nattackSamples :="}
}

// overlayStep writes the engine for a fitter to DIR, which already holds the
// study.go and main.go of its model. The seed is a waveguide that starts the
// fits of both models.
func overlayStep(args []string) {
	kit.Args(args, 2, 2, "physical overlay seed|dwg|modal DIR")
	model, dir := args[0], kit.Must(filepath.Abs(args[1]))
	o := kit.NewOverlay(kit.Must(os.Getwd()), dir)
	ringing := []edit{bankFlag, bankLevels}
	switch model {
	case "modal":
		o.Patch("piano/control.go", modalControl()...)
		o.Patch("piano/modal_group.go", edit{"modeStart[i+1] = modeStart[i] + int32(count)", `if params!=nil && params.Study[note]!=nil{
 count=(len(params.Study[note].Poles)+len(detunes)-1-i)/len(detunes)
 }
 modeStart[i+1] = modeStart[i] + int32(count)`})
		ringing = append(append(ringing, attackFade(".016")), retriggerBank...)
	case "dwg":
		o.Patch("piano/control.go", append(waveguideControl(), retriggerControl...)...)
		ringing = append(append(append(ringing, attackFade(".021"), threeStrings), retriggerBank...), scatterCall)
	case "seed":
		o.Patch("piano/control.go", waveguideControl()...)
		ringing = append(ringing, attackFade(".020"), threeStrings)
	default:
		kit.Assert(false, "unknown model %q", model)
	}
	source := kit.Edited(read("piano/ringing.go"), ringing...)
	if model == "dwg" {
		source += scatterCode
	}
	if model != "seed" {
		source += retriggerCode
	}
	o.Put("piano/ringing.go", source)
	if model != "modal" {
		o.Patch("piano/string_waveguide.go", waveguideStrings...)
	}
	o.Patch("piano/params.go", noteParams)
	o.Add("piano/study.go", filepath.Join(dir, "study.go"))
	o.Add("runstudy.go", filepath.Join(dir, "main.go"))
	o.Write()
}

func waveguideControl() []edit {
	return []edit{{"type hammerStrike struct {", "type hammerStrike struct {\npulse []float32\nweight [12]float32\n spatial [3][]float32"}, strikeSetup, strikePulse}
}

func modalControl() []edit {
	return append([]edit{{"type hammerStrike struct {", "type hammerStrike struct {\npulse []float32\nweight []complex64"}, strikeSetup, strikePulse}, retriggerControl...)
}

var threeStrings = edit{"detunes, gains := unisonForNote(note, params)", `detunes, gains := unisonForNote(note, params)
  if params!=nil && params.Study[note]!=nil && params.Study[note].Spatial {
    detunes=[]float32{-1,0,1};gains=[]float32{.33333334,.33333334,.33333334}
  }`}

var waveguideStrings = []edit{
	{"delayLength float32", "delayLength float32\nthiran bool\nphaseA,phaseX,phaseY float32\nstudyA,studyB float32\nstudyX,studyY [6]float32"},
	{"delayedSample := s.readDelayFractional(s.delayLength)", `var delayedSample float32
 if s.thiran {
 x:=s.delayLine[(s.writePos+delayHeadroom)%len(s.delayLine)]
 delayedSample=s.phaseX+s.phaseA*(x-s.phaseY)
 s.phaseX,s.phaseY=x,delayedSample
 }else{ delayedSample=s.readDelayFractional(s.delayLength)}`},
	{"a := s.dispersionCoeff", `if s.thiran && s.studyA!=0 {
  for i:=range s.studyX {
   y:=s.studyB*input+s.studyX[i]
   s.studyX[i]=s.studyY[i]+s.studyA*(input-y)
   s.studyY[i]=input-s.studyB*y
   input=y
  }
  return input
 }
 a := s.dispersionCoeff`},
}

const scatterNeedle = "func (g *RingingStringGroup) processSample(unisonCrossfeed float32, bridgeCoupling float32) float32 {"

var scatterCall = edit{scatterNeedle, scatterNeedle + `
 if len(g.strings)>0 && g.strings[0].thiran {
   return g.studyScatter(unisonCrossfeed,bridgeCoupling)
 }`}

const scatterCode = `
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
`

var retriggerControl = []edit{
	{"type hammerStrike struct {", "type hammerStrike struct {\nstudyStarted bool"},
	{"ev.excite(bank)", `
	if len(ev.pulse)>0 {
		if !ev.studyStarted {
			bank.studyRetrigger(note)
			ev.studyStarted=true
		}
		ev.excite(bank)
	}`},
}

var retriggerBank = []edit{
	{"type StringBank struct {", "type StringBank struct {\nstudyTails [128]*studyRelease"},
	{"s *= t * t * t * (4 - 3*t + 14*t*t*(1-t)*(1-t))", `
	rise := t * t * t * (4 - 3*t + 14*t*t*(1-t)*(1-t))
	s *= rise
	if tail := sb.studyTails[note]; tail!=nil && tail.active {
		s += (1-rise)*tail.advance(g,sb.unisonCrossfeed,sb.bridgeCoupling)
	}`},
	{"sb.attackAge[note] = -1", `sb.attackAge[note]=-1
	if tail:=sb.studyTails[note]; tail!=nil {tail.active=false}`},
	{"sb.attackAge[note] = 0", `sb.attackAge[note]=0
	if tail:=sb.studyTails[note]; tail!=nil {tail.active=false}`},
}

const retriggerCode = `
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
`

// testStep runs the regression tests against both engines built in DIR.
func testStep(args []string) {
	kit.Args(args, 1, 1, "physical test DIR")
	dir := kit.Must(filepath.Abs(args[0]))
	for _, model := range []string{"dwg", "modal"} {
		folder, tests := dir, []string{"audit", "dwg"}
		if model == "modal" {
			folder, tests = filepath.Join(dir, "modal"), tests[:1]
		}
		overlay := kit.ReadObject(filepath.Join(folder, "overlay.json"))
		for _, t := range tests {
			overlay.Object("Replace").Set(filepath.Join(kit.Must(os.Getwd()), "piano", "study_"+t+"_test.go"), filepath.Join(dir, t+"_test.go"))
		}
		config := filepath.Join(folder, "tests.json")
		kit.WriteJSON(config, overlay)
		log := kit.Must(os.Create(filepath.Join(folder, "tests.log")))
		defer func() { _ = log.Close() }()
		run(log, []string{"D=" + dir, "MODEL=" + model}, "go", "test", "-tags", "asm", "-overlay="+config, "-count=1", "-v",
			"-run", "^Test(AuditLinear|AuditNoise|AuditHeld|PitchAudit|ProjectionAudit|StabilityAudit)$", "./piano")
	}
}

// allKeys copies a fitter that handles the given keys only into one for all.
func allKeys(args []string) {
	kit.Args(args, 2, 2, "physical all-keys IN.go OUT.go")
	s := read(args[0])
	for {
		i := strings.Index(s, "if n >= 48 && n <= 83 {")
		if i < 0 {
			break
		}
		end := i + strings.Index(s[i:], "}") + 1
		s = s[:i] + s[end:]
	}
	s = strings.ReplaceAll(s, " || (first >= 48 && last <= 83)", "")
	writeGo(args[1], strings.ReplaceAll(s, "make(chan bool, 36)", "make(chan bool, 32)"))
}

// Steps are the commands that prepare, build and judge the fits.
var Steps = map[string]func(args []string){
	"all-keys":       allKeys,
	"capacity-input": capacityInput,
	"capacity-score": capacityScore,
	"check-tool":     checkTool,
	"contrast-check": contrastCheck,
	"contrast-start": contrastStart,
	"dimensions":     dimensions,
	"input":          prepareInput,
	"overlay":        overlayStep,
	"pack":           packStep,
	"pack-kawai":     packKawai,
	"pack-yamaha":    packYamaha,
	"paired":         paired,
	"patch":          patchStep,
	"resonance-seed": resonanceSeed,
	"steinway-input": steinwayInput,
	"test":           testStep,
	"verify-modal":   verifyModal,
	"yamaha-input":   yamahaInput,
}
