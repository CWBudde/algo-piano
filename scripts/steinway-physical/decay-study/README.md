# Why held notes fade too soon in the fitted waveguides

The measurements below predate the [approved joint fit](results/README.md), now the Yamaha C3 DWG default. See the [F4 and E5 follow-up](results/focus.md) for subsequent experiments.

## Current Yamaha C3 performance baseline

Use [secondary SIMD](results/secondary/README.md) for comparisons with the experimental two-axis DWG. This includes primary SIMD and buffer reuse. The [cached sympathetic tap](results/injection/README.md) remains a separate experiment because native deadline misses increased despite a small average gain. The [combined CPU profile](results/combined-profile/README.md) explains why the secondary filters were targeted.

Run the one-minute native and muted browser checks sequentially from the repository root with the following command.

```sh
bash scripts/steinway-physical/decay-study/baseline.sh
```

Use amd64 Go with experimental SIMD support, wat2wasm, Node, Playwright and Chromium. Set NODE_PATH and CHROME as needed. The script needs local Git history through 19b74d9 to reproduce the original strike settings. It checks both channels against the recorded hashes, prints deadline counts and removes its scratch directory. The approved bank and current playback defaults are unchanged.

## Original decay study

**Original assessment.** The Yamaha C3 needs a much slower late decay in C4–B5 while retaining the first two seconds. Kawai needs more selective work. Several notes already last too long, and some recordings dip and swell again. A global increase in sustain would make those errors worse.

## What the recordings tell us

[The survey](../../../internal/study/decay/survey.go) rendered isolated held keys through the Go DWG at 48 kHz, velocities 32, 80 and 127. We compared each 100 ms RMS level to the first 100 ms of the same signal. At three seconds, only the reference determines eligibility. [The tonal gate](../../../internal/study/mx100a/decay.go) checks for energy around stretched partials above neighboring bands, rejects weak or truncated frames and stops tracking a partial after two consecutive misses. Synthetic notes remain in the score even if they fade into silence.

| Piano, C4–B5 | Usable at 3 s | Mean absolute error, dB | Over 3 dB too quiet / too loud | Early recording / DWG, dB/s | Late recording / DWG, dB/s |
|---|---:|---:|---:|---:|---:|
| Yamaha C3 | 72 | 9.11 | 57 / 2 | 11.90 / 11.90 | 3.39 / 10.21 |
| Yamaha C5 (Salamander) | 67 | 7.50 | 36 / 4 | 15.71 / 16.01 | 3.35 / 9.15 |
| Meta Upright | 69 | 8.39 | 40 / 12 | 11.96 / 12.65 | 3.24 / 8.09 |
| Steinway | 72 | 5.08 | 42 / 9 | 10.81 / 11.08 | 3.67 / 7.68 |
| Kawai Grand | 62 | 5.21 | 16 / 19 | 9.87 / 9.36 | 3.69 / 5.56 |

Rates are median drops from 0.5 to 1.5 s and 2.4 to 4 s on the same eligible strikes within each piano (72, 66, 68, 72, 55 respectively). These are descriptive rates. Beating can reverse the local slope. The comparison uses the original fitting recordings and includes resampled keys. Strikes are correlated.

* On the C3, directly recorded pitches alone miss by 8.30 dB at three seconds, versus 9.52 dB on shifted pitches. Even the 62 strikes still within 40 dB of their initial level miss by 8.99 dB. Short samples and transposition cannot explain the bulk of the deficit.
* Kawai D5 at three seconds is 0.8 dB too quiet at velocity 80 and 16.0 dB too loud at 127. The latter recording is already 42 dB down. Kawai F4 at 80 instead has a strong late revival. This is a reason to check partial beating and velocity separately.
* On C3, mean absolute error across C4–B5 rises from 3.29 dB at two seconds to 16.09 at four and 22.01 at 4.9. All 72 strikes remain usable. Kawai rises from 2.53 to 7.25 and 8.81, with 68, 55 and 47 usable respectively. Later Kawai values describe a changing subset.

