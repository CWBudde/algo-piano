package struck

import (
	"math"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"gonum.org/v1/gonum/mat"
)

// SI units. EI is the flexural rigidity about the bending axis.
type assemblyBeam struct{ Length, EI, MassPerLength float64 }

// The two cantilevers point in the same direction from a rigid block.
// Translation and Rotation are the support stiffnesses (N/m and N m/rad).
// SpringPosition and strike are measured as fractions of tine length.
type forkAssembly struct {
	SpringInertia                                                         float64 // kg m² about the tuning spring's own center
	Tine, Bar                                                             assemblyBeam
	BlockMass, Inertia, Translation, Rotation, SpringMass, SpringPosition float64
	// First moment and inertia about the root. The elastic center is
	// SupportOffset meters from the root (negative toward the rear).
	BlockFirstMoment, SupportOffset float64
	// Optional sections at fractional element midpoints.
	TineSection, BarSection func(x float64) (ei, massPerLength float64)
}

// The shape has unit generalized mass. The tip sign fixes modal polarity.
type assemblyMode struct {
	strain                                modeStrain
	rootFraction                          float64 // elastic share of the optional tine root joint
	Hz, Tip, BarTip, Contact, Root, Slope float64
	length                                float64
	shape                                 []float64
}

func (m assemblyMode) at(x float64) float64 {
	return kit.Dot(m.shape, assemblyShape(m.length, (len(m.shape)-2)/2, x))
}

// Derivative of assemblyShape with respect to distance along the beam.
func assemblySlope(length float64, n int, x float64) []float64 {
	row := make([]float64, 2+2*n)
	row[1] = 1
	h := length / float64(n)
	for i := range n {
		u := min(1., max(0., x*float64(n)-float64(i)))
		row[2+2*i] = h * u
		row[3+2*i] = math.Sqrt(3) * h * u * (u - 1)
	}
	return row
}

func (m assemblyMode) slopeAt(x float64) float64 {
	return kit.Dot(m.shape, assemblySlope(m.length, (len(m.shape)-2)/2, x))
}

// Stiffness-normalized coordinates for a C1 cubic Euler-Bernoulli mesh.
// Each element's curvature spans 1 and sqrt(3)*(2u-1), orthonormal on
// [0,1]. Integrate both twice against the lever arm (x-s) to recover
// displacement. Continuity of value and slope follows by construction.
func assemblyShape(length float64, n int, x float64) []float64 {
	kit.Assert(x >= 0 && x <= 1, "beam position outside [0,1]")
	row := make([]float64, 2+2*n)
	row[0], row[1] = 1, x*length
	h := length / float64(n)
	for i := range n {
		t := x*float64(n) - float64(i)
		if t <= 0 {
			break
		}
		u := min(1., t)
		row[2+2*i] = h * h * u * (t - u/2)
		row[3+2*i] = math.Sqrt(3) * h * h * u * ((t+.5)*u - t - 2*u*u/3)
	}
	return row
}

// In these coordinates the stiffness is identity. The eigenvalues of
// the consistent mass matrix are inverse squared angular frequencies.
func (a forkAssembly) modes(elements int, strike float64) []assemblyMode {
	return a.rootModes(elements, strike, 0, 0)
}

