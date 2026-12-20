package reports

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"fmt"
	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/stat"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
)

func pixels(file string, width, height, channels int) []byte {
	data := kit.Must(os.ReadFile(file))
	header := fmt.Sprintf("P5\n%d %d\n255\n", width, height)
	if channels == 3 {
		header = "P6" + header[2:]
	}
	check(bytes.HasPrefix(data, []byte(header)) && len(data) == len(header)+width*height*channels, file)
	return data[len(header):]
}
func trace(pdf, dir string, page int) func(int) float64 {
	p := strconv.Itoa(page)
	plot := filepath.Join(dir, "plot")
	kit.Output(nil, "pdftoppm", "-scale-to", "2520", "-f", p, "-l", p, "-gray", "-singlefile", pdf, plot)
	data := pixels(plot+".pgm", 1783, 2520, 1)
	x0, y0, span, unit := 136.9, 538.3, 288.4, 180.7
	if page == 41 {
		x0, y0, span, unit = 153.6, 544.7, 289.2, 181
	}
	return func(freq int) float64 {
		y := y0 - float64(freq-10)*span/200
		var ink []float64
		for j := 158 * 3; j < 348*3; j++ {
			x := float64(j) / 3
			line := kit.Round(3 * (y + .011*(x-x0)))
			if data[line*1783+j] < 128 {
				ink = append(ink, x)
			}
		}
		check(len(ink) > 0, freq)
		x := kit.Median(ink)
		if page == 40 {
			x = ink[0] + 1
		}
		return 1 - (x-x0-.011*(y0-y))/unit
	}
}
func blockError(x, y []float64, width int) float64 {
	var residuals []float64
	for lo := 0; lo < len(x); lo += width {
		hi := min(lo+width, len(x))
		a, b := stat.LinearRegression(slices.Concat(x[:lo], x[hi:]), slices.Concat(y[:lo], y[hi:]), nil, false)
		for i := lo; i < hi; i++ {
			residuals = append(residuals, a+b*x[i]-y[i])
		}
	}
	return kit.RMS(residuals)
}
func corr(x, y []float64) float64 { return stat.Correlation(x, y, nil) }
func radiation(pdf, dir string) {
	resistance, beta := trace(pdf, dir, 40), trace(pdf, dir, 41)
	fmt.Println("Suzuki Figs. 22–23, frequency in Hz, normalized resistance and beta")
	for _, f := range []int{107, 116, 128, 136, 147, 168, 192} {
		fmt.Println(f, rounded(resistance(f), 4), rounded(beta(f), 4))
	}
	for _, shift := range []int{0, -1, 1} {
		var x, y, z []float64
		for f := 100; f < 210; f++ {
			x = append(x, float64(f))
			y = append(y, resistance(f))
			b := beta(f + shift)
			z = append(z, b*b)
		}
		fmt.Println("Shift in Hz, correlation with beta squared", shift, rounded(corr(y, z), 4))
		for _, width := range []int{10, 20} {
			fmt.Println("Block width, RMSE with frequency and with beta squared", width, rounded(blockError(x, y, width), 4), rounded(blockError(z, y, width), 4))
		}
	}
}

type point [2]float64

func (p point) distance(q point) float64 { return math.Hypot(p[0]-q[0], p[1]-q[1]) }

// Plath Table 4.2 (cm) and marker centers in Figures 6.5 and 6.6 (pixels).
var drives = []point{{30.5, 203}, {35.5, 187}, {43.5, 167}, {52, 143.5}, {62.6, 120.5}, {71.5, 103}, {81.5, 84.5}, {93, 69.5}, {109, 56.5}, {125.5, 48.5}}
var marks = [][]point{
	{{170, 316}, {199, 405}, {247, 517}, {297, 649}, {359, 778}, {412, 875}, {471, 978}, {539, 1063}, {633, 1135}, {731, 1180}},
	{{155, 308}, {187, 402}, {236, 520}, {289, 659}, {354, 795}, {411, 898}, {473, 1007}, {544, 1096}, {643, 1172}, {747, 1220}},
}

