# PLAN.md — Implementation status

Checked items have verification evidence below. Original measurements in task descriptions describe the starting point. Supporting records:

- [ARCHITECTURE.md](ARCHITECTURE.md) — engine design, coupling and resonance stability, known limits
- [BENCHMARKS.md](BENCHMARKS.md) — CPU and memory measurements, SIMD and denormal lessons
- [docs/optimization-workflow.md](docs/optimization-workflow.md) — fitting pipeline, metrics, the C4 gate
- [docs/optimizer-audit.md](docs/optimizer-audit.md) — whether the search earns its evaluation budget
- [docs/plans/2026-08-23-phase11-5-body-ir.md](docs/plans/2026-08-23-phase11-5-body-ir.md) — body-IR attribution
- [goal.md](goal.md), [research.md](research.md) — the original design choices and literature

History is in git. Three evidence records were removed from the tree in `65e2738` and are still readable with
`git show 65e2738^:docs/plans/<file>`: `2026-08-21-phase8b-metrics.md`,
`2026-08-23-modal-core-profile.md` and `2026-08-23-resonance-and-coupling.md`.

**All code in this repo is written in Go.** Prefer block processing (64/128 frames) everywhere except where
sample-accurate state is required.

## Remaining work

- **4.9** — The target remains open. The best feasible four-stage replay measured 0.4332 and 23.65 dB against targets below 0.25 and 10 dB. The shipped gate remains at 0.4837 and 28.25 dB.
- **7.2** — Direct transfer validation needs matched recordings with the receiving strings silently held and damped. The available isolated notes support only frequency-band comparisons.

## Verification record

