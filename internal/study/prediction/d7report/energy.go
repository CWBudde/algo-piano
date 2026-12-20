package d7report

import (
	"maps"
	"math"
	"math/cmplx"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

var times = []int{5, 20, 100, 200, 400, 800, 1000}

func cross(a, b complex128) float64 { return real(a * cmplx.Conj(b)) }

func transform(x [][]float64) signal {
	var out signal
	for _, ch := range x {
		out = append(out, kit.RFFT(ch, rate))
	}
	return out
}

// Effort and flow are conjugate port variables. Cross-power remains signed.

func spectralWork(x [][]float64, main float64) row {
	r := row{}
	f := transform(x)
	for axis, label := range []string{"BandPrimary", "BandSecondary"} {
		y := f[axis*4:]
		for j, e := range y[0] {
			w := 2. / rate
			if j == 0 || j == rate/2 {
				w /= 2
			}
			drive, exchange, wires := w*power(e), w*cross(e, y[1][j]), w*(power(y[3][j])-power(y[2][j]))
			r["Drive"] += drive
			r["NetWork"] += exchange
			r["NetWire"] += wires
			if math.Abs(float64(j)-main) <= 50 {
				r["MainDrive"] += drive
			}
			if j >= 2351 && j < 2400 {
				r["BandDrive"] += drive
				r["BandWork"] += exchange
				r["BandWire"] += wires
				r[label] += exchange
			}
		}
	}
	return r
}

func radiation(raw [][]float64, ratio float64) row {
	n := (len(raw) - 1) / 2
	total := opening(raw[0])
	main := 0.
	for _, x := range total[12000:34000] {
		main = max(main, cmplx.Abs(x))
	}
	var wires signal
	for _, ch := range raw[1:] {
		wires = append(wires, opening(ch)[23510:23991])
	}
	r := row{}
	for j, t := range total[23510:23991] {
		var sum, axes [2]complex128
		ideal := 0.
		for a, w := range []float64{1, ratio} {
			w /= math.Hypot(1, ratio)
			for _, wire := range wires[a*n : (a+1)*n] {
				sum[a] += wire[j]
				ideal += math.Abs(w) * cmplx.Abs(wire[j])
			}
			axes[a] = sum[a] * scale(w)
		}
		recv := axes[0] + axes[1]
		rest := cmplx.Abs(t - recv)
		p, s := cmplx.Abs(axes[0]), cmplx.Abs(axes[1])
		for k, v := range (row{"Dry": cmplx.Abs(t), "Receiver": cmplx.Abs(recv), "Rest": rest, "WireBound": ideal, "AxisBound": p + s, "Primary": p, "Secondary": s, "PanelBound": cmplx.Abs(recv) + rest, "Aligned": ideal + rest, "ProjectionBound": math.Hypot(cmplx.Abs(sum[0]), cmplx.Abs(sum[1])) + rest}) {
			r[k] = max(r[k], v)
		}
	}
	for k, v := range r {
		r[k] = kit.DB20(v / main)
	}
	return r
}

func identity(r row) row {
	return row{"Held": r["Held"], "Key": r["Key"], "Velocity": r["Velocity"], "Solver": r["Solver"]}
}

func controls() data {
	d := data{}
	for _, r := range read(root(), "unison") {
		if r["Stage"] == 5 && r["Key"] != 98 {
			d[r.index().at(0)] = r
		}
	}
	return d
}

func measureEnergy(folder string) {
	refs := controls()
	var rows, windows group
	stream(folder, true, func(r row, x [][]float64, e extras) {
		n := int(r["Wires"])
		require(len(x) == 11+2*n, n)
		for _, win := range e.Windows {
			w := identity(r)
			for k, v := range win {
				if p, ok := v.(map[string]any); ok {
					for f, x := range p {
						w[k+f] = x.(float64)
					}
				} else {
					w[k] = v.(float64)
				}
			}
			windows = append(windows, w)
		}
		zero(r, "HammerKg UnisonKg TrainCost StringLoss ShapeCost")
		maps.Copy(r, radiation(x[2:3+2*n], r["RadiationRatio"]))
		f, _, _ := features(x[:1], true)
		maps.Copy(r, f)
		maps.Copy(r, spectralWork(x[len(x)-8:], r["MainHz"]))
		ref := refs[r.index().at(0)]
		r["SrcLevel"], r["SrcDecay"] = ref["SrcLevel"], ref["SrcDecay"]
		rows = append(rows, r)
	})
	validateEnergy(rows, windows)
	sortRows(rows, "Stage")
	sortRows(windows, "MS")
	write(folder, "energy", rows)
	write(folder, "energy-windows", windows)
}

func validateEnergy(rows, windows group) (data, data) {
	refs := controls()
	d, w := data{}, data{}
	for _, r := range rows {
		i := r.index().at(0)
		require(d[i] == nil && refs[i] != nil, i)
		d[i] = r
		for f, x := range r {
			if y, ok := refs[i][f]; ok {
				require(math.Abs(x-y) < 1e-12*max(1, math.Abs(x)), i, f, x, y)
			}
		}
		require(min(r["MainDrive"], r["BandDrive"], r["NetWork"], r["BandWork"], r["PeakJ"], r["PeakMS"]) > 0 && r["Drive"] >= max(r["MainDrive"], r["BandDrive"]) && r["PeakMS"] <= 1000, i)
		require(math.Abs(r["BandWork"]-r["BandPrimary"]-r["BandSecondary"]) < 1e-12 && r["WireBound"]+1e-9 >= r["AxisBound"] && r["AxisBound"] >= r["Receiver"]-1e-9 && min(r["Aligned"], r["ProjectionBound"])+1e-9 >= r["PanelBound"] && r["PanelBound"] >= r["Dry"]-1e-9, i)
	}
	require(len(d) == 108 && len(windows) == 756, len(d), len(windows))
	for _, x := range windows {
		i := x.index().at(0)
		ms := int(x["MS"])
		j := i.at(ms)
		require(w[j] == nil && d[i] != nil && slices.Contains(times, ms), j)
		w[j] = x
		residual := x["CommonLost"] + x["CommonStored"]
		for _, p := range []string{"Active", "D7", "Other"} {
			work := x[p+"In"] - x[p+"Back"]
			residual += work
			if p == "Active" {
				work += x["Hammer"]
			}
			require(math.Abs(work-x[p+"LocalLoss"]-x[p+"WireLoss"]-x[p+"Stored"]) < 1e-10, j, p)
		}
		require(math.Abs(residual) < 1e-10 && x["D7Stored"] <= d[i]["PeakJ"]+1e-12, j)
	}
	for i, r := range d {
		x := w[i.at(1000)]
		local := r["ReceiverEnergy"] - r["NetWire"]
		require(math.Abs(x["Hammer"]-r["Work"]) < 1e-12 && math.Abs(x["D7In"]-x["D7Back"]-r["NetWork"]) < 1e-12 && within(local, -1e-15, x["D7Stored"]+1e-15) && math.Abs(x["D7LocalLoss"]+local+r["NetWire"]-r["NetWork"]) < 1e-12 && math.Abs(x["CommonLost"]-r["Dissipated"]) < 1e-12, i)
	}
	return d, w
}

func (g group) level(f string) float64 { return g.avg(func(r row) float64 { return db(r.work(f)) }) }

func energyReport(rows, windows group) {
	d, w := validateEnergy(rows, windows)
	line("Predictions, checkpoints", len(d), len(w))
	line("relative common response, ff vs mf fit, dB")
	for _, hz := range []float64{2351, 2375, 2399} {
		gain := func(h int) float64 {
			r := d[id{h, 95, 127, 0, 0}]
			return cmplx.Abs(osc(r, "").response(hz)) / r["Mass"]
		}
		line(hz, kit.DB20(gain(127)/gain(80)))
	}
	line("held, played, mean dB relative to hammer work (net, D7 band, wire band, drive), D7 peak level, reference, decay and reference")
	for _, h := range vel {
		for _, v := range vel {
			g := d.rows(h, v, 0, others, solvers)
			line(h, v, rounded(4, g.level("NetWork"), g.level("BandWork"), g.level("BandWire"), g.level("BandDrive")), rounded(4, g.means("Level SrcLevel Decay SrcDecay")...))
		}
	}
	for _, h := range vel {
		g := d.rows(h, h, 0, others, solvers)
		line("held", h, "percent of work (shared loss, net, wire, peak, band, band wire, band damper)")
		var vals []float64
		for _, f := range strings.Fields("Dissipated NetWork NetWire PeakJ BandWork BandWire") {
			vals = append(vals, 100*g.frac(f))
		}
		line(rounded(7, append(vals, 100*g.avg(func(r row) float64 { return r.work("Dissipated") * r["BandDrive"] / r["Drive"] }))...))
		line("percent of shared damping near main and D7", 100*g.avg(func(r row) float64 { return r["MainDrive"] / r["Drive"] }), 100*g.avg(func(r row) float64 { return r["BandDrive"] / r["Drive"] }))
		line("mean percent of band work into wires", 100*g.avg(func(r row) float64 { return r["BandWire"] / r["BandWork"] }))
		line("receiver time of peak storage ms", g.mean("PeakMS"))
		line("ms, percent work (active out, common loss, D7 incoming, back, local, wire, storage)")
		for _, ms := range times {
			var values []float64
			for _, f := range strings.Fields("ActiveBack CommonLost D7In D7Back D7LocalLoss D7WireLoss D7Stored") {
				values = append(values, 100*g.avg(func(r row) float64 {
					x := w[r.index().at(ms)]
					value := x[f]
					if f == "ActiveBack" {
						value -= x["ActiveIn"]
					}
					return value / r["Work"]
				}))
			}
			line(ms, rounded(7, values...))
		}
		line("mean dB (wire bound, axis bound, receiver, other, panel bound, dry, final, source, aligned, unit projection bound)")
		line(rounded(4, g.means("WireBound AxisBound Receiver Rest PanelBound Dry Level SrcLevel Aligned ProjectionBound")...))
		line("group, net and band work in dB, level, source, phase headroom, board effect, decay and source")
		show := func(label string, g group) {
			line(label, rounded(3, g.level("NetWork"), g.level("BandWork"), g.mean("Level"), g.mean("SrcLevel"), g.mean("Aligned")-g.mean("Dry"), g.mean("Level")-g.mean("Dry"), g.mean("Decay"), g.mean("SrcDecay")))
		}
		for s, label := range solverName {
			show(label, d.rows(h, h, 0, others, one(s)))
		}
		for _, k := range others {
			show(names[k-95], d.rows(h, h, 0, one(k), solvers))
		}
	}
}
