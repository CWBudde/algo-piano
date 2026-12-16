package dwg

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/cwbudde/algo-piano/analysis"
	"github.com/cwbudde/algo-piano/irsynth"
	"github.com/cwbudde/algo-piano/piano"
	"github.com/cwbudde/algo-piano/preset"
)

type bodyTransferReport struct {
	Path         string  `json:"path"`
	ModelSHA256  string  `json:"model_sha256"`
	SourceID     string  `json:"source_id"`
	TransferGain float64 `json:"transfer_gain"`
	LossScale    float64 `json:"loss_scale"`
	DurationS    float64 `json:"duration_seconds"`
	FadeOutS     float64 `json:"fade_out_seconds"`
}

type runReport struct {
	ReferencePath   string              `json:"reference_path"`
	PresetPath      string              `json:"preset_path"`
	OutputPreset    string              `json:"output_preset"`
	OutputIR        string              `json:"output_ir,omitempty"`
	SampleRate      int                 `json:"sample_rate"`
	Note            int                 `json:"note"`
	Velocity        int                 `json:"velocity"`
	ReleaseAfterSec float64             `json:"release_after_seconds"`
	DurationSec     float64             `json:"elapsed_seconds"`
	Evaluations     int                 `json:"evaluations"`
	MayflyVariant   string              `json:"mayfly_variant,omitempty"`
	BestScore       float64             `json:"best_score"`
	BestSimilarity  float64             `json:"best_similarity"`
	BestMetrics     analysis.Metrics    `json:"best_metrics"`
	BestKnobs       map[string]float64  `json:"best_knobs"`
	CheckpointCount int                 `json:"checkpoint_count"`
	TopCandidates   []topCandidate      `json:"top_candidates,omitempty"`
	BodyTransfer    *bodyTransferReport `json:"body_transfer,omitempty"`

	// Optional fields used by multi-note, per-aspect and polish runs. They are
	// omitted when unset so existing readers and existing report files stay
	// valid.
	Notes      []int        `json:"notes,omitempty"`
	PerNote    []noteReport `json:"per_note,omitempty"`
	Aggregate  string       `json:"aggregate,omitempty"`
	Pass       string       `json:"pass,omitempty"`
	PassWindow *windowSpec  `json:"pass_window,omitempty"`
	// ScoreProfile names the analysis weighting profile best_score was
	// produced with. Scores from different profiles are not comparable, so an
	// unlabelled report is a legacy-v1 report.
	ScoreProfile string `json:"score_profile,omitempty"`
	// ScoreNorms names the norm generation that profile resolved to. The
	// profile name alone does not pin the score formula - norms can be
	// recalibrated under an unchanged name - so two reports are comparable
	// only when this field agrees too. Omitted for the frozen legacy scale,
	// which the profile name already determines.
	ScoreNorms     string `json:"score_norms,omitempty"`
	RendersPerEval int    `json:"renders_per_eval,omitempty"`

	// SearchMode names where candidate positions came from. Omitted for the
	// mayfly default, so every report written before the samplers existed
	// stays a valid mayfly report.
	SearchMode string `json:"search_mode,omitempty"`
	// EvalsPerIteration includes population initialization amortized
	// across the completed iterations of every round.
	EvalsPerIteration float64 `json:"evals_per_iteration,omitempty"`

	// Polish carries the deterministic polish-stage summary, when it ran.
	Polish *polishSummary `json:"polish,omitempty"`
	// ScoreConstraints lists the secondary-profile ceilings the run was
	// constrained by, ConstraintRejections how many candidates they rejected,
	// and BestConstraintScores the WINNER's score under each of them. All
	// three are needed to audit a constrained run: the ceilings say what was
	// asked, the rejection count says how much of the search space was
	// infeasible, and the winner's scores say whether the answer honours the
	// ceilings.
	ScoreConstraints     []scoreConstraint  `json:"score_constraints,omitempty"`
	ConstraintRejections int                `json:"constraint_rejections,omitempty"`
	BestConstraintScores map[string]float64 `json:"best_constraint_scores,omitempty"`
	// GateThresholds is the threshold file --gate-thresholds loaded,
	// MetricConstraints the raw-metric ceilings that were enforced (the file's
	// non-null entries plus any ad-hoc --metric-constraint), and
	// BestMetricValues the WINNER's value for each of them. The path alone is
	// not enough: threshold files are re-baselined, so a report that named
	// only the path would stop describing what the run actually enforced the
	// first time the file moved.
	GateThresholds    string             `json:"gate_thresholds,omitempty"`
	MetricConstraints []metricConstraint `json:"metric_constraints,omitempty"`
	BestMetricValues  map[string]float64 `json:"best_metric_values,omitempty"`

	// OutputGainMatched is the closed-form multiplier applied to
	// piano.OutputGain after the search finished. It is reported separately
	// instead of being folded into best_knobs because output_gain is not a
	// searched dimension when the match is active.
	//
	// The multiplier is score-invariant under the default relative auto-stop:
	// analysis.Compare RMS-normalises both signals, and the stop threshold sits
	// a fixed distance below the render's own peak, so the render length no
	// longer depends on the absolute level either. Under --decay-relative=false
	// it is NOT invariant — the stop threshold is absolute, so a louder render
	// is scored over a longer window. That is why the winner is re-rendered and
	// re-scored after the match in both modes: every score and metric in this
	// report describes the preset that was actually written.
	OutputGainMatched float64 `json:"output_gain_matched,omitempty"`
}

