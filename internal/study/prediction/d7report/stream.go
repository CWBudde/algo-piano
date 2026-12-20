package d7report

import (
	"bufio"
	"cmp"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

type extras struct {
	Data           []byte
	Profile        group
	Windows        []map[string]any
	Coefficients   [7][2]float64
	FinalP, FinalQ [2]float64
}

func stream(folder string, checkLog bool, visit func(row, [][]float64, extras)) {
	if checkLog {
		lines := strings.Split(strings.TrimSpace(string(kit.Must(os.ReadFile(filepath.Join(folder, "log"))))), "\n")
		ref := strings.Split(string(kit.Must(os.ReadFile(filepath.Join(root(), "contact-refit.log.txt")))), "\n")[0]
		require(len(lines) == 4 && lines[0] == ref, "invalid run log")
		var vs []int
		for _, l := range lines[1:] {
			vs = append(vs, int(parse("Velocity", strings.Fields(l)[0])))
		}
		slices.Sort(vs)
		require(slices.Equal(vs, vel), vs)
	}
	f := kit.Must(os.Open(filepath.Join(folder, "runs.jsonl")))
	defer f.Close()
	scan := bufio.NewScanner(f)
	scan.Buffer(nil, 32<<20)
	for scan.Scan() {
		var m map[string]json.RawMessage
		kit.Check(json.Unmarshal(scan.Bytes(), &m))
		var extra extras
		kit.Check(json.Unmarshal(scan.Bytes(), &extra))
		r := row{}
		for k, b := range m {
			switch k {
			case "Data", "Profile", "Windows", "Coefficients", "FinalP", "FinalQ":
				continue
			case "Solver":
				var s string
				kit.Check(json.Unmarshal(b, &s))
				r[k] = parse(k, s)
			default:
				r[k] = parse(k, string(b))
			}
		}
		require(len(extra.Data)%(8*rate) == 0, "waveform size")
		x := kit.Matrix(len(extra.Data)/(8*rate), rate)
		for j, ch := range x {
			for i := range ch {
				ch[i] = math.Float64frombits(binary.LittleEndian.Uint64(extra.Data[8*(j*rate+i):]))
			}
			require(kit.Finite(ch), "waveform")
		}
		extra.Data = nil
		visit(r, x, extra)
	}
	kit.Check(scan.Err())
}

func sortRows(g group, param string) {
	slices.SortFunc(g, func(a, b row) int {
		for _, k := range []string{"Held", "Key", "Velocity", "Solver", param} {
			v := cmp.Compare(a[k], b[k])
			if v != 0 {
				if k == "Solver" {
					return -v
				}
				return v
			}
		}
		return 0
	})
}

func measure(name, folder, iowa string) {
	switch name {
	case "c7":
		measureC7(folder, iowa)
		return
	case "energy":
		measureEnergy(folder)
		return
	case "mobility", "excitation":
		measureMechanics(name, folder)
		return
	}
	archive := kit.ReadObject(filepath.Join(root(), "d7-modes.json")).Object("inputs")
	refs := map[take]row{}
	shapes := map[take][]float64{}
	recorded := map[take]signal{}
	audit := slices.Contains([]string{"complexity", "unison", "pair", "spatial", "spatial-joint", "level"}, name)
	target := map[int]float64{}
	for _, v := range vel {
		var filtered []signal
		for _, k := range keys {
			t := take{k, v}
			x, start, hash := recording(iowa, t, false)
			r, shape, _ := features(x, name != "bridge")
			if archive.Has(t.file()) {
				old := archive.Object(t.file())
				require(hash == old.Text("sha256") && float64(start)/48 == old.Float("start_ms") && math.Abs(r["Level"]-old.Float("d7_over_main_db")) < 1e-6, t)
			}
			refs[t], shapes[t] = r, shape
			if k != 98 {
				recorded[t] = signal{baseband(mono(x), center)}
				if audit && v != 32 {
					y, _, _ := recording(iowa, t, true)
					filtered = append(filtered, signal{baseband(mono(y), center)})
				}
			}
		}
		if audit && v != 32 {
			target[v] = delays(stack(filtered...), 64).residue(3)
		}
	}
	baseline := map[id]float64{}
	traces := map[id]signal{}
	groups := map[id]map[int]signal{}
	reported := map[id]float64{}
	var rows, profiles group
	stream(folder, true, func(r row, x [][]float64, extra extras) {
		require(len(x) == 2, "expected two signals")
		i := index(name, r)
		t := take{i.k, i.v}
		pred, y, peak := features(x[:1], name != "bridge")
		if i.a == 0 {
			baseline[i] = peak
		}
		r["MainChange"] = db(peak / baseline[i.at(0)])
		for f, v := range refs[t] {
			r["Src"+f] = v
		}
		maps.Copy(r, pred)
		r["Shape"] = kit.Norm(kit.Sub(y, shapes[t]))
		if i.k != 98 && i.h == i.v {
			if i.a == 0 {
				require(kit.Peak(x[1]) == 0, i)
			} else {
				traces[i] = signal{baseband(x[0], center), baseband(x[1], center)}
				require(norm(traces[i][1:]) > 0, i)
			}
		}
		if audit && eligible(i) && i.a >= 3 {
			j := i
			j.k = 0
			if groups[j] == nil {
				groups[j] = map[int]signal{}
			}
			groups[j][i.k] = signal{baseband(x[0], center)}
			reported[j] = r["TrainTail3"]
			require(math.Abs(target[i.v]-r["TargetTail3"]) < 1e-9, i)
		}
		for n, p := range extra.Profile {
			p["Held"], p["Index"] = r["Held"], float64(n)
			profiles = append(profiles, p)
		}
		rows = append(rows, r)
	})
	if audit {
		require(len(groups) == 8*(count(name)-3), len(groups))
		err := 0.
		for j, g := range groups {
			var takes []signal
			for _, k := range others {
				require(g[k] != nil, k)
				takes = append(takes, g[k])
			}
			err = max(err, math.Abs(delays(stack(takes...), 64).residue(3)-reported[j]))
		}
		line("training targets", target, "groups", len(groups), "max model difference", err)
		require(err < 1e-9, err)
	}
	sortRows(rows, parameter(name))
	if name == "placement" {
		prev := validate("level", read(root(), "level"))
		var selected group
		seen := map[id]bool{}
		for _, r := range rows {
			i := r.index()
			require(!seen[i], i)
			seen[i] = true
			switch i.a {
			case 0, 6:
				replay(r, prev[i])
			case 7:
				selected = append(selected, r)
			default:
				require(false, i)
			}
		}
		require(len(rows) == 378, len(rows))
		sortRows(profiles, "Index")
		placementData(selected, profiles, prev)
		write(folder, "placement-grid", profiles)
		write(folder, name, selected)
		return
	}
	d := validate(name, rows)
	modes := receiverModes(name, d, traces, recorded)
	checkModes(name, d, modes)
	write(folder, name+"-modes", modes)
	write(folder, name, rows)
}

func receiverModes(name string, d data, traces map[id]signal, recorded map[take]signal) group {
	var modes group
	for _, h := range vel {
		var rec []signal
		for _, k := range others {
			rec = append(rec, recorded[take{k, h}])
		}
		mono := delays(stack(rec...), 64)
		for _, s := range solvers {
			for a := 1; a < count(name); a++ {
				var receiver, total []signal
				for _, k := range others {
					y := traces[id{h, k, h, s, a}]
					receiver = append(receiver, y[1:])
					total = append(total, y[:1])
				}
				y := stack(receiver...)
				space := delays(y, 64)
				model := delays(stack(total...), 64)
				strike := d[id{h, 95, h, s, a}]
				n := int(strike["Wires"])
				if strike["Ratio"] > 0 {
					n *= 2
				}
				z := space.poles(n)
				r := row{"Held": float64(h), "Solver": float64(s), "Order": float64(n), "Residual": space.residue(n), "TotalResidual": model.residue(n), "RecordedMonoResidual": mono.residue(n), parameter(name): strike[parameter(name)]}
				if name != "bridge" {
					r["ExtraResidual"] = model.residue(n + 1)
					r["RecordedExtraResidual"] = mono.residue(n + 1)
				}
				if _, ok := strike["Ratio"]; ok {
					for label, signal := range map[string]delaySpace{"Model": model, "Recording": mono} {
						for _, order := range []int{3, 5, 6} {
							r[fmt.Sprint(label, "Tail", order)] = signal.residue(order)
						}
						r[label+"Sixth"] = signal.values[5] / signal.values[0]
					}
					r["MaxShiftHz"] = kit.Peak(kit.Sub(frequencies(delays(y, 48).poles(n), center), frequencies(z, center)))
				}
				for j, hz := range frequencies(z, center) {
					r[fmt.Sprint("Hz", j+1)] = hz
					r[fmt.Sprint("Decay", j+1)] = -real(z[j])
				}
				modes = append(modes, r)
			}
		}
	}
	return modes
}
