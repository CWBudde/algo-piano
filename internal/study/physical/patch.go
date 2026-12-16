// Package physical builds the offline fitters of the physical piano models. It
// patches a checkout of the frozen study revision e3c02ff in the working
// directory. See scripts/steinway-physical.
package physical

import (
	"go/format"
	"os"
	"path/filepath"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	waveguide      = "scripts/steinway-physical/dwg/main.go.in"
	waveguideStudy = "scripts/steinway-physical/dwg/study.go.in"
	modes          = "scripts/steinway-physical/modal/main.go.in"
)

type edit = [2]string

func read(path string) string { return string(kit.Must(os.ReadFile(path))) }

func writeGo(path, text string) {
	kit.WriteFile(path, kit.Must(format.Source([]byte(text))))
}

// rewrite changes a Go template of the snapshot.
func rewrite(path string, change func(s string) string) { writeGo(path, change(read(path))) }

// every replaces all occurrences, of which there has to be at least one.
func every(text, old, replacement string) string {
	kit.Assert(strings.Contains(text, old), "unexpected study revision at %q", old)
	return strings.ReplaceAll(text, old, replacement)
}

// cut splits text before the first occurrence of a mark.
func cut(text, mark string) (before, from string) {
	i := strings.Index(text, mark)
	kit.Assert(i >= 0, "unexpected study revision at %q", mark)
	return text[:i], text[i:]
}

// own reads a template of this checkout, rather than of the snapshot.
func own(name string) string {
	return strings.TrimPrefix(read(kit.Root("scripts/steinway-physical", name)), "package main")
}

// Stages extend the snapshot one after another. A solver is built after each
// of them, except dwg and balance, which need the following one.
var stages = map[string]func(args []string){
	"dwg":     func([]string) { patchWaveguide() },
	"modal":   func([]string) { rewrite(modes, outerModes) },
	"refine":  refine,
	"balance": func([]string) { rewrite(modes, balanceModes) },
	"force":   func([]string) { rewrite(waveguide, reproject) },
	"polish":  func([]string) { rewrite(modes, polishGains) },
	"attack":  func([]string) { rewrite(waveguide, refineAttack) },
	"middle":  func([]string) { rewrite(modes, includeMiddle) },
}

// patchStep applies one stage to the snapshot in the working directory.
func patchStep(args []string) {
	kit.Args(args, 1, 2, "physical patch dwg|modal|refine [contrasts]|balance|force|polish|attack|middle")
	stage := stages[args[0]]
	kit.Assert(stage != nil, "unknown stage %q", args[0])
	stage(args[1:])
}

// patchWaveguide extends the waveguide fit to the keys outside C3 to B5.
func patchWaveguide() {
	rewrite(waveguide, func(s string) string {
		s = kit.Edited(s,
			edit{`"slices"`, `"strconv"`},
			edit{"p.MinNote, p.MaxNote = 48, 83", "p.MinNote, p.MaxNote = 21, 108"},
			edit{"for n := 48; n <= 83; n++ {", `
	first, last := 21, 108
	var err error
	if s := os.Getenv("FIRST"); s != "" { first, err = strconv.Atoi(s); must(err) }
	if s := os.Getenv("LAST"); s != "" { last, err = strconv.Atoi(s); must(err) }
	if first < 21 || last > 108 || last < first { panic("invalid note bounds") }
	for n := first; n <= last; n++ {
		if n >= 48 && n <= 83 { continue }`})
		// The seed uses all layers to disambiguate weak bass fundamentals and
		// overlapping harmonics. Estimate the first resonance and stiffness
		// jointly.
		head, rest := cut(s, "func target(")
		_, tail := cut(rest, "func fit(")
		s = head + targetCode + tail
		return kit.Edited(s,
			edit{"for k, f := range hz {", "for k, f := range hz {\n if f >= maxPartial { break }"},
			edit{"for k, h := range v.Hz {", "for k, h := range v.Hz {\n if h >= maxPartial { break }"},
			edit{"for k, t := range target {\n\t\t\t\tvar a", "for k, t := range target {\n if v.Hz[k] >= maxPartial { break }\n var a"},
			edit{"for k := range cols {", `for k := range cols {
	if v.Hz[k%24/2] >= maxPartial {
		cols[k] = make([]complex128, len(ref))
		continue
	}`},
			// The 12-mode seed has no force left in an unsupported harmonic.
			edit{"math.Sqrt(power/float64(len(starts)))", "math.Sqrt(max(0, power)/float64(len(starts)))"},
			// Equalize the maximum pitch correction in cents on low bass keys.
			edit{"x[6+j] * .22", "x[6+j] * min(.22, base.Loops[j][0]*.002)"})
	})

	// A short waveguide cannot represent a 25-column spatial basis at the top
	// of the keyboard. Restrict both Gram solves to the supported modes.
	rewrite(waveguideStudy, func(s string) string {
		return limitRank(kit.Edited(s, edit{"for i, f := range v.Hz {", `used := 1
	for i, f := range v.Hz {
		if f >= .44*math.Min(44100, sr) || 2*(i+1)+1 > len(kernel) { break }
		used++`}))
	})
}

