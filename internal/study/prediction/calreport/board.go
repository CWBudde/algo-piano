package calreport

import (
	"slices"

	"github.com/cwbudde/algo-piano/internal/study/kit"
)

const (
	boardSearch   = "Arm Key Held Stream Round Chain Start Exponent Tried Accepted Objective Violation Passes Bounds"
	boardFields   = "Held Stream Round Before After Moved"
	boardSettings = "Arm Key Held Stream Exponent Objective Violation Level32 Level80 Level127 Peak Drop Strings"
	boardScores   = "Arm Key Held Stream Velocity Score Attack Upper Tail Below Around Above SourceBelow SourceLateDB ModelLateDB Speed Samples Residual Error"
	boardBound    = "Key Held Shared SharedAttack Own OwnAttack Wide WideAttack"
	boardLoss     = .01
	boardRounds   = 3
)

var boardKeys = []int{60, 62, 64, 67, 70, 73, 76, 81, 84, 88, 93, 98, 101}
var boardTop = []int{93, 98, 101} // the attack must improve on each
var boardArms = []string{"existing", "base", "old", "new"}

type boardCheck struct {
	setting row
	score   map[int]row
}

func boardLess(a, b row) bool {
	if a["Passes"] != b["Passes"] {
		return a["Passes"] == "1"
	}
	return a.f("Objective")+20*a.f("Violation") < b.f("Objective")+20*b.f("Violation")
}

// boardWinners walks the ledger. Selection only sees training values. Every
// chain keeps its index from the base fit to the last round.
func boardWinners(search rows) map[heightsPoint]row {
	best := map[heightsPoint]row{}
	i := 0
	for stream := range 3 {
		for _, held := range heightsSplits {
			last := map[string][]row{} // by arm and key
			walk := func(arm string, round int) {
				for _, key := range boardKeys {
					kit.Assert(i+3 <= len(search), "board coverage")
					rs := search[i : i+3]
					i += 3
					p := heightsPoint{arm, key, held, stream}
					var win row
					for j, r := range rs {
						kit.Assert(r.heights() == p && r.i("Round") == round && r.i("Chain") == j && r.i("Tried") > 0 && r.f("Violation") >= 0, "board order")
						kit.Assert(r["Passes"] == "0" || r.f("Violation") <= omitTol, "board tolerance")
						if round > 0 {
							from := last["base"+rs[0]["Key"]]
							if round > 1 {
								from = last[arm+rs[0]["Key"]]
							}
							kit.Assert(r["Start"] == from[j]["Start"] && r["Exponent"] == from[j]["Exponent"], "board handover")
							// Only the arm old keeps its field, so only its
							// chains can never get worse.
							kit.Assert(arm == "new" || !boardLess(from[j], r), "board handover")
						}
						if win == nil || boardLess(r, win) {
							win = r
						}
					}
					last[arm+rs[0]["Key"]] = rs
					if round == 0 || round == boardRounds {
						best[p] = win
					}
				}
			}
			walk("base", 0)
			for _, arm := range []string{"old", "new"} {
				for round := range boardRounds {
					walk(arm, round+1)
				}
			}
		}
	}
	kit.Assert(i == len(search), "board coverage")
	return best
}

