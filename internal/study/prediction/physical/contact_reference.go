package physical

// Frozen parameters of the pre-correction Steinway repeat study. Each
// held velocity used only the other two for the scale and six-key board.
// Replaying these inputs isolates solver changes from training changes.
type contactCalibration struct {
	held, key int
	s         stringFit
	count     int
	cents     float64
	law       felt
	damping   lossShape
	strength  float64
	hammer    hammer3
}

var contactPanel = []contactCalibration{
	{32, 33, stringFit{54.873069708986286, 0.00012589254117941672, 0.5605504568622501, 0.2697311374013054, 1.414213562373095e+09, 0.09}, 1, 0, felt{1, 0.25}, lossShape{109, -0}, 0.25, hammer3{width: 0, steps: 4, mix: 0}},
	{32, 39, stringFit{77.84916788200059, 0.00012589254117941672, 1.6410482211924418, 0, 1e+09, 0.12750000000000003}, 3, 0.35, felt{1, 0.25}, lossShape{62, 0}, 0.25, hammer3{width: 0.024, steps: 4, mix: 0.35}},
	{32, 40, stringFit{82.47832029756061, 0.00012589254117941672, 0.15, 0.16090391168021342, 1.523388834120249e+09, 0.165}, 3, 0.35, felt{0, 0}, lossShape{44, -1.6875}, 0.25, hammer3{width: 0.008, steps: 4, mix: 0}},
	{32, 60, stringFit{262.23074757518884, 0.00031622776601683794, 1.2139493735217801, 0, 2.6382908291861334e+09, 0.115}, 1, 0, felt{-1, 0.25}, lossShape{27, -1.75}, 0.25, hammer3{width: 0.024, steps: 4, mix: 0.35}},
	{32, 70, stringFit{467.2420737434373, 0.0007943282347242814, 1.809370094255286, 0.31668251457613944, 2.9064568737751484e+09, 0.10250000000000002}, 1, 0, felt{0, 0}, lossShape{13, 0}, 1, hammer3{width: 0.008, steps: 4, mix: 0}},
	{32, 88, stringFit{1325.7653283585153, 0.0035481338923357545, 1.025, 0, 1.52792024651175e+09, 0.1275}, 3, 0.85, felt{1, 0.25}, lossShape{5, 1.875}, 2, hammer3{width: 0, steps: 0, mix: 0}},
	{80, 33, stringFit{54.873069708986286, 0.00012589254117941672, 0.4823173793477068, 0.25599290046445716, 1.189207115002721e+09, 0.09}, 1, 0, felt{1, 0.25}, lossShape{109, -0.5}, 0, hammer3{width: 0.008, steps: 4, mix: 0.35}},
	{80, 39, stringFit{77.87165485043417, 0.00012589254117941672, 2.2081779180890084, 0.0030327409421694496, 1.440581632588548e+09, 0.1275}, 1, 0, felt{0, 0.5}, lossShape{62, 0}, 0, hammer3{width: 0.008, steps: 4, mix: 0}},
	{80, 40, stringFit{82.50214441072, 0.00012589254117941672, 0.5997566363192339, 0, 1.4596875817989178e+09, 0.165}, 1, 0, felt{0, 0}, lossShape{58, -1.5}, 0.25, hammer3{width: 0.008, steps: 4, mix: 0}},
	{80, 60, stringFit{262.23074757518884, 0.00031622776601683794, 2.205549663197303, 0, 1.4207430535017514e+09, 0.165}, 1, 0, felt{-1, 0.25}, lossShape{23, -1.125}, 0, hammer3{width: 0, steps: 0, mix: 0}},
	{80, 70, stringFit{467.2420737434373, 0.0007943282347242814, 0.908694508639752, 0.29848108823138503, 2.094961485060803e+09, 0.10250000000000002}, 2, 1.65, felt{0, 0}, lossShape{15, 0}, 2, hammer3{width: 0.008, steps: 4, mix: 0}},
	{80, 88, stringFit{1325.7653283585153, 0.0035481338923357545, 1.525, 0, 1.9578199094635065e+09, 0.1275}, 3, 0.85, felt{0, 0.5}, lossShape{5, 1.125}, 2, hammer3{width: 0, steps: 0, mix: 0}},
	{127, 33, stringFit{54.85722403331945, 0.00012589254117941672, 0.7747393078964651, 0.35733071882048945, 1.4142135656083643e+09, 0.09}, 3, 0.35, felt{1, 0.25}, lossShape{22, 0.1875}, 0, hammer3{width: 0.008, steps: 4, mix: 0.35}},
	{127, 39, stringFit{77.80421342391848, 0.00012589254117941672, 1.9225471921394464, 0, 1.4142220344615598e+09, 0.1275}, 1, 0, felt{0, 0.5}, lossShape{62, 0.1875}, 0, hammer3{width: 0, steps: 0, mix: 0}},
	{127, 40, stringFit{82.45450306408138, 0.00012589254117941672, 0.9938178088393791, 0, 1.4142384569868155e+09, 0.165}, 2, 0.35, felt{0, 0}, lossShape{58, -1.25}, 0, hammer3{width: 0.008, steps: 4, mix: 0}},
	{127, 60, stringFit{262.3064937225591, 0.0002818382931264454, 1.525, 0, 1e+09, 0.165}, 3, 0.35, felt{-1, 0.25}, lossShape{23, -1.375}, 0, hammer3{width: 0, steps: 0, mix: 0}},
	{127, 70, stringFit{467.2420737434373, 0.0007943282347242814, 1.105508410003779, 0.37433308175348173, 1.6762144871660402e+09, 0.09}, 1, 0, felt{1, 0.25}, lossShape{15, 0}, 1, hammer3{width: 0.024, steps: 4, mix: 0.35}},
	{127, 88, stringFit{1325.7653283585153, 0.002818382931264454, 2.8853677227958356, 0.248268951051492, 2.82842712474619e+09, 0.11499999999999999}, 3, 1.65, felt{0, 0}, lossShape{0, 0}, 0, hammer3{width: 0.008, steps: 4, mix: 0}},
}

var contactBoards = map[int]board3{
	127: {low: 240, high: 16000, decay: 0.25, weights: [8]float64{3, 0, 3, 3, 3, 0.75, 0.35, 0}},
	32:  {low: 240, high: 16000, decay: 0.5, weights: [8]float64{3, 0, 3, 1.5, 0.35, 0.35, 0, 0.75}},
	80:  {low: 240, high: 10000, decay: 0.25, weights: [8]float64{3, 0, 3, 1.5, 3, 0.35, 0.35, 0}},
}

func (r contactCalibration) mechanics() keyMechanics {
	return keyMechanics{group: group{s: r.s, count: r.count, cents: r.cents, law: r.law, damping: r.damping}, strength: r.strength, hammer: r.hammer}
}

// ContactAudit repeats the energy sweep and isolated held strikes with
// the same mechanics and recording filter as the original measurements.
func ContactAudit(held int, train []int, energy func(EnergyProbe), strike func(ContactProbe)) {
	for _, r := range contactPanel {
		if r.held != held {
			continue
		}
		m := r.mechanics()
		for j, name := range []string{"modal", "dwg"} {
			p := m.feedbackStrike(held, j == 1, contactCase{name: "native"})
			p.Key, p.Solver = r.key, name
			p.Signal = contactBoards[held].apply(p.Signal)
			strike(p)
		}
		if energy != nil {
			traceEnergy(r.key, m, held, train, energy)
		}
	}
}