// limitRank restricts loops over the spatial basis to its used columns.
func limitRank(s string) string {
	s = kit.Edited(s, edit{"for i, w := range omega {", "for i, w := range omega[:used] {"},
		edit{"for k, w := range omega {", "for k, w := range omega[:used] {"})
	for _, v := range []string{"i", "j", "k"} {
		s = strings.ReplaceAll(s, v+" < N;", v+" < used;")
	}
	return every(s, "i := N - 1;", "i := used - 1;")
}

const targetCode = `
// Use the same frequency limit at both calibration sample rates.
const maxPartial = .44 * 44100

func target(n int, v *piano.StudyNote) (out [3]obs) {
    var takes [3][]float32
    const size = 1<<17
    plan, err := fft.NewPlanReal64(size); must(err)
    in := make([]float64, size)
    bins := make([]complex128, size/2+1)
    spectrum := make([]float64, len(bins))
    // The top octave dies quickly. A shorter window favors its direct attack.
    length := 72000
    if n>=84 { length=14400 }
    for l := range 3 {
        x:=raw(n,l)
        gain := float32(levels[l]/rms(x[:9600]))
        for i := range x { x[i]*=gain }
        takes[l] = x
        for i,y := range x[:length] {
            in[i] = float64(y)*(1-math.Cos(2*math.Pi*float64(i)/float64(length)))/levels[l]/float64(length)
        }
        must(plan.Forward(bins, in))
        for j,z := range bins { spectrum[j] += cmplx.Abs(z)/3 }
    }
    nominal := 440*math.Exp2(float64(n-69)/12)
    strength := func(f float64) float64 {
        p := f * size / 48000
        i := int(p)
        return spectrum[i]+(p-float64(i))*(spectrum[i+1]-spectrum[i])
    }
    best, pitch, stiffness := -1., 0., 0.
    test := func(cents, b float64) {
        f := nominal * math.Exp2(cents/1200)
        var score float64
        for k:=1;k<=12;k++ {
            h := float64(k)*f*math.Sqrt(1+b*float64(k*k-1))
            if h>=maxPartial { break }
            score += math.Log1p(150*strength(h))/math.Sqrt(float64(k))
        }
        if score>best {best,pitch,stiffness=score,cents,b}
    }
    for c:=-70;c<=70;c++ {
        for b:=.00004;b<=.006;b*=1.08 { test(float64(c),b) }
    }
    for _,step:=range []float64{.1,.01} {
        c,b:=pitch,stiffness
        for i:=-10;i<=10;i++ {
            for j:=-10;j<=10;j++ {
                test(c+step*float64(i),clip(b*(1+.08*step*float64(j)),.00004,.006))
            }
        }
    }
    f:=nominal*math.Exp2(pitch/1200)
    for k:=range v.Hz {
        v.Hz[k]=float64(k+1)*f*math.Sqrt(1+stiffness*float64(k*(k+2)))
    }
    fmt.Println("seed",n,f,pitch,stiffness)
    for l:=range takes {out[l]=measure(takes[l],v.Hz)}
    return
}
`

