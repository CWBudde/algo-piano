// Command prediction evaluates the Meta and Steinway panels. See README.md.
package main

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/cwbudde/algo-piano/internal/study/kit"
	"github.com/cwbudde/algo-piano/internal/study/prediction/fitteddwg"
	"github.com/cwbudde/algo-piano/internal/study/prediction/fittedmodal"
	"github.com/cwbudde/algo-piano/internal/study/prediction/physical"
)

const source = "b89792afa2915a09c4d9ab1d059ed905bd1e3037fd0aed370320a70a3547255d"

func main() {
	staged := flag.Bool("stages", false, "run the three physical follow-ups")
	shared := flag.String("shared", "", "run joint panel and write listening WAVs to a new directory")
	identify := flag.Bool("identify", false, "measure damping, time-resolved radiation and unisons")
	joint := flag.Bool("joint", false, "jointly fit damping, excitation and radiation with and without neighbor priors")
	compare := flag.Bool("compare", false, "test decay objective and radiation independently against joint fit")
	excitation := flag.Bool("excitation", false, "test coupled oversampling, felt memory and hammer geometry")
	bass := flag.Bool("bass", false, "diagnose E-flat 2 and E2 with the joint model")
	independent := flag.String("independent", "", "compare stereo, band weighting and hammer scaling using original Meta WAV directory")
	combined := flag.String("combined", "", "fit balanced spectrum with bounded stiffness using original Meta WAV directory")
	moderator := flag.String("moderator", "", "compare combined fit with a separate moderator strip using original Meta WAV directory")
	spatial := flag.String("spatial", "", "test rib-local radiation and bridge loading using original Meta WAV directory")
	steinway := flag.String("steinway", "", "run spatial study on Iowa Steinway B AIFFs in DIR with optional central cache path")
	matched := flag.String("matched-meta", "", "match Steinway study using Meta WAV directory and pinned array")
	treble := flag.Bool("treble", false, "trace held Steinway decay with -steinway")
	unison := flag.Bool("unison", false, "test wire tuning, excitation and bridge coupling with -steinway")
	symmetric := flag.Bool("symmetric", false, "compare symmetric and independent wire tuning with -steinway")
	interaction := flag.Bool("interaction", false, "fit tuning, hammer gaps and bridge coupling sequentially with -steinway")
	tunedBridge := flag.Bool("tuned-bridge", false, "fit bridge coupling after tuning with zero hammer gaps on -steinway")
	bridgeRange := flag.Bool("bridge-range", false, "extend and jointly refine Steinway bridge and tuning")
	bridgeValidation := flag.Bool("bridge-validation", false, "validate bridge refinement on six additional Steinway keys with three wires each")
	beats := flag.Bool("beats", false, "compare bounded joint and beating-aware Steinway fits")
	beatValidation := flag.Bool("beats-validation", false, "repeat beating comparison on the six three-wire keys")
	impedance := flag.Bool("impedance", false, "fit a shared passive bridge across neighboring Steinway keys")
	resonance := flag.Bool("bridge-resonance", false, "fit a shared resonant mode along the Steinway bridge")
	jointLoss := flag.Bool("joint-loss", false, "jointly identify string damping and resonant bridge on Steinway")
	bb4 := flag.Bool("bb4-contact", false, "isolate the corrected Steinway B-flat 4 calibration changes")
	d7Placement := flag.String("d7-placement", "", "profile the D7 resonance frequencies using d7-level.csv")
	d7Excitation := flag.String("d7-excitation", "", "trace attack and first return using d7-level.csv")
	d7Mobility := flag.String("d7-mobility", "", "trace bridge mobility using d7-level.csv")
	d7Level := flag.String("d7-level", "", "fit D7 transfer against an isolated strike using d7-spatial-joint.csv")
	d7SpatialJoint := flag.String("d7-spatial-joint", "", "jointly fit bridge frequencies, masses and shapes using d7-spatial.csv")
	d7Spatial := flag.String("d7-spatial", "", "fit spatial bridge shapes using d7-pair.csv")
	d7Pair := flag.String("d7-pair", "", "compare one and two shared resonances using d7-unison.csv")
	d7Energy := flag.String("d7-energy", "", "audit bridge energy flow and output cancellation from d7-unison.csv")
	d7Unison := flag.String("d7-unison", "", "fit D7 wire tensions and directional projections jointly from d7-complexity.csv")
	d7Complexity := flag.String("d7-complexity", "", "fit polarizations with a D7 complexity penalty using d7-tension.csv")
	d7Direction := flag.String("d7-direction", "", "fit independent bridge and radiation projections from d7-tension.csv training parameters")
	d7Tension := flag.String("d7-tension", "", "fit individual D7 wire tensions using the previous d7-polar.csv training parameters")
	d7Polar := flag.String("d7-polar", "", "fit two polarizations per string using the previous d7-joint.csv training parameters")
	d7Joint := flag.Bool("d7-joint", false, "jointly fit the reactive bridge, string tuning and damping on Steinway B")
	d7Refit := flag.Bool("d7-refit", false, "recalibrate tuning and damping with the reactive Steinway B bridge")
	d7Reactive := flag.Bool("d7-reactive", false, "trace a shared mass-spring-damper on the Steinway B panel")
	d7Bridge := flag.Bool("d7-bridge", false, "trace sympathetic D7 bridge coupling on the Steinway B panel")
	contactMechanisms := flag.Bool("contact-mechanisms", false, "trace Steinway mechanical attack, unison spacing and bass mass scale")
	contactGeometry := flag.Bool("contact-geometry", false, "trace Steinway joint-reference contact and geometry sensitivities")
	contactBoth := flag.Bool("contact-both", false, "jointly refine Steinway mechanics after stereo-aware calibration")
	contactValidation := flag.Bool("contact-validation", false, "use the fresh six-key panel with -contact-joint, -contact-stereo, -contact-both, -contact-geometry or -contact-mechanisms")
	contactJoint := flag.Bool("contact-joint", false, "jointly revisit Steinway unison, bridge and damping after board calibration")
	contactStereo := flag.Bool("contact-stereo", false, "fit Steinway contact using mono and microphone-power spectra")
	audit := flag.Bool("contact-audit", false, "repeat energy and held strike measurements with the frozen Steinway calibration")
	energy := flag.Bool("restrike-energy", false, "audit energy at three sample rates on the Steinway repeat panel")
	restrike := flag.Bool("restrike", false, "compare continuous and independent repeated strikes on the Steinway panel")
	feedback := flag.Bool("hammer-feedback", false, "measure displacement and velocity feedback on the Steinway panel and G6")
	g6Radiation := flag.Bool("g6-radiation", false, "compare G6 polarization and frequency-dependent bridge radiation across velocities")
	g6Joint := flag.Bool("g6-joint", false, "joint G6 wire and clearance search with and without separate microphone projections")
	mechanics := flag.Bool("g6-mechanics", false, "profile bridge coupling and low-wire tuning on G6 with pp withheld")
	gapWires := flag.Bool("g6-gap-wires", false, "trace G6 wires with hammer clearances fitted on mf and ff")
	wires := flag.Bool("g6-wires", false, "trace individual G6 bridge drives with pp held out")
	radiation := flag.Bool("mic-radiation", false, "compare mean and differential bridge radiation through shared stereo FIRs")
	micFIR := flag.Bool("mic-fir", false, "cross-validate shared stereo FIRs after frozen Steinway mechanics")
	component := flag.Bool("g6-component", false, "inspect the 1575.5 Hz region in both Steinway G6 microphones")
	poles := flag.Bool("shared-poles", false, "estimate three shared fundamental modes and predict later Steinway beating from 200 ms")
	envelope := flag.Bool("beat-envelope", false, "cross-validate fundamental modulation over time with fixed hammer on Steinway")
	pulse := flag.Bool("beat-profile", false, "cross-validate beat rate, depth and timing with separate hammer fitting")
	g6Axis := flag.Bool("g6-axis", false, "profile two string polarizations at the Steinway G6 bridge")
	g6Mass := flag.Bool("g6-mass", false, "profile G6 hammer mass and stiffness with shared clearances")
	g6Felt := flag.Bool("g6-felt", false, "profile G6 compression, rate loss and felt memory with shared clearances")
	g6Speed := flag.Bool("g6-speed", false, "profile G6 contact under alternative hammer speed curves")
	g6Contact := flag.Bool("g6-contact", false, "fit shared hammer clearances on Steinway G6 mf and ff, predict pp")
	flag.Parse()
	modes := 0
	for _, on := range []bool{*staged, *shared != "", *identify, *joint, *compare, *excitation, *bass, *independent != "", *combined != "", *moderator != "", *spatial != "", *steinway != "", *matched != ""} {
		if on {
			modes++
		}
	}
	traces := 0
	trace := ""
	for name, on := range map[string]bool{"treble": *treble, "unison": *unison, "symmetric": *symmetric, "interaction": *interaction, "tuned-bridge": *tunedBridge, "bridge-range": *bridgeRange, "bridge-validation": *bridgeValidation, "beats": *beats, "beats-validation": *beatValidation, "impedance": *impedance, "bridge-resonance": *resonance, "joint-loss": *jointLoss, "g6-contact": *g6Contact, "g6-speed": *g6Speed, "g6-felt": *g6Felt, "g6-mass": *g6Mass, "g6-axis": *g6Axis, "beat-profile": *pulse, "beat-envelope": *envelope, "shared-poles": *poles, "g6-component": *component, "mic-fir": *micFIR, "mic-radiation": *radiation, "g6-wires": *wires, "g6-gap-wires": *gapWires, "g6-mechanics": *mechanics, "g6-joint": *g6Joint, "g6-radiation": *g6Radiation, "hammer-feedback": *feedback, "restrike": *restrike, "restrike-energy": *energy, "contact-audit": *audit, "bb4-contact": *bb4, "contact-joint": *contactJoint, "contact-stereo": *contactStereo, "contact-both": *contactBoth, "contact-geometry": *contactGeometry, "contact-mechanisms": *contactMechanisms, "d7-bridge": *d7Bridge, "d7-reactive": *d7Reactive, "d7-refit": *d7Refit, "d7-joint": *d7Joint, "d7-polar": *d7Polar != "", "d7-tension": *d7Tension != "", "d7-direction": *d7Direction != "", "d7-complexity": *d7Complexity != "", "d7-unison": *d7Unison != "", "d7-energy": *d7Energy != "", "d7-pair": *d7Pair != "", "d7-spatial": *d7Spatial != "", "d7-spatial-joint": *d7SpatialJoint != "", "d7-level": *d7Level != "", "d7-placement": *d7Placement != "", "d7-excitation": *d7Excitation != "", "d7-mobility": *d7Mobility != ""} {
		if on {
			traces++
			trace = name
		}
	}
	if *steinway != "" && traces <= 1 && modes == 1 && flag.NArg() <= 1 && (!*contactValidation || *contactJoint || *contactStereo || *contactBoth || *contactGeometry || *contactMechanisms) {
		selected := traceKeys(trace)
		if *contactValidation {
			selected = contactValidationKeys
		}
		seedPath := *d7Polar
		switch trace {
		case "d7-tension":
			seedPath = *d7Tension
		case "d7-placement":
			seedPath = *d7Placement
		case "d7-excitation":
			seedPath = *d7Excitation
		case "d7-mobility":
			seedPath = *d7Mobility
		case "d7-level":
			seedPath = *d7Level
		case "d7-spatial-joint":
			seedPath = *d7SpatialJoint
		case "d7-spatial":
			seedPath = *d7Spatial
		case "d7-pair":
			seedPath = *d7Pair
		case "d7-energy":
			seedPath = *d7Energy
		case "d7-unison":
			seedPath = *d7Unison
		case "d7-complexity":
			seedPath = *d7Complexity
		case "d7-direction":
			seedPath = *d7Direction
		}
		runSteinway(*steinway, flag.Arg(0), trace, selected, seedPath)
		return
	}
	if flag.NArg() != 1 || modes > 1 || *steinway != "" || traces > 0 || *contactValidation {
		fmt.Fprintln(os.Stderr, "usage: prediction [-treble | -unison | -symmetric | -interaction | -tuned-bridge | -bridge-range | -bridge-validation | -beats | -beats-validation | -impedance | -bridge-resonance | -joint-loss | -g6-contact | -g6-speed | -g6-felt | -g6-mass | -g6-axis | -beat-profile | -beat-envelope | -shared-poles | -g6-component | -mic-fir | -mic-radiation | -g6-wires | -g6-gap-wires | -g6-mechanics | -g6-joint | -g6-radiation | -hammer-feedback | -restrike | -restrike-energy | -contact-audit | -bb4-contact | -contact-joint | -contact-stereo | -contact-both | -contact-geometry | -contact-mechanisms | -d7-bridge | -d7-reactive | -d7-refit | -d7-joint | -d7-polar JOINT_CSV | -d7-tension POLAR_CSV | -d7-direction TENSION_CSV | -d7-complexity TENSION_CSV | -d7-unison COMPLEXITY_CSV | -d7-energy UNISON_CSV | -d7-pair UNISON_CSV | -d7-spatial PAIR_CSV | -d7-spatial-joint SPATIAL_CSV | -d7-level SPATIAL_JOINT_CSV | -d7-excitation LEVEL_CSV | -d7-mobility LEVEL_CSV | -d7-placement LEVEL_CSV] [-contact-validation] -steinway AIFF_DIR [CENTRAL_CACHE]")
		fmt.Fprintln(os.Stderr, "       prediction [-stages | -shared DIR | -identify | -joint | -compare | -excitation | -bass | -independent META_DIR | -combined META_DIR | -moderator META_DIR | -spatial META_DIR | -matched-meta META_DIR] /path/to/raw.npy")
		os.Exit(2)
	}
	data := kit.Must(os.ReadFile(flag.Arg(0)))
	if fmt.Sprintf("%x", sha256.Sum256(data)) != source {
		panic("expected pinned Meta raw.npy (see README)")
	}
	a := kit.ParseNPY(data)
	if !slices.Equal(a.Shape, []int{88, 4, 96000}) {
		panic("wrong recording shape")
	}
	if *matched != "" {
		runMatched(a, *matched)
		return
	}
	if *independent != "" {
		runIndependent(a, *independent, "independent")
		return
	}
	if *combined != "" {
		runIndependent(a, *combined, "combined")
		return
	}
	if *spatial != "" {
		runIndependent(a, *spatial, "spatial")
		return
	}
	if *moderator != "" {
		runIndependent(a, *moderator, "moderator")
		return
	}
	if *bass {
		runBass(a)
		return
	}
	if *excitation {
		runExcitation(a)
		return
	}
	if *identify || *joint || *compare {
		runIdentification(a, *joint, *compare)
		return
	}
	if *shared != "" {
		runShared(a, *shared)
		return
	}
	if *staged {
		fmt.Println("midi,velocity,split,model,stage,strings,cents,body,felt,spectrum,attack,sustain,envelope_db")
	} else {
		fmt.Println("midi,velocity,split,model,spectrum,attack,sustain,level_error_db,correction_relative_rms")
	}
	for _, key := range panel {
		for i, v := range grid {
			fmt.Fprintf(os.Stderr, "MIDI %d v%d\n", key, v)
			rows := a.At(key - 21).Rows()
			vel, train := split(rows, i)
			level := predictDB(vel, train, v)
			kind := []string{"soft", "interior", "interior", "hard"}[i]
			if *staged {
				runStages(key, vel, train, v, kind, rows[i])
				continue
			}
			report := func(name string, y []float64, correction float64) {
				ref := rows[i]
				all, start, tail := score(ref, y)
				fmt.Printf("%d,%d,%s,%s,%.8f,%.8f,%.8f,%.6f,%.6f\n", key, v, kind, name, all, start, tail, level-db(ref), correction)
			}
			now := time.Now()
			m := kit.Must(fittedmodal.Fit(key, vel, train, v))
			fmt.Fprintln(os.Stderr, "fitted-modal", time.Since(now))
			report("fitted-modal", m, 0)
			vel, train = split(rows, i)
			now = time.Now()
			d := kit.Must(fitteddwg.Fit(key, vel, train, v))
			fmt.Fprintln(os.Stderr, "fitted-dwg", time.Since(now))
			report("fitted-dwg", d, 0)
			vel, train = split(rows, i)
			now = time.Now()
			pm, pd, tm, err := physical.FitPanel(key, vel, train, v)
			kit.Check(err)
			fmt.Fprintln(os.Stderr, "physical-pair", time.Since(now))
			eq := filter(pm, correction(train, tm))
			report("physical-modal", pm, 0)
			report("physical-dwg", pd, 0)
			report("corrected-modal", eq, kit.Norm(kit.Sub(eq, pm))/kit.Norm(pm))
		}
	}
}
