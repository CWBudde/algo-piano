"""Patch the offline e3c02ff waveguide study in a disposable checkout before build.sh."""
from pathlib import Path
import subprocess

source = Path("scripts/steinway-physical/dwg")


def edit(text, old, new):
    if text.count(old) != 1:
        raise ValueError(f"Unexpected study revision at {old!r}")
    return text.replace(old, new)


def write(name, text):
    formatted = subprocess.check_output(["gofmt"], input=text.encode())
    (source / name).write_bytes(formatted)


main = (source / "main.go.in").read_text()
main = edit(main, '"slices"', '"strconv"')
main = edit(main, 'p.MinNote, p.MaxNote = 48, 83', 'p.MinNote, p.MaxNote = 21, 108')
main = edit(main, 'for n := 48; n <= 83; n++ {', '''
    first, last := 21, 108
    var err error
    if s := os.Getenv("FIRST"); s!="" {first,err=strconv.Atoi(s);must(err)}
    if s := os.Getenv("LAST"); s!="" {last,err=strconv.Atoi(s);must(err)}
    if first<21 || last>108 || last<first {panic("invalid note bounds")}
    for n := first; n <= last; n++ {
        if n>=48 && n<=83 { continue }''')

# The seed uses all layers to disambiguate weak bass fundamentals and
# overlapping harmonics. Estimate the first resonance and stiffness jointly.
start = main.index("func target(")
end = main.index("func fit(", start)
main = main[:start] + '''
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
''' + main[end:]
main = edit(main, 'for k, f := range hz {', '''for k, f := range hz {
    if f >= maxPartial { break }''')
main = edit(main, 'for k, h := range v.Hz {', '''for k, h := range v.Hz {
    if h >= maxPartial { break }''')
main = edit(main, 'for k, t := range target {\n\t\t\t\tvar a', '''for k, t := range target {
    if v.Hz[k] >= maxPartial { break }
    var a''')
main = edit(main, 'for k := range cols {', '''for k := range cols {
    if v.Hz[k%24/2] >= maxPartial {
        cols[k]=make([]complex128,len(ref))
        continue
    }''')
# The 12-mode seed has no force left in an unsupported harmonic.
main = edit(main, 'math.Sqrt(power/float64(len(starts)))', 'math.Sqrt(max(0,power)/float64(len(starts)))')
# Equalize the maximum pitch correction in cents on low bass keys.
main = edit(main, 'x[6+j] * .22', 'x[6+j] * min(.22, base.Loops[j][0]*.002)')
write("main.go.in", main)

# A short waveguide cannot represent a 25-column spatial basis at the
# top of the keyboard. Restrict both Gram solves to the supported modes.
study = (source / "study.go.in").read_text()
study = edit(study, 'for i, f := range v.Hz {', '''used := 1
    for i, f := range v.Hz {
        if f >= .44*math.Min(44100,sr) || 2*(i+1)+1>len(kernel) {break}
        used++''')
study = edit(study, 'for i, w := range omega {', 'for i, w := range omega[:used] {')
study = edit(study, 'for k, w := range omega {', 'for k, w := range omega[:used] {')
study = study.replace('i < N;', 'i < used;').replace('j < N;', 'j < used;')
study = study.replace('k < N;', 'k < used;').replace('i := N - 1;', 'i := used - 1;')
write("study.go.in", study)