| Register | Yamaha C3 at 3 s | Original Kawai at 3 s | Extended Kawai at 3 s |
|---|---:|---:|---:|
| A0–B2 | 3.84 (81) | 4.54 (78) | 2.00 (78) |
| C3–B3 | 1.95 (36) | 3.90 (35) | 2.52 (35) |
| C4–B5 | 9.11 (72) | 5.68 (62) | 5.21 (62) |
| C6–C8 | 8.08 (15) | 10.33 (7) | 10.11 (7) |

Values are mean absolute dB error with usable counts in parentheses. The top register has too few reliable late observations for general conclusions. The [extended Kawai fit](../../kawai-dwg/README.md) mainly helped the lower registers here. It changed several things together, so this comparison cannot isolate window length.

## What a longer fitting window buys

[Capacity analysis](../../../internal/study/decay/survey.go) fits simple corrections to **measured dB errors**, without rendering a modified piano. It asks which shapes describe the missing decay. The corrections can add energy and have no guarantee of physical realizability. Least squares uses the remaining observation times through 2 or 5 seconds. Each cell reports early / late mean absolute error on withheld frames at 0.35, 0.75, 1.5 s / 2.4, 3, 4, 4.9 s. These are interpolations and short extrapolations on known recordings. The same key shares its correction across velocities except in the last row.

| C4–B5 envelope correction | Yamaha C3 | Kawai |
|---|---:|---:|
| Current | 1.10 / 13.24 | 1.42 / 6.11 |
| One slope from 150 ms, fitted through 2 s | 1.40 / 12.62 | 1.50 / 6.16 |
| One slope, through 5 s | 2.97 / 4.98 | 1.98 / 4.52 |
| Change slope at 1 s, through 5 s | 1.50 / 3.68 | 1.61 / 4.29 |
| Change slope at 1 s, separate velocities | 1.57 / 3.55 | 1.66 / 3.74 |

The same two-slope correction shared across velocities reduces late error from 7.08 to 3.03 on Steinway, 11.63 to 2.76 on C5 and 9.49 to 2.81 on Meta. The 1 s breakpoint is a diagnostic choice. It provides no evidence for switching a physical filter abruptly at that time.

We also tracked the first six partials relative to their own 350 ms values. At that anchor the recording had to exceed −35 dB and the model −45 dB relative to initial broadband level. Reference bands had to remain measurable at 2, 2.8 and 3.5 s. This selects 215 Yamaha and 153 Kawai strike-partials, with 795 and 567 usable late observations. Model bands include all in-band power, while the reference subtracts estimated local background. Treat very large errors as evidence of missing band energy, with limited precision near the numerical floor.

| Correction shared across velocities | C3 late partial error | Kawai late partial error |
|---|---:|---:|
| Current | 15.74 | 7.95 |
| Common slope | 7.67 | 5.86 |
| Common plus smooth frequency tilt, f²/(1+f²) for f in kHz | 6.02 | 5.28 |
| Separate slope per partial | 5.34 | 4.82 |
| Two slopes shared by all partials | 7.31 | 5.71 |
| Two slopes per partial | 4.42 | 4.61 |

Frequency selectivity matters even after allowing the overall note to decay more slowly. A correct broadband level can conceal the wrong tone color.

## What the actual engine can recover

Each test below uses its own notes, reference gate and normalization. Compare changes within each test. All are dry, isolated 48 kHz measurements. No listening judgments, full-keyboard pedal interactions or independent recordings were evaluated.

* [String losses](loss.md) on nine keys per instrument. With strikes fixed, fitting the loud and quiet layers through 3.5 s reduced 3.5–5 s error at velocity 80 from 14.36 to 12.70 dB on Yamaha and 5.45 to 5.31 on Kawai. Most Yamaha benefit came from a common loss change. Independent rates, poles and shelves added little in this local search. Early quality limits were exceeded at the omitted velocity on five Yamaha keys and one Kawai key.
* [Strike amplitude and phase](excitation.md) on three keys. With loops fixed and 5% attack waveform variation allowed, late Yamaha error fell from 14.49 to 9.91 dB. Kawai stayed around 3 dB. Large attack changes bought little more.
* [Bridge and polarization](coupling.md) over 420 renders. The passive board barely changed sustain. Adding a slowly damped second direction of string motion improved Yamaha late error from 9.98 to 5.89 dB but disturbed early tone and level. Removing coupling hurt Kawai. Keep the existing defaults.