// outerModes extends the modal fit to the keys outside the first web demo.
func outerModes(s string) string {
	return kit.Edited(s,
		edit{"p.MinNote, p.MaxNote = 48, 83", "p.MinNote, p.MaxNote = 21, 108"},
		edit{`for n := env("FIRST", 48); n <= env("LAST", 83); n++ {`, `first, last := env("FIRST", 21), env("LAST", 108)
	if first < 21 || last > 108 || first > last || (first >= 48 && last <= 83) {
		panic("expected at least one key in 21..47 or 84..108")
	}
	for n := first; n <= last; n++ {
		if n >= 48 && n <= 83 {
			continue
		}`},
		// The previous 75 Hz minimum excludes A0 through D2. Retain the old
		// rumble cutoff for treble keys. Allow stretched tuning at both ends.
		edit{"f < 75 ||", "f < min(75., .8*f0) ||"},
		edit{"math.Abs(f-f0) > .02*f0", "math.Abs(f-f0) > .05*f0"},
		edit{")), 70, 15000)", ")), 20, 15000)"},
		// A missing or very weak bass fundamental need not have an FFT peak.
		// Start that pole at equal temperament and solve against the audio.
		edit{`panic("missing fundamental")`, `if len(note.Poles) != 0 {
				panic(fmt.Sprintf("no residual peaks for key %d", n))
			}
			fmt.Println("nominal fundamental seed", n)
			a = []pole{{Hz: f0, Rate: .65}}`})
}

// includeMiddle fits the middle keys like the outer ones.
func includeMiddle(s string) string {
	return kit.Edited(s,
		edit{" || (first >= 48 && last <= 83)", ""},
		edit{"\t\tif n >= 48 && n <= 83 {\n\t\t\tcontinue\n\t\t}\n", ""})
}

// refine prepares the extended fit. With contrasts, the waveguide search has
// fewer dimensions.
func refine(args []string) {
	kit.Args(args, 0, 1, "physical patch refine [contrasts]")
	contrasts := len(args) == 1
	kit.Assert(!contrasts || args[0] == "contrasts", "unknown variant %v", args)

	// Treble upper partials vanish quickly. Search the full residual bandwidth
	// to capture lower board modes once the fundamental is established.
	rewrite(modes, func(s string) string {
		return kit.Edited(s,
			edit{"f < min(75., .8*f0)", "f < 20"},
			edit{"bonus := math.Pow(1+math.Pow(f/1500, 2), .72)", "bonus := math.Pow(1+math.Pow(f/1500, 2), .23)"},
			edit{"math.Abs(f-f0) > .05*f0", "math.Abs(f-f0) > .06*f0"})
	})

	// Restart from the calibrated standard solution. Allow relatively large
	// changes for the fast treble losses. Fit the per-string excitation jointly
	// with the three pole parameters so a quiet slow component can outlive a
	// louder hammer transient. No new runtime parameters are required.
	rewrite(waveguide, func(s string) string {
		head, s := cut(s, "func lossPolish()")
		s = kit.Edited(s,
			edit{"seed := int64(45 + n)", "seed := int64(9251 + n)"},
			edit{"NewDefaultConfig(9)", "NewDefaultConfig(18)"},
			edit{"make([]float64, 9)", "make([]float64, 18)"},
			edit{"c.MaxIterations = 38", "c.MaxIterations = 120"},
			edit{"s, q, e := distance(ref[l], a.frames(y))", `
				frames := a.frames(y)
				s, q, e := distance(ref[l], frames)
				attack, linear, _ := distance(ref[l][:2], frames[:2])
				cost += .18*attack + .12*linear`},
			edit{".045*math.Abs(tail(y)-tails[l])", ".045*min(15.,math.Abs(tail(y)-tails[l]))"})
		before, rest := cut(s, "z.Loops[j][1] =")
		_, after := cut(rest, "return score(z)")
		s = before + `
				z.Loops[j][1] = clip(base.Loops[j][1]*math.Exp(2.8*x[j]), .06, 65)
				z.Loops[j][2] *= math.Exp(2*x[3+j])
				z.Loops[j][0] += x[6+j] * min(6., base.Loops[j][0]*.0015)
				for l := range 3 {
					gain := math.Exp(2*x[9+3*l+j])
					for k := range 24 {
						z.Force[l][24*j+k] *= gain
					}
				}
			}
			` + after
		if !contrasts {
			return head + s
		}
		// Anchor FFT scores discard absolute scale. Fix it before blending,
		// then refresh orientations and regenerate both rate-specific gain
		// tables.
		return head + kit.Edited(s,
			edit{"NewDefaultConfig(18)", "NewDefaultConfig(15)"},
			edit{"make([]float64, 18)", "make([]float64, 15)"},
			edit{"gain := math.Exp(2*x[9+3*l+j])", `
					g := contrastOffsets(x[9+2*l], x[10+2*l], [3]float64{2,2,2})
					gain := math.Exp(g[j])`},
			edit{"clear(v.Adjust44[:])", `
		clear(v.Adjust44[:])
		for l, vel := range velocities {
			r := rms(render(vel, 9600))
			if !(r > 0) || math.IsInf(r,0) {panic("invalid anchor level")}
			for i := range v.Force[l] {v.Force[l][i] *= levels[l]/r}
		}
		` + calibration(head)}) + own("contrasts/coordinates.go.in")
	})
}

