package main

import (
	"testing"
)

// All feedback remains identical in this intervention. Only the
// observation changes from the tension/slope proxy to the force acting
// at the endpoint in the actual discrete mechanical solve.
func (b mobilityBoard) portBoard() mobilityBoard {
	if b.Split != nil {
		group := map[int]mobilityBoard{}
		for v, c := range b.Split {
			group[v] = c.portBoard()
		}
		b.Split = group
	}
	b.Port = true
	b.Name = "port-" + b.Name
	return b
}

func TestMobilityPort(t *testing.T) {
	dir, d, _ := fieldInput(t)
	plate := mobilityPlates[0].board()
	for _, b := range []mobilityBoard{pilotBoard(0), plate, gaugeBoard(plate)} {
		t.Run(b.Name, func(t *testing.T) {
			r := b.trained(t, dir, d, longSchedule())
			c := b.portBoard()
			c.panel(t, dir, c.Name+"-00", d, r, 120, true)
		})
	}
}

func TestMobilityRefine(t *testing.T) {
	dir, d, _ := fieldInput(t)
	for _, name := range []string{"fixed", "plate", "wire-fixed", "wire-plate", "inferred"} {
		t.Run(name, func(t *testing.T) {
			b := namedSupport(t, dir, name)
			r := b.trained(t, dir, d, longSchedule())
			b.refine(t, dir, d, r, 4, false)
		})
	}
}

// Remove the inherited passive loss before retuning the wire mechanics.
// Keep the full tuning budget including the starts and grid.
func TestMobilityResidual(t *testing.T) {
	dir, d, _ := fieldInput(t)
	stages := longSchedule()
	for j := range stages {
		stages[j].NoLoad = true
	}
	for _, b := range []mobilityBoard{gaugeBoard(pilotBoard(0)), gaugeBoard(mobilityPlates[0].board())} {
		b.Name += "-bare"
		t.Run(b.Name, func(t *testing.T) {
			b.run(t, dir, d, stages)
			r := b.trained(t, dir, d, stages)
			b.panel(t, dir, b.Name+"-00", d, r, 120, true)
		})
	}
}

func namedSupport(t *testing.T, dir, name string) mobilityBoard {
	t.Helper()
	switch name {
	case "fixed":
		return pilotBoard(0)
	case "plate":
		return mobilityPlates[0].board()
	case "wire-fixed":
		return gaugeBoard(pilotBoard(0))
	case "wire-plate":
		return gaugeBoard(mobilityPlates[0].board())
	case "inferred":
		return inverseBoard(t, dir, loadField(dir, "loop-07-strike"))
	}
	t.Fatal("unknown support", name)
	return mobilityBoard{}
}

// Extend the moving gauge plate and the competitive rigid power-law
// control by the same four rounds. Reuse earlier accepted states.
func TestMobilityExtend(t *testing.T) {
	dir, d, _ := fieldInput(t)
	for _, name := range []string{"fixed", "wire-plate"} {
		t.Run(name, func(t *testing.T) {
			b := namedSupport(t, dir, name)
			r := b.trained(t, dir, d, longSchedule())
			b.refine(t, dir, d, r, 8, false)
		})
	}
}
