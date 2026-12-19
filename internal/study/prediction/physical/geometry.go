package physical

// GeometryProbe is a post-fit sensitivity measurement. Each change is
// specified before scoring and applies to all three dynamics in both
// solvers. The diagnostic never selects parameters on a held strike.
type GeometryProbe struct {
	ContactProbe
	StringMass, Stiffness, Position, Stretch, Base, Slope, Cents, Strength, Train float64
}

func geometryChanges(m keyMechanics, visit func(string, keyMechanics)) {
	visit("joint", m)
	for _, sign := range []int{-1, 1} {
		scale := 1 + .25*float64(sign)
		factor, suffix, width := .5, "-", 0.
		if sign > 0 {
			factor, suffix, width = 2, "+", .024
		}
		t := m
		t.hammer.massKg = scale * m.hammer.massAt(m.s.hz)
		visit("hammer"+suffix, t)
		t = m
		t.stringMassKg = scale * m.wireGroupMass()
		visit("string"+suffix, t)
		t = m
		t.s.stiffness *= factor
		visit("felt"+suffix, t)
		t = m
		t.s.position += .025 * float64(sign)
		visit("position"+suffix, t)
		t = m
		t.hammer.width = width
		visit("width"+suffix, t)
		t = m
		t.s.b *= factor
		visit("stretch"+suffix, t)
	}
}

func traceGeometry(k fittedKey, b board3, target int, observe func(GeometryProbe)) {
	geometryChanges(k.mechanics(), func(name string, m keyMechanics) {
		var train float64
		for i, v := range k.Vel {
			for _, signal := range m.predictWith(v, b.apply).Audio {
				loss, _ := k.Loss(i, signal)
				train += loss
			}
		}
		train /= float64(2 * len(k.Vel))
		for j, solver := range []string{"modal", "dwg"} {
			p := m.feedbackStrike(target, j == 1, contactCase{name: "native"})
			p.Key, p.Stage, p.Solver = k.Key, name, solver
			p.Signal = b.apply(p.Signal)
			observe(m.geometryProbe(p, train))
		}
	})
}

func (m keyMechanics) geometryProbe(p ContactProbe, train float64) GeometryProbe {
	return GeometryProbe{p, m.wireGroupMass(), m.s.stiffness, m.s.position, m.s.b, m.s.loss, m.s.slope, m.cents, m.strength, train}
}
