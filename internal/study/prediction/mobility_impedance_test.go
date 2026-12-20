package main

import (
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/coupling"
)

// Eliminate the relative sine coordinates of a string in steady state.
// Return resisting force per unit endpoint velocity. Include the M/3
// endpoint inertia and the full moving-coordinate cross mass. There is
// no hammer or additional residual feedback in this linear diagnostic.
func endImpedance(w coupling.Wire, f, extra float64) complex128 {
	omega := 96000 * math.Tan(math.Pi*f/48000)
	hz := w.Partials[0].Hz
	d := complex(w.Mass*(4*hz*hz/(1+w.B)-omega*omega/3), 0)
	for n, p := range w.Partials {
		t := math.Tan(math.Pi * p.Hz / 48000)
		freq := 96000 * t
		a := omega * omega * w.Mass / (math.Pi * float64(n+1))
		d -= complex(a*a, 0) / complex(.5*w.Mass*(freq*freq-omega*omega), w.Mass*(p.Loss+extra)*(1+t*t)*omega)
	}
	return d / complex(0, omega)
}

// Add one shunt at a time to the full reciprocal mobility matrix.
func loadPorts(y, z []complex128) []complex128 {
	n := len(z)
	out := slices.Clone(y)
	col := make([]complex128, n)
	for k, a := range z {
		copy(col, out[k*n:k*n+n])
		c := a / (1 + a*col[k])
		for i, p := range col {
			for j, q := range col[:i+1] {
				out[i*n+j] -= c * p * q
				out[j*n+i] = out[i*n+j]
			}
		}
	}
	return out
}

func TestImpedance(t *testing.T) {
	b := pilotBoard(10.24)
	keys := []int{33, 62, 81}
	for _, f := range []float64{60, 262, 440, 2100, 8000} {
		var y, z []complex128
		for i, k := range keys {
			for _, l := range keys {
				y = append(y, b.response(k, l, f))
			}
			w := coupling.Wire{Mass: .003, B: .001, Partials: []coupling.Partial{{Hz: float64(110 * (i + 1)), Loss: 2}, {Hz: float64(221 * (i + 1)), Loss: 4}}}
			z = append(z, endImpedance(w, f, 120))
		}
		x := loadPorts(y, z)
		for i := range keys {
			if !(real(z[i]) > 0 && real(x[i*3+i]) > 0) {
				t.Fatal("nonpositive admittance")
			}
			for j := range keys {
				delta := x[i*3+j] - y[i*3+j]
				for k, a := range z {
					delta += y[i*3+k] * a * x[k*3+j]
				}
				if !(cmplx.Abs(delta) < 1e-14) {
					t.Fatal("load residual", delta)
				}
			}
		}
	}
}

func portMeans(b mobilityBoard, keys []calibration, f float64) [9]float64 {
	var out [9]float64
	n := len(keys)
	y := make([]complex128, n*n)
	for m, r := range b.Modes {
		a := math.Tan(math.Pi * r.Hz / 48000)
		w := 96000 * math.Tan(math.Pi*f/48000)
		freq := 96000 * a
		gain := complex(0, w/r.Mass) / complex(freq*freq-w*w, 2*r.Loss*w*(1+a*a))
		for i, k := range keys {
			u := b.Shapes[k.Key][m]
			for j, v := range keys[:i+1] {
				y[i*n+j] += complex(u*b.Shapes[v.Key][m], 0) * gain
				y[j*n+i] = y[i*n+j]
			}
		}
	}
	for j, extra := range []float64{-1, 0, 120} {
		x := y
		if extra >= 0 {
			z := make([]complex128, n)
			for i, k := range keys {
				wires := coupling.Wires(k, nil)
				for _, wire := range wires {
					wire.Mass = coupling.ScaleMass(k.Key) / float64(len(wires))
					z[i] += endImpedance(wire, f, extra)
				}
			}
			x = loadPorts(y, z)
		}
		for i := range n {
			u := x[i*n+i]
			if !(real(u) > 0) {
				panic("negative conductance")
			}
			out[3*j] += cmplx.Abs(u) / float64(n)
			out[3*j+1] += real(u) / float64(n)
			out[3*j+2] += math.Log(cmplx.Abs(u)) / float64(n)
		}
	}
	return out
}

func TestMobilityImpedance(t *testing.T) {
	dir, _, _ := fieldInput(t)
	seed := loadField(dir, "loop-07-strike")
	inferred := inverseBoard(t, dir, seed)
	var out strings.Builder
	fmt.Fprintln(&out, "Body,Held,Band,Load,Magnitude,Conductance,Geometric")
	for _, b := range []mobilityBoard{pilotBoard(40.96), mobilityPlates[0].board(), mobilityPlates[8].board(), inferred} {
		for _, held := range grandGrid {
			body := b
			if b.Split != nil {
				body = b.Split[held]
			}
			var keys []calibration
			for _, k := range seed.Keys {
				if k.Held == held {
					keys = append(keys, k)
				}
			}
			if len(keys) != 24 {
				t.Fatal("missing keys")
			}
			rows := make([][9]float64, 4500)
			kit.Parallel(len(rows), runtime.GOMAXPROCS(0), func(i int) {
				rows[i] = portMeans(body, keys, .5+float64(i))
			})
			for _, center := range []int{0, 100, 200, 400, 800, 1000, 1200, 1600, 2000, 3000, 4000} {
				lo, hi := 50., 1000.
				if center != 0 {
					lo, hi = float64(center)*math.Exp2(-1./6), float64(center)*math.Exp2(1./6)
				}
				var mean [9]float64
				var count float64
				for i, row := range rows {
					f := float64(i) + .5
					if f < lo || f >= hi {
						continue
					}
					for j, a := range row {
						mean[j] += a
					}
					count++
				}
				for j, kind := range []string{"none", "free", "muted"} {
					fmt.Fprintf(&out, "%s,%d,%d,%s,%.10g,%.10g,%.10g\n", b.Name, held, center, kind, 1000*mean[3*j]/count, 1000*mean[3*j+1]/count, 1000*math.Exp(mean[3*j+2]/count))
				}
			}
		}
	}
	kit.Check(os.WriteFile(filepath.Join(dir, "admittance.csv"), []byte(out.String()), 0600))
}
