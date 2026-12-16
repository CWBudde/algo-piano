# Yamaha C3 DWG approved joint fit

[Open the local A/B player](../../../../out/dwg-joint/listen.html) for the Prelude and four held notes. Keep the four WAV files alongside the player. A uses the previous full-range bank from Git revision `dfc1900`. B uses [the joint fit](dwg-yamaha-c3.json.gz). Only C4–B5 changed. The other 64 keys match the original exactly. This bank works with the existing DWG engine. B is now the [native and web default](../../full-range/banks/dwg-yamaha-c3.json.gz). See the [F4 and E5 study](focus.md) for subsequent experiments outside the default bank.

The Prelude uses the project's 38.2-second MIDI performance and full keyboard, including pedal. The isolated sequence plays E♭4, F4, A4 and E5 at velocity 80 for five seconds each, with a final 50 ms fade and a quarter-second gap. Each dry mono file uses one constant gain. All four measured −22.0 LUFS, with true peaks at or below −2.2 dBTP. Switching preserves playback position. The listener preferred B.

## Results

[Per-strike measurements](measures.csv) cover 24 notes × velocities 32, 80 and 127. The source is the [prepared Headroom Piano set](../../full-range/README.md#headroom-piano-yamaha-c3) by Bengt Nilsson, SFZ mapping by kinwie, CC BY 4.0. Some keys share recordings through transposition. The four test times were withheld from the incremental optimization on these recordings. They measure interpolation and short extrapolation, with no independent recording or unseen velocity claim.

| Mean error across 72 strikes | Previous | Joint fit | Strikes improved |
|---|---:|---:|---:|
| Attack spectral distance | 0.1783 | 0.1720 | 46 |
| 0–2 s spectral distance | 0.2539 | 0.2308 | 46 |
| 1–2 s level, dB | 1.53 | 1.26 | 50 |
| Test level, dB | 13.24 | 7.42 | 67 |
| Test partials, dB | 13.99 | 8.80 | 68 |
| Three-second level, dB | 9.11 | 5.62 | 58 |

Level and partial errors are mean absolute dB differences. The CSV's final column is signed, model minus recording. Test level improved by 44% on average. Five strikes worsened by up to 0.20 dB averaged over test times. Specific moments still diverge. At three seconds D5 velocity 127 went from 5.08 to 10.44 dB too loud. G5 and A5 still fade much too quickly. At velocity 80 their deficits are 12.54 and 12.47 dB at that point. Check for timbre changes as well as extra sustain.

## Fitting and verification

[The optimizer](../../../../internal/study/decay/fit.go) runs a damped Gauss–Newton search with the actual Go renderer. Each key has nine shared parameters for the three frequencies, scalar losses and one-pole damping terms. Each velocity adds 12 coefficients for the real and imaginary excitation of the first two partials on each string. Higher orders retain the original forces. The frequency shift is limited to ±0.20 Hz per string. Rotation is recomputed for velocity interpolation. The original key remains eligible throughout.

* Fit times are 2, 2.8, 3.5 and 4.5 s. Test times are 2.4, 3, 4 and 4.9 s. The [survey](../../../../internal/study/decay/survey.go) supplies tonal gating, 100 ms RMS and 200 ms stretched harmonic bands relative to the first 100 ms. The first six partials contribute when reliable and at least −58 dB. The training residual saturates smoothly near deep beat nulls.
* Spectral distances use the [loss study](../loss.md) normalization. The hard checks apply separately to every velocity. They allow at most 0.28 dB attack level change, 0.010 and 0.025 increases in attack and two-second spectral distance, and 0.50 dB increase in 1–2 s error. Training level and partial errors can worsen by at most 0.35 and 0.70 dB. The maximum measured early spectral increases were 0.0092 and 0.0209 or less.
* [Calibration and replay](../../../../internal/study/decay/fit.go) checked all 127 velocities on each fitted key at 44.1 and 48 kHz. Maximum initial RMS deviation was below 0.00003 dB, with strictly increasing velocity levels. Eight-second holds at eight velocities per key and rate passed peak and late-energy checks. The [full-keyboard test](../../../../internal/study/decay/playback.go) passed repeat, pedal and release checks at both rates.

## Kawai controls and second polarization

No Kawai bank was exported. The three-string search changed mean test level error on Kawai F4 from 14.07 to 14.08 dB, A4 from 3.67 to 3.22 and E5 from 2.67 to 2.58. E5 excludes the unreliable soft layer. F4 retains only two test times for its soft layer. The late F4 resurgence remains unresolved.

The [experimental overlay](../../../../internal/study/decay/axis.go) couples a second direction of vibration at 0.45/s with a tenth of each string's scalar loss. Both directions share filter shapes. We repeated the joint optimization from the original settings with the same checks. On Yamaha F4, test level error fell from 12.62 dB stock to 8.87 with three strings and 3.74 with the additional polarization. On E5 the corresponding errors were 15.93, 6.10 and 3.14 dB. The Kawai F4 search retained stock. The two successful experiments were replayed on isolated notes only. They are excluded from B. Keyboard-wide interactions, release behavior and CPU cost would need testing before adoption.

## Reproduction

From the repository root use Git history including `dfc1900`, Go and FFmpeg. Set YAMAHA and KAWAI to absolute paths to the respective prepared WAV directories as described in the [survey](../README.md). Use a fresh listening destination. The commands leave the bank and CSV in the printed scratch directory.

```sh
export GOMAXPROCS=3
D=$(mktemp -d "$HOME/.cache/dwg-fit.XXXXXXXX")
echo "$D"
export GOTMPDIR="$D"
ln -s "$YAMAHA" "$D/yamaha-c3"
ln -s "$KAWAI" "$D/kawai-grand"
. scripts/studies.sh "$D"
bash scripts/steinway-physical/globalfit/build.sh "$D"
DWG_TEST_DIR="$D" go test ./internal/study/decay
seq 60 83 | xargs -P 4 -I @ "$STUDIES" decay fit "$D" yamaha-c3 @ 10
for n in 65 69 76; do "$STUDIES" decay fit "$D" kawai-grand "$n" 10; done
"$STUDIES" decay verify "$D" $(seq 60 83)
"$STUDIES" decay verify "$D"
"$STUDIES" decay compare "$D" "$D/listen"
"$STUDIES" decay axis "$D"
"$STUDIES" decay axis "$D" kawai-grand 65
for n in 65 76; do "$STUDIES" decay axis "$D" yamaha-c3 "$n"; done
```