func geometry() {
	keys := []float64{41, 43, 46, 50, 54, 59, 65, 73, 83, 94}
	for _, label := range []string{"endpoints", "bracketing"} {
		var errors []float64
		for i := 1; i < 9; i++ {
			a, b := 0, 9
			if label == "bracketing" {
				a, b = i-1, i+1
			}
			t := (keys[i] - keys[a]) / (keys[b] - keys[a])
			var p point
			for j := range p {
				p[j] = drives[a][j] + t*(drives[b][j]-drives[a][j])
			}
			errors = append(errors, p.distance(drives[i]))
		}
		fmt.Println("Bridge interpolation, median/max cm", label, kit.Median(errors), slices.Max(errors))
	}
}
func coordinate(mark []point, axis int) func(float64) int {
	axisOf := func(p point) float64 { return p[axis] }
	x, y := kit.Map(drives, axisOf), kit.Map(mark, axisOf)
	a, b := stat.LinearRegression(x, y, nil, false)
	for i, v := range x {
		check(closeTo(a+b*v, y[i], 2), "drive marker registration")
	}
	return func(v float64) int { return kit.Round(a + b*v) }
}
func color(raw []byte, x, y int, extend bool) float64 {
	var rgb [3][]float64
	for j := y - 4; j <= y+4; j += 4 {
		for i := x - 4; i <= x+4; i += 4 {
			check(i >= 0 && i < 878 && j >= 0 && j < len(raw)/(3*878), "panel edge")
			for c := range rgb {
				rgb[c] = append(rgb[c], float64(raw[(j*878+i)*3+c]))
			}
		}
	}
	score := kit.Median(rgb[0]) - kit.Median(rgb[2])
	if extend && score > 0 {
		score += max(0, 200-kit.Median(rgb[1]))
	}
	return score
}
func ranks(x []float64) []float64 {
	ordered := slices.Sorted(slices.Values(x))
	rank := map[float64]float64{}
	for i := 0; i < len(x); {
		j := i + 1
		for j < len(x) && ordered[i] == ordered[j] {
			j++
		}
		rank[ordered[i]] = float64(i+j) / float64(2*len(x))
		i = j
	}
	return kit.Map(x, func(v float64) float64 { return rank[v] })
}
func interior(delta int) []point {
	var out []point
	for y := 52 + delta; y < 241; y += 4 {
		for _, edge := range [][2]int{{70, 136}, {80, 124}, {90, 112}, {110, 100}, {132, 94}, {162, 90}, {202, 86}, {241, 80}} {
			if y > edge[0] {
				continue
			}
			for x := 10 + delta; x <= edge[1]; x += 4 {
				p := point{float64(x), float64(y)}
				if !slices.ContainsFunc(drives, func(q point) bool { return p.distance(q) < 3 }) {
					out = append(out, p)
				}
			}
			break
		}
	}
	return out
}
func spatial(images [][]byte, mark []point, delta int, extend bool) {
	dx, dy := coordinate(mark, 0), coordinate(mark, 1)
	places := interior(delta)
	var fields [][]float64
	for _, img := range images {
		fields = append(fields, ranks(kit.Map(places, func(p point) float64 { return color(img, dx(p[0]), dy(p[1]), extend) })))
	}
	var pairs, held, pooled, nearest, nearby, coverage []float64
	for i, field := range fields {
		for _, other := range fields[:i] {
			pairs = append(pairs, corr(field, other))
		}
		cols := kit.Transpose(slices.Concat(fields[:i], fields[i+1:]))
		held = append(held, corr(field, ranks(kit.Map(cols, kit.Median))))
		pooled = append(pooled, corr(field, ranks(kit.Map(cols, exactMean))))
		dist := func(j int) float64 { return drives[i].distance(drives[j]) }
		order := kit.Range(0, len(fields))
		slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(dist(a), dist(b)) })
		neighbors := kit.Transpose([][]float64{fields[order[1]], fields[order[2]]})
		nearest = append(nearest, corr(field, ranks(kit.Map(neighbors, kit.Mean))))
		local, top, both := 0, 0, 0
		for j, p := range places {
			near := p.distance(drives[i]) < 30
			if near {
				local++
			}
			if field[j] > .9 {
				top++
				if near {
					both++
				}
			}
		}
		nearby = append(nearby, float64(both)/float64(top))
		coverage = append(coverage, float64(local)/float64(len(places)))
	}
	fmt.Println("Grid shift, extended color scale, grid size", delta, boolText(extend), len(places))
	fmt.Print("Pairwise median, held min/median/max, local share of top decile, area share")
	for _, x := range []float64{kit.Median(pairs), slices.Min(held), kit.Median(held), slices.Max(held), kit.Median(nearby), kit.Median(coverage)} {
		fmt.Print(" ", rounded(x, 4))
	}
	fmt.Println()
	wins := func(control []float64) int {
		return count(kit.Sub(nearest, control), func(x float64) bool { return x > 0 })
	}
	fmt.Println("Median correlations with means over nine and nearest two, local wins against each baseline", rounded(kit.Median(pooled), 4), rounded(kit.Median(nearest), 4), wins(held), wins(pooled))
}
func boolText(b bool) string {
	if b {
		return "True"
	}
	return "False"
}
func measuredBoard(args []string) {
	kit.Args(args, 2, 2, "prediction measured-board suzuki.pdf plath.pdf")
	for i, digest := range []string{"0b0ecd491b98ca82ac7e2c6d59fd45023a94e39807b4e8b5c97f790bc84d013e", "0506189ee75421f59be9b4bd56ecf9ba714c537e5380d1f814c5f76345ef433b"} {
		check(fmt.Sprintf("%x", sha256.Sum256(kit.Must(os.ReadFile(args[i])))) == digest, args[i])
	}
	dir := kit.Must(os.MkdirTemp("", "measured-board-"))
	defer os.RemoveAll(dir)
	radiation(args[0], dir)
	geometry()
	prefix := filepath.Join(dir, "map")
	kit.Output(nil, "pdfimages", "-f", "119", "-l", "120", args[1], prefix)
	for group, height := range []int{1559, 1277} {
		fmt.Printf("Plath Fig. 6.%d\n", 5+group)
		var images [][]byte
		for i := range 10 {
			images = append(images, pixels(fmt.Sprintf("%s-%03d.ppm", prefix, group*10+i), 878, height, 3))
		}
		spatial(images, marks[group], 0, true)
		spatial(images, marks[group], 2, true)
		spatial(images, marks[group], 0, false)
	}
}