// rootModes allows relative rotation of the tine about its root. Flex
// is in rad/(N m). A centered portion of the existing root inertia can
// follow the tine instead of the bar. The two sides share translation.
// Slope stays on the bar side, slopeAt(0) is on the tine side.
func (a forkAssembly) rootModes(elements int, strike, flex, movingInertia float64) []assemblyMode {
	kit.Assert(elements > 0 && a.Translation > 0 && a.Rotation > 0 && a.BlockMass >= 0 && a.Inertia >= 0 && a.SpringMass >= 0, "invalid assembly or foundation")
	kit.Assert(flex >= 0 && movingInertia >= 0 && movingInertia <= a.Inertia && (flex > 0 || movingInertia == 0), "invalid root joint")
	n := 2 + 4*elements
	joint := n
	if flex > 0 {
		n++
	}
	mass := mat.NewSymDense(n, nil)
	mass.SetSym(0, 0, a.BlockMass/a.Translation)
	// Coordinates are translation at the elastic center and rotation.
	// A point x from the root moves by u_center + (x-offset)*theta.
	offset := a.SupportOffset
	first := a.BlockFirstMoment - offset*a.BlockMass
	inertia := a.Inertia - 2*offset*a.BlockFirstMoment + offset*offset*a.BlockMass
	mass.SetSym(1, 1, inertia/a.Rotation)
	if flex > 0 {
		// Moving inertia contributes J*(block slope + relative angle)^2.
		// Its block-slope diagonal is already included in inertia.
		mass.SetSym(1, joint, movingInertia*math.Sqrt(flex/a.Rotation))
		mass.SetSym(joint, joint, movingInertia*flex)
	}
	mass.SetSym(0, 1, first/math.Sqrt(a.Translation*a.Rotation))
	// Four-point Gauss-Legendre integrates products of cubics exactly.
	nodes := [4]float64{-.8611363115940526, -.3399810435848563, .3399810435848563, .8611363115940526}
	weights := [4]float64{.3478548451374539, .6521451548625461, .6521451548625461, .3478548451374539}
	scale := make([]float64, n)
	scale[0], scale[1] = math.Sqrt(a.Translation), math.Sqrt(a.Rotation)
	for index, b := range []assemblyBeam{a.Tine, a.Bar} {
		kit.Assert(b.Length > 0, "invalid beam")
		h := b.Length / float64(elements)
		start := 2 + 2*index*elements
		density := make([]float64, elements)
		section := a.TineSection
		if index == 1 {
			section = a.BarSection
		}
		for i := range elements {
			ei, rho := b.EI, b.MassPerLength
			if section != nil {
				ei, rho = section((float64(i) + .5) / float64(elements))
			}
			kit.Assert(ei > 0 && rho > 0, "invalid section")
			density[i] = rho
			scale[start+2*i] = math.Sqrt(ei * h)
			scale[start+2*i+1] = scale[start+2*i]
		}
		addShape := func(local []float64, m float64) {
			row := make([]float64, n)
			row[0], row[1] = local[0]/scale[0], (local[1]-local[0]*offset)/scale[1]
			if flex > 0 && index == 0 {
				row[joint] = local[1] * math.Sqrt(flex)
			}
			for i, v := range local[2:] {
				row[start+i] = v / scale[start+i]
			}
			for i, v := range row {
				if v == 0 {
					continue
				}
				for j, u := range row[:i+1] {
					mass.SetSym(i, j, mass.At(i, j)+m*u*v)
				}
			}
		}
		add := func(x, m float64) { addShape(assemblyShape(b.Length, elements, x), m) }
		for i := range elements {
			for j, t := range nodes {
				add((float64(i)+(1+t)/2)/float64(elements), weights[j]*h*density[i]/2)
			}
		}
		if index == 0 {
			add(a.SpringPosition, a.SpringMass)
			kit.Assert(a.SpringInertia >= 0, "invalid spring inertia")
			if a.SpringInertia > 0 {
				addShape(assemblySlope(b.Length, elements, a.SpringPosition), a.SpringInertia)
			}
		}
	}
	var eig mat.EigenSym
	kit.Assert(eig.Factorize(mass, true), "assembly eigensolve failed")
	vals := eig.Values(nil)
	var vec mat.Dense
	eig.VectorsTo(&vec)
	modes := make([]assemblyMode, n)
	barEnd := assemblyShape(a.Bar.Length, elements, 1)
	for i := range modes {
		col := n - 1 - i
		kit.Assert(vals[col] > 0, "invalid assembly mass")
		omega := 1 / math.Sqrt(vals[col])
		root := omega * vec.At(0, col) / math.Sqrt(a.Translation)
		slope := omega * vec.At(1, col) / math.Sqrt(a.Rotation)
		root -= offset * slope
		shape := make([]float64, 2+2*elements)
		shape[0], shape[1] = root, slope
		bar := root + a.Bar.Length*slope
		for j := range 2 * elements {
			shape[2+j] = omega * vec.At(2+j, col) / scale[2+j]
			bar += barEnd[2+j] * omega * vec.At(2+2*elements+j, col) / scale[2+2*elements+j]
		}
		// In stiffness-normalized coordinates each squared eigenvector
		// component is its share of total elastic energy.
		strain := modeStrain{Translation: math.Pow(vec.At(0, col), 2), Rotation: math.Pow(vec.At(1, col), 2)}
		for j := range 2 * elements {
			u, v := vec.At(2+j, col), vec.At(2+2*elements+j, col)
			strain.Tine += u * u
			strain.Bar += v * v
		}
		m := assemblyMode{strain: strain, Hz: omega / (2 * math.Pi), length: a.Tine.Length, shape: shape}
		if flex > 0 {
			shape[1] += omega * vec.At(joint, col) * math.Sqrt(flex)
			m.rootFraction = math.Pow(vec.At(joint, col), 2)
		}
		if m.at(1) < 0 {
			for j := range shape {
				shape[j] = -shape[j]
			}
			bar = -bar
			slope = -slope
		}
		m.Root, m.Slope, m.BarTip = shape[0], slope, bar
		m.Contact, m.Tip = m.at(strike), m.at(1)
		modes[i] = m
	}
	return modes
}