// calibration is the part of the spatial solver that refreshes orientations.
func calibration(head string) string {
	_, s := cut(head, "func spatial()")
	_, s = cut(s, "for l := range 2 {")
	s, _ = cut(s, "for vel := 1;")
	return s
}

// balanceModes weights the treble solve by the measured decay.
func balanceModes(s string) string {
	const weights = "for k, r := range []float64{.65, 3.8, 17, 75} {"
	return kit.Edited(s, edit{weights, `
	// Normalize relative to a smoothed three-layer RMS envelope. Cap
	// amplification at 20 dB, preserve the attack and taper the weight
	// beyond the 2 s scoring window. Apply the same weights to the
	// source and atom dictionaries, including derivative projections.
	cumulative := make([]float64, len(s.err)+1)
	for i, x := range s.err {
		w := 1 + min(3., float64(i)/sr)
		cumulative[i+1] = cumulative[i] + (x[0]*x[0]+x[1]*x[1]+x[2]*x[2])/(3*w*w)
	}
	for i:=range s.err {
		t:=float64(i)/sr
		lo,hi:=max(0,i-sr/12),min(len(s.err),i+sr/12)
		power:=(cumulative[hi]-cumulative[lo])/float64(hi-lo)
		attack:=clip((t-.05)/.18,0,1)
		weight:=1+attack*(math.Pow(max(.0001,min(1.,power)),-.25)-1)
		weight*=1-.65*clip((t-2)/.8,0,1)
		ratio:=weight/(1+min(3.,t))
		s.scale[i]*=ratio
		for l:=range 3 {s.err[i][l]*=ratio}
	}
	` + weights},
		edit{"bonus := math.Pow(1+math.Pow(f/1500, 2), .23)", "bonus := 1."})
}

// reproject solves the strikes again after the loops were optimized.
func reproject(s string) string {
	head, rest := cut(s, "func amplitudes(")
	amplitudes, rest := cut(rest, "func spatial()")
	spatial, tail := cut(rest, "func loops()")
	// Keep both initializations, evaluate the actual instrument at checkpoints
	// and keep the original excitation unless a complete render improves.
	amplitudes = every(amplitudes, "start coeff) coeff", "start coeff, consider func(coeff))")
	amplitudes = every(amplitudes, "range 58", "range 144")
	amplitudes = every(amplitudes, "clear(y)", `if it==4 || it==16 || it==57 || it==143 { consider(x) }
			clear(y)`)
	amplitudes = every(amplitudes, "return winner", "consider(winner)")
	spatial = every(spatial, "v.Spatial = true", "v.Spatial = true\n clear(v.Adjust[:])\n clear(v.Adjust44[:])")
	before, rest := cut(spatial, "var start coeff")
	_, rest = cut(rest, "for k := range cols")
	spatial = before + `
			start:=coeff(v.Force[l])
			for i:=range start {start[i]/=levels[l]}
			best:=math.Inf(1)
			var winner coeff
			consider:=func(x coeff) {
				v.Force[l]=x
				y:=render(vel,96000)
				g:=levels[l]/rms(y[:9600])
				if !(g>0 && g<1e6) {return}
				// Use both short and long windows, with an explicit attack
				// term and a capped contribution from the late noise floor.
				fields:=strings.Fields(metrics(n,l,t,y))
				var m [14]float64
				for i,f:=range fields[2:] {
					z,err:=strconv.ParseFloat(f,64);must(err);m[i]=z
				}
				cost:=m[6]+.7*m[7]+.02*m[8]+.18*m[9]+.12*m[10]+.15*m[4]+.025*min(15.,m[12])
				if cost<best {
					best=cost;winner=x
					for i:=range winner {winner[i]*=g}
				}
			}
			consider(start)
			` + rest
	before, rest = cut(spatial, "h := k % 24 / 2")
	_, rest = cut(rest, "for l := range 2")
	spatial = before + `
			}
			amplitudes(cols, ref, start, consider)
			if math.IsInf(best,1){panic("missing force solution")}
			v.Force[l]=winner
		}
		` + rest
	return kit.Replace(head+amplitudes+spatial+tail, `"strconv"`, `"strconv"; "strings"`)
}