// noteReport carries the per-note breakdown of a multi-note fit.
type noteReport struct {
	Note          int              `json:"note"`
	ReferencePath string           `json:"reference_path,omitempty"`
	Score         float64          `json:"score"`
	Similarity    float64          `json:"similarity"`
	Metrics       analysis.Metrics `json:"metrics"`
}

// outputRequest bundles everything writeOutputs needs. It replaces a long
// positional parameter list so new optional fields can be added without
// touching every call site.
type outputRequest struct {
	outputIR         string
	outputPreset     string
	reportPath       string
	referencePath    string
	presetPath       string
	sampleRate       int
	note             int
	velocity         int
	releaseAfter     float64
	elapsed          float64
	evals            int
	variant          string
	searchMode       searchMode
	evalsPerIter     float64
	defs             []knobDef
	best             candidate
	bestScore        float64
	bestMetrics      analysis.Metrics
	bestParams       *piano.Params
	bestBodyIR       []float32
	bestRoomIRL      []float32
	bestRoomIRR      []float32
	bodyTransfer     *irsynth.BodyModalTransfer
	bodyTransferPath string
	checkpoints      int
	top              []topCandidate

	// Optional; zero values are omitted from the report.
	notes             []int
	perNote           []noteReport
	aggregate         string
	pass              string
	passWindow        *windowSpec
	rendersPerEval    int
	polish            *polishSummary
	outputGainMatched float64

	scoreConstraints     []scoreConstraint
	constraintRejections int
	bestConstraintScores map[string]float64

	gateThresholds    string
	metricConstraints []metricConstraint
	bestMetricValues  map[string]float64
}

func irPaths(path string) (string, string) {
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	return base + "-body" + ext, base + "-room" + ext
}

