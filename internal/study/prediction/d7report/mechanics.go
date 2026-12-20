package d7report

import (
	"fmt"
	"math"
	"math/cmplx"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type oscillator struct{ t, d float64 }

func warp(f float64) float64 { return 2 * math.Tan(math.Pi*f/rate) }

func osc(r row, suffix string) oscillator {
	t := warp(r["Frequency"+suffix])
	return oscillator{t, t / r["Q"+suffix]}
}

func (o oscillator) response(f float64) complex128 {
	s := warp(f)
	return 1 / complex(o.d, s-o.t*o.t/s)
}

// Nonperiodic strikes leave a boundary term in both state equations.

func (o oscillator) velocity(f float64, drive complex128, p, q float64) complex128 {
	s := complex(0, warp(f))
	return o.response(f) * (drive - (1+s/2)*(scale(p)-scale(o.t*q)/s))
}

type coeffs [7][2]float64

func coeffKey(a, j int) string { return fmt.Sprintf("C%d_%d", 95+a, 1+j) }

func coefficients(r row) (c coeffs) {
	for a := range c {
		for j := range 2 {
			c[a][j] = r.field(coeffKey(a, j))
		}
	}
	return c
}

func (c coeffs) transfer(ref row, f float64, a, b int) complex128 {
	return osc(ref, "").response(f)*scale(c[a][0]*c[b][0]) + osc(ref, "2").response(f)*scale(c[a][1]*c[b][1])
}

func mobility(r, ref row, x [][]float64, e extras) row {
	require(len(x) == 12, "mobility channels")
	out := identity(r)
	out["Stage"] = r["Stage"]
	a := int(r["Key"]) - 95
	c := coeffs(e.Coefficients)
	for i := range c {
		for j := range 2 {
			out[coeffKey(i, j)] = c[i][j]
		}
	}
	o := [2]oscillator{osc(ref, ""), osc(ref, "2")}
	fft := transform(x[2:])
	effort, mid := fft[7], fft[8:]
	var residual, energy, effortErr, effortPower, mainLoss, drive, work, flow, direct, separate, other, total float64
	for j, m := range o {
		loss := ref["Loss2"]
		if j == 0 {
			loss = ref["Dissipated"] - loss
		}
		require(math.Abs(2*m.d*kit.Energy(x[10+j])/loss-1) < 1e-10, j)
	}
	for i, z := range effort {
		f := float64(i)
		effortErr += power(mid[0][i]*scale(c[3][0]) + mid[1][i]*scale(c[3][1]) - z)
		effortPower += power(z)
		if i == 0 || i == rate/2 {
			continue
		}
		var sum, source, receiver complex128
		var bound float64
		for j, m := range o {
			var u complex128
			for k := range c {
				u += fft[k][i] * scale(c[k][j])
			}
			residual += power(m.velocity(f, u, e.FinalP[j], e.FinalQ[j]) - mid[j][i])
			energy += power(mid[j][i])
			if math.Abs(f-ref["MainHz"]) <= 50 {
				mainLoss += 4 * m.d * power(mid[j][i]) / rate
			}
			if i >= 2351 && i < 2400 {
				y := m.response(f) * scale(c[3][j])
				sum += y * u
				source += y * scale(c[a][j]) * fft[a][i]
				receiver += y * scale(c[3][j]) * fft[3][i]
				bound += cmplx.Abs(y * scale(c[a][j]) * fft[a][i])
			}
		}
		if i >= 2351 && i < 2400 {
			drive += 2 * power(z) / rate
			work -= 4 * cross(z, fft[3][i]) / rate
			flow += 2 * power(fft[a][i]) / rate
			direct += 2 * power(source) / rate
			separate += 2 * sq(bound) / rate
			other += 2 * power(sum-receiver) / rate
			total += 2 * power(sum) / rate
		}
	}
	require(effortErr < 1e-20*effortPower, "effort")
	diag := c.transfer(ref, ref["MainHz"], a, a)
	hammer := r["Work"]
	out["ModeResidual"] = math.Sqrt(residual / energy)
	out["DriveResidual"] = math.Abs(drive/ref["BandDrive"] - 1)
	out["WorkResidual"] = math.Abs(work/ref["BandWork"] - 1)
	out["MainReal"], out["MainImag"], out["MainLoss"] = real(diag), imag(diag), mainLoss/hammer
	out["FlowDB"], out["GainDB"], out["InterferenceDB"] = db(flow/hammer), db(direct/flow), db(direct/separate)
	out["NeighborsDB"], out["ReceiverDB"], out["EndpointDB"] = db(other/direct), db(total/other), db(drive/total)
	out["DriveDB"], out["WorkDB"] = db(drive/hammer), db(work/hammer)
	return out
}

func excitation(r, ref row, x [][]float64) row {
	require(len(x) == 10, "excitation channels")
	out := identity(r)
	for _, f := range strings.Fields("Stage ActiveWires LaunchWork FirstWork AllReturnWork MaxSpeedError Work") {
		out[f] = r.field(f)
	}
	for j, ch := range x[2:5] {
		require(slices.Min(ch) >= 0 && (j < int(r["ActiveWires"]) || slices.Max(ch) == 0), j)
	}
	force := kit.Added(x[2:5]...)
	last := -2
	for i, y := range force {
		if y > 0 {
			if i != last+1 {
				out["Episodes"]++
			}
			last = i
			out["LoadedMS"]++
		}
	}
	out["LoadedMS"] /= 48
	out["LastMS"] = float64(last+1) / 48
	out["PeakN"] = slices.Max(force)
	out["Impulse"] = kit.Sum(force) / rate
	fft := transform(append([][]float64{force}, x[5:]...))
	level := func(z []complex128) float64 { return db(2 * real(dot(z, z)) / rate / r["Work"]) }
	for j, f := range strings.Fields("ForceDB LaunchDB ReflectedDB ReturnDB AllReturnDB FlowDB") {
		out[f] = level(fft[j][2351:2400])
	}
	var mid []complex128
	for j := 2351; j < 2400; j++ {
		mid = append(mid, (fft[1][j]+fft[2][j])/2)
	}
	out["FirstMidDB"] = level(mid)
	k := kit.Round(ref["StringHz"])
	out["MainDB"] = level(fft[0][k-24 : k+25])
	out["ShapeDB"] = out["ForceDB"] - db(2*rate*49*sq(out["Impulse"])/r["Work"])
	out["RatioDB"], out["SourceDB"] = ref["Level"], ref["SrcLevel"]
	return out
}

func measureMechanics(name, folder string) {
	refs := validate("level", read(root(), "level"))
	var rows group
	stream(folder, true, func(r row, x [][]float64, e extras) {
		ref := refs[r.index()]
		same(r, ref, "Work ReceiverEnergy BandDrive BandWork Loss2 Dissipated FinalStorage Stored WireLoss BridgeLoss Mono Power")
		if name == "mobility" {
			rows = append(rows, mobility(r, ref, x, e))
		} else {
			same(r, ref, "Input Rebound")
			rows = append(rows, excitation(r, ref, x))
		}
	})
	sortRows(rows, "Stage")
	mechanicsData(name, rows, refs)
	write(folder, name, rows)
}

func mechanicsData(name string, rows group, refs data) data {
	d, mob := data{}, data{}
	start := 3
	if name == "excitation" {
		start = 6
		for _, r := range read(root(), "mobility") {
			mob[r.index()] = r
		}
	}
	for _, r := range rows {
		i := r.index()
		ref := refs[i]
		require(d[i] == nil && ref != nil, i)
		d[i] = r
		if name == "excitation" {
			same(r, ref, "Work")
			require(r["Work"] > 0 && r["MaxSpeedError"] >= 0 && r["MaxSpeedError"] < 1e-10 && math.Abs(r["LaunchWork"]+r["AllReturnWork"]-r["Work"]) < 1e-12, i)
			require(within(r["ActiveWires"], 1, 3) && r["PeakN"] > 0 && r["LoadedMS"] > 0 && r["LoadedMS"] <= r["LastMS"] && r["LastMS"] < 1000 && r["Episodes"] >= 1, i)
			impulse := math.Sqrt(2*ref["HammerKg"]) * (math.Sqrt(ref["Input"]) + math.Sqrt(ref["Rebound"]))
			require(math.Abs(impulse-r["Impulse"]) < 1e-12 && math.Abs(r["ForceDB"]-r["ShapeDB"]-db(2*rate*49*sq(impulse)/r["Work"])) < 1e-9 && r["ShapeDB"] <= 0, i)
			require(math.Abs(r["FlowDB"]-mob[i]["FlowDB"]) < 1e-10 && r["RatioDB"] == ref["Level"] && r["SourceDB"] == ref["SrcLevel"], i)
			continue
		}
		require(r["MainLoss"] > 0 && r["MainLoss"] <= ref.work("Dissipated")+1e-12, i)
		c := coefficients(r)
		a := i.k - 95
		require(cmplx.Abs(c.transfer(ref, ref["MainHz"], a, a)-complex(r["MainReal"], r["MainImag"])) < 1e-12, i)
		lo, hi := math.Inf(1), math.Inf(-1)
		for f := 2351.; f < 2400; f++ {
			g := db(power(c.transfer(ref, f, 3, a)))
			lo = min(lo, g)
			hi = max(hi, g)
		}
		require(within(r["GainDB"], lo-1e-10, hi+1e-10) && r["MainReal"] > 0 && r["InterferenceDB"] <= 1e-10 && r["ModeResidual"] >= 0 && r["ModeResidual"] < 1e-10, i)
		for _, f := range []string{"Drive", "Work"} {
			require(r[f+"Residual"] >= 0 && r[f+"Residual"] < 1e-9 && math.Abs(r[f+"DB"]-db(ref.work("Band"+f))) < 1e-8, i, f)
		}
		require(math.Abs(kit.Sum(r.values("FlowDB GainDB NeighborsDB ReceiverDB EndpointDB"))-r["DriveDB"]) < 1e-9, i)
	}
	require(len(d) == 72*(7-start), len(d))
	for _, h := range vel {
		for _, v := range loud {
			for a := start; a <= 6; a++ {
				for _, s := range solvers {
					for _, r := range d.rows(h, v, a, others, one(s)) {
						if name == "mobility" {
							require(coefficients(r) == coefficients(d[id{h, 95, 80, s, a}]), h, v, a, s)
						}
					}
				}
			}
		}
	}
	return d
}

func mechanicsReport(name string, rows group) {
	refs := validate("level", read(root(), "level"))
	d := mechanicsData(name, rows, refs)
	if name == "excitation" {
		excitationReport(d)
		return
	}
	line(len(rows), "strikes, maximum relative errors in mode velocities, drive and net work")
	var m [3]float64
	least := 0.
	for _, r := range rows {
		for j, f := range []string{"ModeResidual", "DriveResidual", "WorkResidual"} {
			m[j] = max(m[j], r[f])
		}
		least = min(least, r["InterferenceDB"])
	}
	line(m[0], m[1], m[2])
	line("largest two-mode cancellation in dB", least)
	samples := []float64{1850, 2100, 2200, 2351, 2375, 2399, 2425, 2612.5, 2925, 2987.5}
	line("holdout, fixed fit mean cross response dB at", samples)
	curve := func(h int, f float64) []float64 {
		var vals []float64
		for _, s := range solvers {
			i := id{h, 95, 80, s, 6}
			c := coefficients(d[i])
			for _, k := range others {
				vals = append(vals, db(power(c.transfer(refs[i], f, 3, k-95))))
			}
		}
		return vals
	}
	for _, h := range vel {
		line(h, rounded(3, kit.Map(samples, func(f float64) float64 { return kit.Mean(curve(h, f)) })...))
	}
	var diff []float64
	for f := 2351.; f <= 2399; f += .5 {
		diff = append(diff, kit.Sub(curve(127, f), curve(80, f))...)
	}
	line("ff minus mf holdout cross response range within D7, dB", slices.Min(diff), slices.Max(diff))
	line("holdout, velocity, fixed fit, source and model D7 ratios, main change, D7 over isolated main (dB)")
	for _, h := range vel {
		for _, v := range loud {
			g := refs.rows(h, v, 6, others, solvers)
			line(h, v, rounded(5, g.mean("SrcLevel"), g.mean("Level"), g.mean("MainChange"), g.avg(row.fixed)))
		}
	}
	line("held velocity fit | source flow, gain, mode interference, neighbors, receiver, endpoint, drive, work dB | bridge and main loss %, main decay error, D7 level error")
	for _, h := range vel {
		for _, v := range loud {
			for a := 3; a <= 6; a++ {
				g, b := d.rows(h, v, a, others, solvers), refs.rows(h, v, a, others, solvers)
				line(h, v, stages["level"][a], rounded(4, g.means("FlowDB GainDB InterferenceDB NeighborsDB ReceiverDB EndpointDB DriveDB WorkDB")...), rounded(4, 100*b.frac("Dissipated"), 100*g.mean("MainLoss"), b.mae("MainDecay"), b.mae("Level")))
			}
		}
	}
	line("held key fit | real and imaginary self response x1000, bridge and main loss %, decay bias, peak change, D7 level bias, flow, gain, work")
	for _, h := range loud {
		for _, k := range others {
			for _, a := range []int{5, 6} {
				g, b := d.rows(h, h, a, one(k), solvers), refs.rows(h, h, a, one(k), solvers)
				line(h, names[k-95], stages["level"][a], rounded(5, 1000*g.mean("MainReal"), 1000*g.mean("MainImag"), 100*b.frac("Dissipated"), 100*g.mean("MainLoss"), b.mean("MainDecay")-b.mean("SrcMainDecay"), b.mean("MainChange"), b.mean("Level")-b.mean("SrcLevel"), g.mean("FlowDB"), g.mean("GainDB"), g.mean("WorkDB")))
			}
		}
	}
}

func excitationReport(d data) {
	fields := "ShapeDB ForceDB MainDB LaunchDB ReflectedDB ReturnDB AllReturnDB FirstMidDB FlowDB RatioDB SourceDB LoadedMS"
	line("mf to ff", fields)
	for _, h := range vel {
		show := func(k, s string, ks, ss []int) {
			line(h, k, s, rounded(4, kit.Sub(d.rows(h, 127, 6, ks, ss).means(fields), d.rows(h, 80, 6, ks, ss).means(fields))...))
		}
		show("all", "both", others, solvers)
		for s, name := range solverName {
			show("all", name, others, one(s))
		}
		for _, k := range others {
			show(names[k-95], "both", one(k), solvers)
		}
	}
	for _, f := range strings.Fields("LaunchDB ReflectedDB ReturnDB FirstMidDB FlowDB") {
		var errors []float64
		for i, r := range d {
			if i.v == 127 {
				i.v = 80
				b := d[i]
				errors = append(errors, math.Abs((r[f]-b[f])-(r["ForceDB"]-b["ForceDB"])))
			}
		}
		line(f, "mean / max absolute difference from force change (dB)", kit.Mean(errors), slices.Max(errors))
	}
	for _, h := range vel {
		var changes group
		for _, r := range d.rows(h, 127, 6, others, solvers) {
			i := r.index()
			i.v = 80
			b := d[i]
			contrast := r["ForceDB"] - b["ForceDB"] - r["MainDB"] + b["MainDB"]
			ratio := r["RatioDB"] - b["RatioDB"]
			changes = append(changes, row{"work": db(r["Work"] / b["Work"]), "impulse": db(sq(r["Impulse"] / b["Impulse"])), "contrast": contrast, "ratio": ratio, "error": math.Abs(contrast - ratio)})
		}
		line(h, "work, squared impulse, force contrast, acoustic ratio, mean absolute disagreement", rounded(5, changes.means("work impulse contrast ratio")...), changes.mean("error"))
	}
	var speed, work float64
	for _, r := range d {
		speed = max(speed, r["MaxSpeedError"])
		work = max(work, math.Abs(r["LaunchWork"]+r["AllReturnWork"]-r["Work"]))
	}
	line("max speed and work residuals", speed, work)
}