func board(src string) files {
	f := raw(src, "search fields settings scores bound")
	winners := boardWinners(decode(f["search"], boardSearch))
	data := map[heightsPoint]*boardCheck{}
	var order []heightsPoint
	for _, r := range read(src, "settings", boardSettings) {
		p := r.heights()
		kit.Assert(data[p] == nil && (p.arm == "existing" && p.stream == 0 && slices.Contains(boardKeys, p.key) && slices.Contains(heightsSplits, p.held) || winners[p] != nil), "board setting")
		data[p] = &boardCheck{r, map[int]row{}}
		order = append(order, p)
	}
	kit.Assert(len(order) == 26+3*78, "board settings")
	scores := read(src, "scores", boardScores)
	kit.Assert(len(scores) == 3*len(order), "board strikes")
	for i, r := range scores {
		p, v := order[i/3], dynamics[i%3]
		kit.Assert(r.heights() == p && r.i("Velocity") == v, "board strike")
		kit.Assert(r.f("Residual") >= 0 && r.f("Residual") < 1e-10 && r.f("Error") >= 0 && r.f("Error") < 1e-8 && r.i("Samples") > 0 && r.i("Samples") <= 1152, "board replay")
		kit.Assert(abs(r.f("Below")+r.f("Around")+r.f("Above")-1) < 1e-5 && r.f("Below") >= 0 && r.f("Around") >= 0 && r.f("Above") >= 0 && r.f("SourceBelow") >= 0 && r.f("SourceBelow") <= 1, "board shares")
		data[p].score[v] = r
	}

	heard := func(c *boardCheck, held int, name string) float64 {
		var v samples
		for _, d := range dynamics {
			if d != held {
				v = append(v, c.score[d].f(name))
			}
		}
		return v.mean()
	}
	fails := map[string]int{}
	result := newTable("Arm Key Held Stream Exponent Hammer Strings Violation Peak Drop Passes Trained TrainedAttack Omitted OmittedAttack OmittedH1 OmittedLate")
	for _, p := range order {
		c := data[p]
		level := samples{c.setting.f("Level32"), c.setting.f("Level80"), c.setting.f("Level127")}
		excess, objective := max(0, level.max()-level.min()-2), heard(c, p.held, "Score")
		kit.Assert(abs(excess-c.setting.f("Violation")) < 1e-9 && abs(objective-c.setting.f("Objective")) < 1e-9, "board objective")
		passes := excess <= omitTol && c.setting.f("Peak") <= refitPeak && c.setting.f("Drop") <= refitDrop
		win := row{"Bounds": ""}
		if p.arm != "existing" {
			win = winners[p]
			kit.Assert(win["Exponent"] == c.setting["Exponent"] && abs(win.f("Objective")-objective) < 1e-9 && abs(win.f("Violation")-excess) < 1e-9 && (win["Passes"] == "1") == passes, "board selection")
		}
		fails[p.arm] += flag(!passes)
		r := c.score[p.held]
		result.add(p.arm, p.key, p.held, p.stream, c.setting.f("Exponent"), win["Bounds"], c.setting["Strings"], excess, c.setting.f("Peak"), c.setting.f("Drop"), flag(passes),
			objective, heard(c, p.held, "Attack"), r.f("Score"), r.f("Attack"), r.f("Tail"), r.f("ModelLateDB")-r.f("SourceLateDB"))
	}
	f["result"] = result.bytes()

	// mean pools keys, splits and streams. Zero or negative means all.
	mean := func(name, arm string, trained bool, keys []int, held, stream int) float64 {
		var v samples
		for _, k := range keys {
			for _, h := range heightsSplits {
				for s := range 3 {
					if held > 0 && h != held || stream >= 0 && s != stream {
						continue
					}
					at := s
					if arm == "existing" {
						at = 0
					}
					c := data[heightsPoint{arm, k, h, at}]
					if trained {
						v = append(v, heard(c, h, name))
					} else {
						v = append(v, c.score[h].f(name))
					}
				}
			}
		}
		return v.mean()
	}
	// Key and Held of 0 pool all of them. The first three rows decide.
	table := func(trained bool) []byte {
		t := newTable("Key Held Stream Existing Base Old New ExistingAttack BaseAttack OldAttack NewAttack")
		for _, key := range append([]int{0}, boardKeys...) {
			keys := []int{key}
			if key == 0 {
				keys = boardKeys
			}
			for _, held := range append([]int{0}, heightsSplits...) {
				for s := range 3 {
					var v samples
					for _, name := range []string{"Score", "Attack"} {
						for _, arm := range boardArms {
							v = append(v, mean(name, arm, trained, keys, held, s))
						}
					}
					t.add(key, held, s, v)
				}
			}
		}
		return t.bytes()
	}
	f["predict"], f["train"] = table(false), table(true)

	for i, r := range read(src, "fields", boardFields) {
		kit.Assert(i < 18 && r.i("Stream") == i/6 && r.i("Held") == heightsSplits[i/3%2] && r.i("Round") == i%3+1 && r.f("Before") > 0 && r.f("After") > 0 && r.f("After") <= r.f("Before")+.001 && r.f("Moved") >= 0, "board field")
	}
	for i, r := range read(src, "bound", boardBound) {
		kit.Assert(i < 26 && r.i("Held") == heightsSplits[i/13] && r.i("Key") == boardKeys[i%13], "board bound")
		c := data[heightsPoint{"new", r.i("Key"), r.i("Held"), 0}]
		kit.Assert(abs(r.f("Shared")-heard(c, r.i("Held"), "Score")) < 1e-6 && abs(r.f("SharedAttack")-heard(c, r.i("Held"), "Attack")) < 1e-6 && r.f("Own") <= r.f("Shared")+1e-9 && r.f("Wide") <= r.f("Shared")+1e-9, "board bound")
	}

	verdict := newTable("Test Value0 Value1 Value2 Limit Passes Decision")
	var x, y, diff samples
	for s := range 3 {
		x = append(x, mean("Score", "new", false, boardKeys, 0, s))
		y = append(y, mean("Score", "old", false, boardKeys, 0, s))
		diff = append(diff, x[s]-y[s])
	}
	spread := max(x.max()-x.min(), y.max()-y.min())
	predicts := diff.max() < -spread
	worst, at := -1., 0
	for _, k := range boardKeys {
		if slices.Contains(boardTop, k) {
			continue
		}
		if e := mean("Score", "new", false, []int{k}, 0, -1) - mean("Score", "old", false, []int{k}, 0, -1); e > worst {
			worst, at = e, k
		}
	}
	safe := worst <= boardLoss
	var attack samples
	for _, k := range boardTop {
		attack = append(attack, mean("Attack", "new", false, []int{k}, 0, -1)-mean("Attack", "old", false, []int{k}, 0, -1))
	}
	falls, sound := attack.max() < 0, fails["new"] <= fails["old"]
	decision := "old"
	if predicts && safe && falls && sound {
		decision = "new"
	}
	verdict.add("prediction", diff, -spread, flag(predicts), decision)
	verdict.add("loss", worst, at, "", boardLoss, flag(safe), "")
	verdict.add("attack", attack, 0, flag(falls), "")
	verdict.add("checks", fails["new"], fails["old"], "", "", flag(sound), "")
	f["verdict"] = verdict.bytes()
	return f
}