- **1.1–1.2** — `just gate-c4` passed all five unchanged fences. Before the double-decay fit, rise measured 25.8 ms against 25.5 ms, spectral RMSE 31.5 dB and high-band RMSE 32.0 dB. The revoiced preset measured 24.8 ms, 28.25 dB and 28.08 dB respectively. See `piano/upper_partials_test.go` and `piano/onset_test.go`.
- **1.3** — The measured 44.1/48 kHz stability bounds are 0.0007991/0.0008155 at the bridge, with 120-second decay slope roots of 0.000923/0.000959. Register compensation is on the radiation path. See `piano/resonance.go`.
- **1.4** — `TestKeyboardStringScale` exercises both cores across all 88 notes. These register curves are model defaults pending multi-note calibration.
- **2.1** — The [paired body audit](docs/plans/2026-08-23-phase11-5-body-ir.md) records the level and coloration of the shipped WAV. The default uses explicit body and room paths.
- **2.2** — Both fitters call `preset.WriteJSON`. `TestMatchedSetAndZeroRoundTrip` covers matched IR paths, limiter, per-string values and explicit zeros. `TestUnisonAndDampingOverridesBothCores` checks the renderer.
- **3.1–3.4** — [Current CPU sweep](BENCHMARKS.md#voice-cost-per-block-and-polyphony-sweep) and [quality calibration](BENCHMARKS.md#v1-profile-decision-and-current-quality-calibration). DWG is primary and the high-accuracy reference. `piano-render --profile low-cpu` selects modal at eight partials.
- **4.1** — `piano-modal-fit --no-resonance` ran 169 evaluations across MIDI 36/48/60/72/84. Score improved from 0.5675 to 0.5389. The modal preset scales crossfeed independently of bridge damping through its fitted `unison_crossfeed` (0.0112117). The new norm generation includes all 12 presets. [Double-decay fit](docs/double-decay-fit.md) covers all five tracked DWG presets. All five tighter gate limits pass.
- **4.2** — [Ten time-budget runs](docs/optimization-workflow.md#two-machine-sustain-check-2026-12-12) yielded seven feasible winners and three constraint failures. None beat sample 17. The sustain pass remains outside the shipping chain.
- **4.3** — Retired the inharmonicity stage from `just fit-c4-passes` after replaying both pass outputs. Legacy score regressed from 0.4952 to 0.5301.
- **4.4** — [72 multi-note renders](docs/multinote-validation.md) support keeping the default body and room pair. Both fitted rooms exceeded the C4 spectral limit.
- **4.5** — [Register priors](cmd/piano-modal-prior/README.md) reduced the parameter count from 18 to 12. All six held-out scores improved, with mean balanced-v2 distance falling from 0.66966 to 0.63566.
- **4.6–4.7** — [Physical coupling calibration](docs/optimization-workflow.md#calibrate-physical-coupling-across-notes) favoured static coupling at both validation velocities. The held-note data cannot establish pedal-down interval transfer. [Offline fitting](docs/optimization-workflow.md#fit-string-settings-from-a-recording) measured C4 T60 of 10.404 s.
- **4.8** — [Current calibration](docs/optimizer-audit.md#renderer-and-search-update) covers 12 C4 renders. Stage 4 enables warm starts. All 60 [matrix runs](docs/optimizer-audit.md#updated-matrix) reached 1,500 evaluations. DESMA won three cases and Halton won attack.
- **4.9** — [Full staged replay](docs/optimization-workflow.md#c4-pipeline-replay-december-2026) covers the four planned stages and final polish. The final polish exceeded the spectral limit. Constrained stage 3 passed with less than 0.00000006 of time RMSE margin. Local artifacts are in `out/stages-20261212/` (ignored).
- **4.10** — [Gate attribution](docs/c4-attribution.md) reproduced the archived split and traced 15.24 dB of the shipped error to sustained energy above 22.05 kHz. The [six hammer renders](docs/hammer-ab.md) showed that shorter contact raised the early treble fraction while reducing level. The listener preferred the fitted 1.58 setting.
- **4.11** — The [bandwidth experiment](docs/c4-bandwidth.md) reached 0.43684 and 23.65 dB on C4 with 7.37% minimum gate margin. Both metrics regressed on all eight held-out takes. No change shipped.
- **5.1–5.2** — `TestConvolverNonUniform` checks the split at the original tolerance. See [measurements](BENCHMARKS.md#convolver-cost) and [web checks](web/README.md) for callback timing and browser pedal behavior.
- **5.3** — The modal group flushes every 128 advanced samples. `TestModalFlushSurvivesLongProcessCalls` checks actual engine state through 48,001 frames.
- **5.4** — [Convolver extraction](docs/convolution.md) preserved both stereo hashes and allocation counts. Public aliases keep source compatibility. Reflection reports the new defining package.
- **6.1–6.2** — `TestMechanicalNoise` and `TestOutputLimiter` cover opt-in release/pedal bursts and post-gain clipping. Both default off.
- **7.1** — The [contact study](docs/contact-reference.md) compared 24 renders. The 2× and 4× impulses converged, but the hard strike lost treble and the soft dry rise shortened.
- **7.2–7.3** — The [passive bridge study](docs/bridge-reference.md) includes six 60-second pedal tests, 18 recorded takes and matched listening files. A second polarization worsened held-out late decay. Both mechanisms remain offline.

## Working order

The groups are ordered so they can be worked straight through: each is blocked only by the groups above it.

1. **Change the renderer first.** Anything that alters rendered output lands before anything that measures or
   fits rendered output (groups 1–2).
2. **Freeze the parameter surface next.** A knob has to exist before a fit can search it (group 2).
3. **Decide the core before fitting.** The two string cores are 0.83–0.84 apart, so this is a choice between
   two audibly different instruments, and fitting a core that may not ship is waste (group 3).
4. **Fit, then harden, then polish** (groups 4–6).

Place a new item by these gates, not by the topic it came from.

---

## 1. Model gaps

Every item here changes rendered output and so invalidates fitted presets. All of it lands before group 4.

### 1.1 Close the high-frequency deficiency

- [x] Make the model keep the high-frequency energy the reference has. In the sustain/decay phase, energy
      above 3 kHz drops 20–60 dB faster than in `reference/c4.wav`. The C4 gate reads `spectral_rmse_db`
      77.35 against a fence of 78.3 (99% of budget), with the high band (2 kHz and up) at 82.1 dB.
  - This is a model deficiency, not a fitting one: **no further re-fit will close it**, and the fence in
    `assets/thresholds/c4.json` must not be loosened for it. That file's own rule: the next thing that
    touches this metric has to improve the model, not the number.
  - `high_freq_damping` (`[0.0, 0.6]`) already exposes the one-pole in the DWG loop and scales the
    order/frequency terms in `modalDecay`. Having the knob did not close the gap.
  - `resonance_gain` is no way out either: the whole knob is worth 1.2 dB of `spectral_rmse_db`.
  - Diagnose with `cmd/spectral-compare` (see "Inspecting one preset by time window and band" in
    `docs/optimization-workflow.md`).

### 1.2 Slow the onset down to a realistic rise

- [x] The synthesized onset is far too abrupt: every candidate preset rises in about 1 ms against the
      reference's 25.5 ms, so `attack_rise_diff_ms` sits at 24.2–24.5 ms across the whole preset population.
      No choice of norm creates a gradient the raw metric does not have (`analysis/norms.go`); the attack
      noise burst improved the 0–20 ms spectral energy but not the rise time.

### 1.3 Restore the register tilt of sympathetic resonance

- [x] The unity-peak normalisation of `noteResonator` is correct, but it removed sympathetic level unevenly:
      −45.3 dB at A0, −38.0 at MIDI 36, −26.1 at C4, −14.2 at MIDI 84, −8.3 at MIDI 96. Interleaving the loop
      with rendering took back 13.3 dB (DWG) / 13.0 dB (modal). Recover the rest with wider resonator
      bandwidths, more partials, or per-target injection scaling.
  - **Not by raising `resonance_gain`.** No scalar has that shape, and there is no headroom: the shipped
    0.00025 sits 2.96x under the critical gain of 0.000741, and that ratio _is_ the safety margin.
    `maxResonanceGain` = 0.00037 enforces it.
  - Any of these mechanisms changes the loop, so re-derive the critical gain at 44.1 kHz as well as 48 kHz
    (44.1 kHz binds), using the method documented at `maxResonanceGain` in `piano/resonance.go`.

### 1.4 Dispersion and loss mapping across the keyboard

- [x] Improve dispersion/loss mapping across the keyboard. It belongs here and not in polish because it
      changes multi-note timbre: any multi-note fit run before it would have to be re-run afterwards.

**Done when:** the attack transient and the high band match the reference's character, sympathetic resonance
level is recovered with a measured stability margin rather than a louder scalar, and dispersion/loss follow one
deliberate keyboard-wide mapping.

---

## 2. Radiation chain and parameter surface

**The last group that moves the sound or adds knobs.** After it, the renderer and the parameter set are frozen
for the fitting work in group 4.

### 2.1 Ship a body IR asset

- [x] **Ship a body IR asset** and give `assets/presets/default.json` a `body_ir_wav_path`. The dual-IR path
      exists and is fenced by `piano/radiation_test.go`, but there is no shipped body IR and picking one is a
      separate modelling decision.
  - The analytical seed must not be selected unchanged: it raises RMS by about 26.8 dB and worsens equal-RMS
    overall spectral error by about 5.9 dB.
  - Structural artifacts (`just generate-body-transfer`) must pass the same paired identity/equal-RMS audit
    (`just audit-body-ir`) before one is chosen here. Method and caveats:
    `docs/plans/2026-08-23-phase11-5-body-ir.md`.

### 2.2 Complete the `Params` schema

- [x] Unison block: per-note detune map and per-string gains. Today `defaultUnisonForNote` hardcodes both and
      presets carry only the global `unison_detune_scale`. That one scale is shared by the 2-string and
      3-string registers, which is also why multi-note fits should stay within notes 48 and 60 until this
      lands.
- [x] Global block: IR set selection. Presets can name individual files (`ir_wav_path`, `body_ir_wav_path`,
      `room_ir_wav_path`), but there is no notion of a matched set.
- [x] Global block: optional limiter settings (consumed by **6.2**)
- [x] Preset round-trip test (load → serialize → load) covering the new fields.
      `cmd/piano-fit/preset_roundtrip_test.go` covers some existing ones.
  - Check that a deliberate zero survives for every field. `high_freq_damping: 0` does not, although the fit
    knob's range starts at 0: `piano/ringing.go` and `piano/modal_group.go` gate on `> 0`, so zero silently
    becomes the 0.05 default, and the writers in `cmd/piano-fit/output.go` and `cmd/piano-modal-fit/main.go`
    drop it with `omitempty`. The same fault was fixed for `resonance_gain` and `bridge_coupling`.

**Done when:** the shipped default preset renders through a real body IR and the `Params` schema round-trips
every field a fit can reach.

---

## 3. Benchmarks, core profile and the v1 core decision (`PIANO-406`)

**This group decides which instrument group 4 fits.** The evidence is in BENCHMARKS.md ("Modal partials:
quality vs CPU", "Retained heap") and in `git show 65e2738^:docs/plans/2026-08-23-modal-core-profile.md`.

### 3.1 Re-measure the polyphony sweep

- [x] **Re-measure "Voice cost per block and polyphony sweep"** in BENCHMARKS.md under the same discipline
      used for the partials sweep (separate invocations, quiet machine, load average recorded) and either
      correct the recorded table or explain the disagreement. On a quiet machine modal is 36–39% cheaper than
      DWG; the recorded table, taken at load average 8–13, says 6–25% more expensive. Load should blur a 25%
      effect, not reverse its sign, and that is unexplained. **This is the one remaining CPU input to the
      decision.** The modal hot path has changed since both readings (unison crossfeed and bridge coupling),
      so neither table describes the current code.

### 3.2 Put a scale on the modal quality difference

- [x] **Calibrate an acceptance threshold for `partial_level_rmse_db`, or run a listening test**, so the
      quality half of the `modal_partials` sweep can be closed on evidence rather than on a difference
      measurement with no scale attached. The CPU half is answered; the quality half only shows that
      lower-partial renders _differ_ from the same core at 32 partials.

### 3.3 Adopt the shipping rule

- [x] **Then adopt the shipping rule:** "low CPU" defaults to the modal core, "high accuracy" defaults to DWG,
      with DWG kept as the high-accuracy reference for regression checks. One thing about its shape is already
      settled by measurement, on the CPU axis alone: a "low CPU" profile must **not** be implemented by
      lowering `modal_partials` — ~55% of the cost at 8 partials is a fixed floor, so 8→4 buys only 19–23% and
      8→1 only 38–40%. If adopted, it is adopted as "low CPU ⇒ modal core at the default 8 partials", with the
      partial count left alone. Memory does not decide it either (324 KiB DWG against 281 KiB modal).

### 3.4 Decide the primary string core for v1

- [x] Decide: primary string core for v1. **3.1–3.3** have to close first. The cores do not agree (distance
      0.83–0.84), so this is a choice between two audibly different instruments, not between two
      implementations of one.
  - DWG (matches `goal.md`)
  - Modal bank (supported by `research.md` for stability/alias control)

**Done when:** the low-CPU/high-accuracy profile rule is adopted on measurements that do not contradict each
other, and the v1 core is chosen.

---

## 4. Fitting pipeline against the corrected renderer

**Everything here is invalidated if any of groups 1–3 lands afterwards**, which is the whole reason for this
ordering.

**Recording inputs** — [Salamander source and preparation](docs/multinote-validation.md) cover six pitches and three velocities. Keep the original `reference/c4.wav` for the regression gate and final pipeline.

### 4.1 Re-fit and re-voice the shipped presets

- [x] Re-fit `assets/presets/modal-calibrated.json` without resonance and re-derive the norms with that preset back in the corpus.
- [x] Re-voice modal crossfeed through the fitted `unison_crossfeed`. Keep the shared `modalCrossfeedScale` at 0.08 because it also scales bridge damping.
- [x] Re-voice the tracked fitted presets for double decay, preserve explicit zero bridge coupling and rebaseline `assets/thresholds/c4.json`.

### 4.2 Sustain/decay pass

The pass fits loss/damper behaviour to match decay slope and envelope shape. The evidence is in
`docs/optimization-workflow.md` ("Measured results", "Sensitivity and Pareto sweep over the sustain knobs",
"Constrained sustain re-fit", "Constraining what the gate measures"), and it stands as follows:

- The unconstrained pass **regresses** the comparable score and breaches `time_rmse`, so it stays out of the
  shipping chain. It buys exactly what `decay-v1` weights and pays with time RMSE, spectral and partial level.
- `just sweep-sustain-c4` (2093 deterministic evals: a 9-point one-at-a-time scan per knob plus 2048 Halton
  points over the 5-D box) proved a **non-regressing region exists** — 22 of 2092 sampled points, 12 of which
  also clear the gate cap — so the trade-off is a property of the search, not of the knob set or of the string
  model. Sample #17 reaches it by moving a single knob (`unison_detune_scale`). Scope, honestly: 2048 samples
  in 5-D is ~4.6 effective grid levels per axis and the region is ~1% of sampled points, so the sweep shows the
  region is non-empty, not that it is large.
- `just fit-sustain-constrained-c4` (a `legacy-v1` floor plus `--gate-thresholds`) makes a gate PASS **a
  property of the method** rather than of how many evaluations the wall clock bought. The floor-only twin
  control — same seed, budget, machine and floor, only the raw fence removed — lands 5.4% past the spectral
  cap. The fence is binding, not slack, and the un-gated metrics are where the payment shows.
- The current gate preset `assets/presets/fitted-c4-mayfly.json` was produced by this constrained recipe.

- [x] Establish whether the constrained+gated recipe beats sweep sample #17 on `decay-v1` by a margin that
      survives across seeds and machines. Two seeds on one machine is not a distribution, and the gains
      measured so far (0.0024 and 0.0139) are real but small.
  - **Constrain against the seed you started from**, not against the pass baseline. A run with the floor at
    the pass baseline reached a better `decay-v1` and failed the gate on `spectral_rmse_db`.
  - Promoting a result means replacing the tracked gate baseline preset **and** re-baselining
    `assets/thresholds/c4.json` against it — a separate change with its own evidence requirements, which must
    not ride along with a commit that builds tooling.

### 4.3 Inharmonicity pass

- [x] Give the pass leverage at C4, or retire it on the evidence. It is marginally **negative** (legacy score
      0.5214 → 0.5234) and leaves partial-frequency RMSE unmoved at 36.6 cents. Its three knobs
      (`per_note.*.inharmonicity`, `per_note.*.strike_position`, `unison_detune_scale`) cannot close a
      ~37-cent gap at C4 with their current bounds and scaling; that is the blocker
      (`per_note.*.inharmonicity` is searched over `[0, 0.6]` in `cmd/piano-fit/knobs.go`, and
      `assets/presets/default.json` already sits at 0.6 for note 60). Because it does not help, the
      `attack` → `inharmonicity` chain that `just fit-c4-passes` produces is slightly worse than the attack
      pass alone.

### 4.4 IR selection

- [x] Compare both fitted rooms against the existing rooms on multiple notes before selecting the default. The two comparison WAVs under `assets/ir/fitted/` are now included in the repository file set.

### 4.5 Shared global priors for modal fitting

- [x] Define a register-wise prior parameterization for mode gain/damping
- [x] Fit per-note deviations against the priors to cut parameter count
- [x] Verify fit quality does not regress against the current per-note profiles

### 4.6 Calibrate the physical coupling knobs

- [x] Define and exercise a multi-note calibration workflow for `coupling_amount`, harmonic falloff, detune sigma, distance exponent and maximum neighbours.

### 4.7 Offline fitting helpers (approved)

- [x] Helper that fits decay times from recordings to loss parameters
- [x] Helper that fits inharmonicity targets from recordings to dispersion
- [x] CLI entrypoint wiring both helpers with reproducible output artifacts
- [x] Document the workflow alongside the existing fitting tools

### 4.8 Prepare the search for the full run

The optimizer is fit to run 4.9; the objective, not the search, is what to fix first
(`docs/optimizer-audit.md`).

- [x] Re-measure spectral saturation once group 1 has landed. At the audit the winner was pinned at the clamp
      under `attack-v1`, `decay-v1` and `legacy-v1` alike, so a fifth to a third of the weight carried no
      gradient. If the spectral term comes back inside its norm, the search has more signal than anything
      measured so far, and the round-length and warm-start items are worth re-testing against it.
- [x] Correct round accounting and repeat the matrix. `TestRoundBudgetIncludesInitializationAndOffspring` verifies initialization, crossover, mutants and elite evaluations.
- [x] Use `--mayfly-warm-start` for the joint IR fit (stage 4 below). It was the largest single win measured
      there (0.513 → 0.494).

### 4.9 Re-run the full optimization pipeline

Deliberately the last planned pipeline replay before targeted follow-up. Running it before the renderer, parameter surface, core profile, individual
passes, body-IR selection and coupling calibration above are settled would produce presets that immediately need
another full run. The commands are in `docs/optimization-workflow.md`.

- [x] Stage 1: piano,mix with new hammer noise + level fix
- [x] Stage 2: body-ir,mix with Kirchhoff plate modes
- [x] Stage 3: piano,mix re-tune
- [x] Stage 4: joint optimization
- [ ] Target: `legacy-v1` score < 0.25 and spectral RMSE < 10 dB. The gate preset now measures 0.4837
      and 28.25 dB; older, lower numbers come from an earlier renderer and metric generation and do not compare.

**Done when:** `modal-calibrated.json` is re-fitted with the norm corpus re-derived alongside it, the sustain
pass either ships behind the gate or is retired on evidence, the inharmonicity pass has leverage or is retired, a
default synthetic IR is selected on multi-note validation, coupling strength can be calibrated from multi-note
recordings, and the four-stage pipeline has been re-run with C4 distance and its sub-metrics stable across the
changes.


### 4.10 Attribute the remaining C4 spectral error

Start with the shipped gate preset and the constrained stage-3 candidate from the December replay. Recreate
that candidate from the documented recipe if the local artifacts are unavailable. Keep the current
48 kHz C4 gate inputs, preset and thresholds unchanged.

- [x] Add a reproducible diagnostic that reports contributions to the existing spectral metric by time
      window (attack, sustain, and post-release) and frequency band. Use the same alignment, weighting and
      denominator as the gate; squared contributions must sum back to the full-spectrum result. Keep
      pre-/post-22.05 kHz bins separate to distinguish the reference bandwidth from the audible-band gap.
- [x] Run paired, level-matched comparisons of the two presets. For dominant cells, inspect partial
      frequencies and levels, and compare dry versus body/room output to separate string/excitation error
      from radiation-chain coloration. Use the archived replay split (17.59 dB below 22.05 kHz and
      13.65 dB above for unconstrained stage 3) as a cross-check, not an acceptance threshold.
- [x] Record the largest contributors, a reproducible command and the evidence for the first model
      hypothesis to test. No new fit or baseline promotion is needed to close this step.

**First listening hypothesis: the hammer impulse is too soft.** Start with the listener's observation on
the shipped C4 fit, not a change to the overall rise-time target. The fitted `hammer_contact_time_scale`
is about 1.58. Use `cmd/spectral-compare` for its existing 0–20 ms view, alongside listening; that view is
not the additive gate attribution above.

- [x] Render a small A/B set at MIDI 60, velocity 118 and 48 kHz: current contact time versus 1.0,
      first dry, then with body only and with body plus room. Keep every other parameter fixed, including
      attack-noise level/color and note timing. Save both unmodified WAVs for metrics and listening copies
      level-matched on the sustain so the onset is not normalized away. Listen and compare the first
      0–5 ms and 5–20 ms separately before changing the model.
- [x] If the existing render tools cannot export those paths with identical excitation and settings, add
      a small offline diagnostic command or flags that generate the six labeled WAVs plus a machine-readable
      onset report. Reuse the production render path; do not introduce new synthesis parameters or change
      any defaults for the diagnostic.

### 4.11 Test a targeted model change, then re-fit

Start after 4.10 identifies a dominant contributor. Change one mechanism at a time; don't broaden the
search or relax the gate to compensate for a renderer deficiency.

- [x] Choose one evidence-backed change (for example onset excitation, high-partial decay, or body
      response, depending on 4.10) and compare it with the unchanged renderer at fixed preset settings.
      Require a measurable improvement in the targeted time/band cell and in full-spectrum RMSE.
- [x] Re-fit the affected parameters with the same seeds and budget for control and candidate. Replay the
      exported candidate with resonance restored, check all five existing C4 limits with practical margin
      over rerun variability, and spot-check held-out pitches and velocities against the shipped model.
- [x] Record the comparison and keep the shipped preset unless the candidate passes the unchanged gate
      and improves both target metrics without a held-out regression. Keep 4.9 open until the original
      targets are actually met; treat any preset promotion or gate re-baseline as a separate review.

---

## 5. Performance and web/demo hardening

Nothing here is meant to change the rendered signal, so it is safe to run after the fits are in.

### 5.1 Non-uniform partitioned convolution

- [x] Small early partitions to cut convolver latency
- [x] Larger late partitions for throughput on long IRs
- [x] Correctness test against direct convolution at the existing error bound (relative 1e-05,
      `internal/convolution/convolver_test.go`)
- [x] Benchmark against the uniform scheme at equal IR length and block size. The baseline to beat is in
      BENCHMARKS.md: a one-second room IR costs 0.91 ms per 128-frame callback at partition 128 and 0.40 ms at
      a uniform 1024.

### 5.2 Web/demo compatibility

- [x] Keep the JS/WASM note + pedal API stable. `cmd/piano-wasm/export_contract_test.go` pins the export names
      against the `web/` call sites; what is missing is the behavioural half.
- [x] Verify no UI/playability regressions after the physical pedal semantics replaced the timer-based release.

### 5.3 Denormal flush on a fixed stride

- [x] Run `flushDenormalModes` on a fixed sample stride instead of once per `Process` call (or bound the
      supported block length), then un-skip `TestModalFlushSurvivesLongProcessCalls` in
      `piano/denormal_test.go`. The realtime path is unaffected, but a 48000-frame call costs about 2x per frame
      what a 128-frame call does. See "Denormal flush" in BENCHMARKS.md.


### 5.4 Extract the body and room convolver without changing the sound

The root `piano` package has 20 production Go files and 43 test files. Split along a dependency boundary,
not to reduce the file count. Do this as a separate mechanical change; it need not block 4.10 or 4.11.

- [x] Move the partitioned convolution implementation and its focused tests/benchmarks to
      `internal/convolution`. Keep the dependency one-way: the internal package processes audio blocks
      and never imports `piano`; preset policy, default-IR selection and engine routing stay in `piano`.
- [x] Keep existing public constructors, types and methods in `piano` source-compatible, and keep the
      JS/WASM contract unchanged. Leave engine-level integration tests in `piano` with the users of the API.
- [x] Compare pre/post stereo output for the shipped C4 fit and a representative pedal render, and run
      the existing convolver correctness, callback allocation, benchmark and WASM contract checks.
      Require unchanged render output and no material callback time or allocation regression.
- [x] Leave the engine, hammer, DWG/modal string models and sympathetic resonance together for now.
      Consider splitting another subsystem only after this extraction shows a concrete benefit.

**Done when:** convolver latency and throughput are decided by measurement rather than by one uniform partition
size, the web demo is verified against the current engine API with no playability regression, and the
convolver is independently testable without changes to sound, compatibility or realtime cost.

---

## 6. Polish (only after the core is solid)

Everything here is additive and none of it is a prerequisite for anything above.

- [x] **6.1** Add key-off / pedal noise (small synthesized bursts or tiny samples)
- [x] **6.2** Add an engine-side output limiter configurable through presets. The web layer retains its own limiter.


---

## 7. Offline physical-reference renderer

Keep the shipped DWG and low-CPU paths unchanged. Make this opt-in and measure render time; it does not
have to meet the realtime budget. Run the existing 4.10 diagnostics first. Compare each increment with the
same baseline and do not promote it just because it reduces one C4 metric. Physical-model reference:
[Chabassier, Chaigne & Joly, *Time domain simulation of a piano*, Part 1](https://www.numdam.org/articles/10.1051/m2an/2013136/).

### 7.1 Resolve hammer–string contact more finely

- [x] If the 4.10 dry comparison points to contact, compare the current integrator with local contact
      substeps (e.g. 2× and 4×) in the offline path. Exchange force and displacement consistently with the
      string model; aggregate the substep impulse back to the audio-rate update rather than merely
      oversampling the finished waveform.
- [x] Check convergence of contact duration, integrated force and initial partial energy at soft, medium
      and hard strikes. Listen to level-matched dry and full renders; inspect the first 0–5 ms and
      5–20 ms separately. Keep the existing attack-noise controls fixed and preserve the overall rise
      and decay. If the dry result is already convincing, defer this prototype and carry the evidence to 7.2.

### 7.2 Give the bridge and body a two-way coupling

- [x] Start with a passive, frequency-dependent bridge admittance for a small bank of soundboard modes.
      Feed string force into the bridge and return bridge motion to the string boundary. Test this against
      the existing forward body IR at matched level; avoid counting the same body modes again through that IR.
- [x] Verify stable energy decay at 44.1 and 48 kHz, including long pedal-down tails. Compare beating,
      partial decay slopes and near/far frequency-band energy across low, middle and high registers.
      Keep room radiation outside the feedback path.
- [ ] Validate near-/far-note energy transfer directly against matched recordings with the receiving keys
      silently held versus damped. The isolated-note band measurements cannot establish this.

### 7.3 Evaluate a second transverse string polarization

- [x] Only if 7.2 leaves a repeatable late-decay mismatch, prototype a second polarization on one
      note or unison group. Couple the two directions at the bridge; identify independent decay rates
      against isolated recordings rather than fitting both directions from the C4 aggregate score alone.
- [x] Compare against the one-polarization bridge model on held-out notes and strikes. Expand past the
      prototype only if the late tail or beating improves audibly and measurably.

**Acceptance:** a reproducible offline A/B harness with fixed and fitted comparisons, listening WAVs,
held-out notes/velocities, per-stage measurements and render-time factors. Keep the existing engine,
presets and C4 gate as the shipping baseline. Record failed hypotheses as well as improvements.

---

## Later / revisit when

Not scheduled. Each entry names what would bring it back.

- **Upstream SIMD.** Revisit the direct `algo-vecmath` dependency if `algo-dsp` ships its modal oscillator
  layer (its Phase 41), or if `VEC-306` (arm64 NEON `RotateDecay*`) is really implemented and arm64 becomes a
  target. Until then arm64 runs the generic scalar kernel and gets no SIMD gain.
- **Bringing the two cores together.** Their distance is dominated by the DWG excitation, which fills only
  4–25% of the delay line. Closing it needs a distributed excitation or a loop filter with real bandwidth.
  Either one changes the sound and belongs in group 1 if picked up.
- **Double decay in the modal core.** Not observable there because notes decay 9–15 times per unison beat
  cycle. That is a modal decay-rate question, not a coupling one.
- **Modal crossfeed residual.** Whole-render energy stays within 0.9995–1.0073x of the uncoupled render. It
  is bounded by test, not by construction, because Jensen's inequality does not close on modal state.