func writeOutputs(req outputRequest) error {
	p := cloneParams(req.bestParams)

	// Write IR WAVs if outputIR is set and we have IR buffers.
	if req.outputIR != "" && (len(req.bestBodyIR) > 0 || len(req.bestRoomIRL) > 0) {
		bodyIRPath, roomIRPath := irPaths(req.outputIR)

		prepareIRPaths(p, req.bestBodyIR, req.bestRoomIRL)
		if len(req.bestBodyIR) > 0 {
			bodyIR, bodyGain, err := bodyIRForWAV(req.bestBodyIR, p.BodyIRGain)
			if err != nil {
				return err
			}
			if err := writeMonoFloat32WAV(bodyIRPath, bodyIR, req.sampleRate); err != nil {
				return err
			}
			p.BodyIRWavPath = bodyIRPath
			p.BodyIRGain = bodyGain
		}
		if len(req.bestRoomIRL) > 0 {
			if err := writeStereoWAV(roomIRPath, req.bestRoomIRL, req.bestRoomIRR, req.sampleRate); err != nil {
				return err
			}

			p.RoomIRWavPath = roomIRPath
		}
	}

	if err := writePresetJSON(req.outputPreset, p); err != nil {
		return err
	}

	knobs := make(map[string]float64, len(req.defs))
	for i, d := range req.defs {
		knobs[d.Name] = req.best.Vals[i]
	}

	bestScore := req.bestScore
	if bestScore == 0 {
		bestScore = req.bestMetrics.Score
	}

	// Single-note runs keep the pre-multi-note report shape byte for byte: the
	// per-note breakdown would only restate best_score/best_metrics, and the
	// aggregate of one note is that note. Likewise an unrestricted run records
	// no pass.
	notes, perNote, aggregate, rendersPerEval := req.notes, req.perNote, req.aggregate, req.rendersPerEval
	if len(notes) <= 1 {
		notes, perNote, aggregate, rendersPerEval = nil, nil, "", 0
	}
	pass := req.pass
	if pass == passNone {
		pass = ""
	}
	// The profile is derived from the metrics rather than passed in, so that
	// checkpoint writes cannot forget it: an interrupted attack-v1 run must not
	// leave behind a report that reads as legacy-v1. CompareWithOptions always
	// stamps ScoreProfile, so every scored candidate carries its own label.
	//
	// A legacy-v1 report is what every existing report already is, so leaving
	// the field out keeps new reports byte-comparable with old ones.
	scoreProfile := req.bestMetrics.ScoreProfile
	if scoreProfile == analysis.ProfileLegacyV1 {
		scoreProfile = ""
	}
	// Same reasoning for the norm generation, and it is the field that keeps
	// two same-named profiles from looking comparable across a recalibration.
	scoreNorms := req.bestMetrics.ScoreNorms
	if scoreNorms == analysis.NormsLegacy {
		scoreNorms = ""
	}

	if req.searchMode != "" && req.searchMode != searchMayfly {
		req.variant = ""
	}
	rep := runReport{
		ReferencePath:     req.referencePath,
		PresetPath:        req.presetPath,
		OutputPreset:      req.outputPreset,
		OutputIR:          req.outputIR,
		SampleRate:        req.sampleRate,
		Note:              req.note,
		Velocity:          req.velocity,
		ReleaseAfterSec:   req.releaseAfter,
		DurationSec:       req.elapsed,
		Evaluations:       req.evals,
		MayflyVariant:     req.variant,
		SearchMode:        searchModeForReport(req.searchMode),
		EvalsPerIteration: req.evalsPerIter,
		BestScore:         bestScore,
		BestSimilarity:    req.bestMetrics.Similarity,
		BestMetrics:       req.bestMetrics,
		BestKnobs:         knobs,
		CheckpointCount:   req.checkpoints,
		TopCandidates:     req.top,
		BodyTransfer:      makeBodyTransferReport(req.bodyTransferPath, req.bodyTransfer, knobs),
		Notes:             notes,
		PerNote:           perNote,
		Aggregate:         aggregate,
		Pass:              pass,
		PassWindow:        req.passWindow,
		ScoreProfile:      scoreProfile,
		ScoreNorms:        scoreNorms,
		RendersPerEval:    rendersPerEval,

		ScoreConstraints:     req.scoreConstraints,
		ConstraintRejections: req.constraintRejections,
		BestConstraintScores: req.bestConstraintScores,

		GateThresholds:    req.gateThresholds,
		MetricConstraints: req.metricConstraints,
		BestMetricValues:  req.bestMetricValues,

		Polish:            req.polish,
		OutputGainMatched: req.outputGainMatched,
	}

	// analysis.Metrics can legitimately carry NaN (an undefined decay slope,
	// for example) and encoding/json refuses to marshal it, which would turn a
	// finished run into a hard write failure. JSON has no NaN literal, so the
	// closest honest encoding is to record such values as 0.
	sanitizeNonFinite(reflect.ValueOf(&rep).Elem())

	reportPath := req.reportPath
	if reportPath == "" {
		reportPath = req.outputPreset + ".report.json"
	}
	return writeJSON(reportPath, rep)
}