// polishGains adds a final pass over the modal gains.
func polishGains(s string) string {
	_, helpers := cut(read(waveguide), "func raw(")
	helpers, _ = cut(helpers, "func evaluate(")
	helpers = every(every(helpers, "fft.", "algofft."), "root, n, l", `d+"src/", n, l`)
	return kit.Replace(s, `case "align":`, `case "polish":
		parallel(func(n int) { polish(n, b[n]) })
		save(d+"aligned.json", b)
	case "align":`) + "\n" + helpers + own("full_polish.go.in")
}

// refineAttack searches treble unison tuning and phases after the force stage.
func refineAttack(s string) string {
	head, s := cut(s, "func lossPolish()")
	contrasts := strings.Contains(s, "func contrastOffsets(")
	before, after, angles := "18", "28", "x[19+3*l+j]"
	if contrasts {
		before, after, angles = "15", "24", "x[15+3*l+j]"
	}
	s = every(s, "9251 + n", "21811 + n")
	s = every(s, "NewDefaultConfig("+before+")", "NewDefaultConfig("+after+")")
	s = every(s, "make([]float64, "+before+")", "make([]float64, "+after+")")
	s = every(s, "c.MaxIterations = 120", "c.MaxIterations = 165")
	s = every(s, "cost += .18*attack + .12*linear", `
				early, ring, _ := distance(ref[l][:5], frames[:5])
				cost += .40*attack + .38*linear + .28*early + .32*ring`)
	s = every(s, ".045*min(15.", ".021*min(30.")
	const tuning = "z.Loops[j][0] += x[6+j] * min(6., base.Loops[j][0]*.0015)"
	if contrasts {
		s = every(s, "z := base", "z := base\n shifts := tuningShifts(n, base.Loops, x[6], x[7], x[8])")
		s = kit.Replace(s, tuning, "z.Loops[j][0] += shifts[j]")
	} else {
		s = kit.Replace(s, tuning, `
				// A shared shift follows the measured stretch. Smaller
				// independent moves correct the unison beating.
				limit:=min(21., .006*base.Loops[j][0])
				if n>=107 {limit=49}
				z.Loops[j][0] += x[18]*limit + x[6+j]*min(8., .002*base.Loops[j][0])`)
	}
	start, rest := cut(s, "for k := range 24 {")
	_, rest = cut(rest, "}")
	s = start + `
					si,co:=math.Sincos(1.3*` + angles + `)
					for k:=range 12 {
						q:=24*j+2*k
						u,v:=base.Force[l][q],base.Force[l][q+1]
						z.Force[l][q]=gain*(co*u-si*v)
						z.Force[l][q+1]=gain*(si*u+co*v)
					` + rest
	if !contrasts {
		s = every(s, "*v = winner", "*v = winner\n"+calibration(head))
	}
	return head + s
}

// paired limits both searches of the contrast study to the same small budget
// and adds a second random seed.
func paired(args []string) {
	kit.Args(args, 1, 1, "physical paired MAIN.go")
	rewrite(args[0], func(s string) string {
		head, s := cut(s, "func lossPolish()")
		s = iterations.ReplaceAllString(s, "c.MaxIterations = 12; c.Lambda = 12")
		s = seeds.ReplaceAllString(s, `seed := int64($1 + n); if os.Getenv("REPEAT") == "1" { seed += 1000 }`)
		kit.Assert(strings.Contains(s, "c.Lambda = 12") && strings.Contains(s, `"REPEAT"`), "unexpected search in %s", args[0])
		return head + s
	})
}

// checkTool builds the A0 to C8 verification binary. The web voice it plays
// covers C3 to B5 only, so its range is extended.
func checkTool(args []string) {
	kit.Args(args, 1, 1, "physical check-tool OUT")
	o := kit.NewOverlay(kit.Must(os.Getwd()), kit.MakeDir(args[0]))
	o.Patch("internal/webvoice/physical.go",
		edit{`"github.com/cwbudde/algo-piano/internal/compact"`, ""},
		edit{"compact.MinNote, compact.MaxNote", "21, 108"})
	o.Put("check88.go", read(kit.Root("scripts/steinway-physical/full_check.go.in")))
	overlay := o.Write()
	goTool(nil, "build", "-ldflags=-s", "-overlay="+overlay, "-o", filepath.Join(filepath.Dir(overlay), "check88"), "./check88.go")
}