### Can a slower string work if we also change its excitation?

[Joint probe](../../../internal/study/decay/excitation.go) tested one string at a time at velocity 80. For each scalar loss above 0.30/s we tried 0.15/s, then jointly redistributed energy and phase across all 72 strike coefficients. We limited waveform error relative to stock to 5% over 200 ms. The objective used squared quarter-second dB errors through 3.5 s with six times the weight before 2 s. All six references passed the tonal gate throughout. Fresh Go renders supplied the scores below.

For each key the table shows the tried string with lowest 2–3.5 s level error after strike adjustment, excluding stock from selection. The last column uses later frames excluded from this optimization. The examples were selected to investigate failures and controls. They do not estimate average improvement.

| Note | String (1–3) | Spectral distance 0–2 s, stock → joint | MAE 1–2 s, dB | MAE 3.5–5 s, dB |
|---|---:|---:|---:|---:|
| Yamaha F4 | 2 | 0.123 → 0.789 | 0.42 → 2.78 | 20.41 → 6.64 |
| Yamaha A4 | 2 | 0.102 → 0.319 | 0.23 → 0.50 | 17.18 → 4.15 |
| Yamaha E5 | 3 | 0.295 → 0.326 | 3.12 → 0.40 | 26.63 → 7.38 |
| Kawai F4 | 1 | 0.248 → 0.338 | 0.52 → 0.57 | 25.98 → 7.66 |
| Kawai A4 | 3 | 0.292 → 0.756 | 0.85 → 2.83 | 1.33 → 4.75 |
| Kawai E5 | 3 | 0.290 → 0.949 | 1.54 → 2.08 | 2.21 → 14.21 |

All six exceed the separate loss study's 0.025 spectral deterioration limit. Yamaha F4 illustrates a selection failure. Slowing string 1 instead gives 0.278 spectral distance, 0.29 dB at 1–2 s and 1.08 dB at 3.5–5 s. A score focused on 2–3.5 s misses it. This is evidence for searching the existing model more carefully before adding another physical component. It does not establish that the current model can simultaneously meet all targets.

## Recommended next experiment

Start with Yamaha C3. Jointly fit strike, string rates, frequency-dependent loss and small unison tuning offsets to reliable individual partials and broadband levels through 5 s. Preserve stock as an option on every key. Check attack, spectrum and sustain through 2 s at each velocity, hold out time slices and test intermediate velocities. Include Kawai F4 as a dip-and-recovery test and A4/E5 as regression controls. Evaluate a second polarization only if the existing loops cannot pass those checks. Use level-matched listening before replacing any fit. The results here concern DWG only. They provide no reason to replace Compact or Modal banks.

## Reproduction

Use the repository Go toolchain and Git history containing the original Kawai bank at 8f7b69f. From the repository root, set YAMAHA and KAWAI to the prepared [full-range source directories](../full-range/README.md) with I21-0.wav through I108-2.wav. The survey uses the pitch and reliability functions in [the MX100A study](../../pnc-study/mx100a/). All generated data stay in scratch.

```sh
D=$(mktemp -d "$HOME/.cache/dwg-impact.XXXXXXXX")
export GOTMPDIR="$D"
ln -s "$YAMAHA" "$D/yamaha-c3"
ln -s "$KAWAI" "$D/kawai-grand"
. scripts/studies.sh "$D"
bash scripts/steinway-physical/globalfit/build.sh "$D"
"$STUDIES" decay survey "$D"
"$STUDIES" decay capacity "$D"
"$STUDIES" decay joint "$D"
```

For the other three instruments, supply matching files I60-0.wav through I83-2.wav under steinway, salamander and meta-upright inside the scratch directory. Append those three directory names to the capacity command. The linked experiment notes contain their separate invocations. Remove the temporary directory after reviewing results.