// bodyIRForWAV keeps the persisted IR in the WAV package's representable
// [-1, 1] range and moves an exact power-of-two scale into the runtime gain.
// The effective convolution response therefore matches the candidate that was
// scored, even when structural residues produce samples above unity.
func bodyIRForWAV(ir []float32, gain float32) ([]float32, float32, error) {
	if math.IsNaN(float64(gain)) || math.IsInf(float64(gain), 0) {
		return nil, 0, fmt.Errorf("persist body IR: non-finite body gain")
	}
	peak := 0.0
	for i, sample := range ir {
		value := float64(sample)
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return nil, 0, fmt.Errorf("persist body IR: non-finite sample %d", i)
		}
		peak = math.Max(peak, math.Abs(value))
	}
	if peak <= 1 {
		return ir, gain, nil
	}

	scale := 1.0
	for scale < peak {
		scale *= 2
	}
	scaledGain := float64(gain) * scale
	if math.IsNaN(scaledGain) || math.IsInf(scaledGain, 0) || math.Abs(scaledGain) > math.MaxFloat32 {
		return nil, 0, fmt.Errorf("persist body IR: scaled body gain is not representable as float32")
	}
	normalized := make([]float32, len(ir))
	for i, sample := range ir {
		normalized[i] = float32(float64(sample) / scale)
	}
	return normalized, float32(scaledGain), nil
}

func makeBodyTransferReport(path string, transfer *irsynth.BodyModalTransfer, knobs map[string]float64) *bodyTransferReport {
	if transfer == nil {
		return nil
	}
	cfg := irsynth.DefaultModalBodyConfig()
	if v, ok := knobs["body_transfer_gain"]; ok {
		cfg.TransferGain = v
	}
	if v, ok := knobs["body_loss_scale"]; ok {
		cfg.LossScale = v
	}
	if v, ok := knobs["body_duration"]; ok {
		cfg.DurationS = v
	}
	if v, ok := knobs["body_fadeout"]; ok {
		cfg.FadeOutS = v
	}
	return &bodyTransferReport{
		Path:         path,
		ModelSHA256:  transfer.ModelSHA256,
		SourceID:     transfer.SourceID,
		TransferGain: cfg.TransferGain,
		LossScale:    cfg.LossScale,
		DurationS:    cfg.DurationS,
		FadeOutS:     cfg.FadeOutS,
	}
}

// sanitizeNonFinite replaces every NaN and +/-Inf float reachable from v with
// 0 so the value can be marshalled to JSON.
func sanitizeNonFinite(v reflect.Value) {
	switch v.Kind() {
	case reflect.Float32, reflect.Float64:
		if f := v.Float(); (math.IsNaN(f) || math.IsInf(f, 0)) && v.CanSet() {
			v.SetFloat(0)
		}
	case reflect.Struct:
		t := v.Type()
		for i := 0; i < v.NumField(); i++ {
			if t.Field(i).PkgPath != "" {
				continue // unexported, and not marshalled either
			}
			sanitizeNonFinite(v.Field(i))
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			sanitizeNonFinite(v.Index(i))
		}
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			sanitizeNonFinite(v.Elem())
		}
	case reflect.Map:
		for _, key := range v.MapKeys() {
			elem := v.MapIndex(key)
			switch elem.Kind() {
			case reflect.Float32, reflect.Float64:
				if f := elem.Float(); math.IsNaN(f) || math.IsInf(f, 0) {
					v.SetMapIndex(key, reflect.Zero(elem.Type()))
				}
			default:
				// Map values are not addressable; rebuild through a copy.
				tmp := reflect.New(elem.Type()).Elem()
				tmp.Set(elem)
				sanitizeNonFinite(tmp)
				v.SetMapIndex(key, tmp)
			}
		}
	}
}

func writePresetJSON(path string, p *piano.Params) error {
	return preset.WriteJSON(path, p)
}

func presetIRPath(path, ir string) string { return preset.RelativeIRPath(path, ir) }

func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o644)
}

// searchModeForReport omits the default so a report written by a mayfly run
// looks exactly like every report written before the sampler controls existed.
func searchModeForReport(mode searchMode) string {
	if mode == "" || mode == searchMayfly {
		return ""
	}

	return string(mode)
}
