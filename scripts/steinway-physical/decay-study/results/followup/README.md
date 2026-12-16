# Yamaha C3 DWG follow-up

Keep the approved bank in playback. The revised fit improves the nine long notes and most targeted transitions. Full sustain leaves very little CPU margin on this machine. These are measurements only. No listening comparison was made.

The [parameters](parameters.json.gz) contain all 54 study overrides relative to the approved bank, including 45 keys with a second polarization. The prior [42-key study](../keyboard/README.md) remains intact. The approved, prior and revised columns in the CSVs refer to these three configurations. The full-keyboard logs call the revised setup refined.

## Decay and neighboring keys

Mean absolute error in dB relative to the mapped Yamaha recordings, giving equal weight to each key or boundary. Smaller values mean closer agreement.

| Set | Approved | Prior | Revised |
|---|---:|---:|---:|
| Nine long keys | 9.05 | 9.05 | 7.41 |
| All 22 changed keys | 10.36 | 7.52 | 6.08 |
| Nine previously worsened transitions | 3.91 | 5.09 | 4.07 |
| All 30 affected transitions | 6.72 | 5.47 | 4.68 |

All nine long keys improved between 2 and 8 seconds with ordinary damping. D1, D♯1 and E1 needed more loss on one string. F1, F♯1, F2, F♯2, G2 and G3 benefited from a uniform increase. G2 and F♯2 still have errors of 12.13 and 11.49 dB. F2, G2 and G3 worsened in the 10–12 second check. The changes do not reproduce the entire trajectory.

[Key results](keys.csv) and [strike results](strikes.csv) show 19 of 22 changed keys and 56 of 66 strikes improving against the prior fit. C♯5, E5 and F♯5 gave up 0.03, 0.15 and 0.26 dB respectively. The earlier F4 fit remains. On C♯6, settings reducing early error also increased late error too much to pass the selection criteria. Its 0.2–1 second error remains 2.17 dB against 0.77 dB in the approved bank.

[Pair results](pairs.csv) show seven of the nine flagged boundaries improved against the prior study. F♯4–G4 and B5–C6 remained unchanged. Six of the nine still have higher errors than in the approved bank. F♯5–G5 improved from 7.53 to 4.62 dB, C♯4–D4 from 8.63 to 7.13 and D♯5–E5 from 4.42 to 3.39. Across all affected boundaries 23 improved and seven got worse by at most 0.44 dB. F♯3 was included after an initial F3 change worsened the next boundary. E6 was included specifically to check the D♯6–E6 jump despite insufficient late coverage in the earlier screening. Treat this result as tentative because the pair has only six common evaluation frames.

The search used the [earlier study's](../keyboard/README.md) mapped, uncropped references, tonal masks and alternating 200 ms frames between 2 and 8 seconds. The score also considers 8–10 seconds, early levels, velocity differences, and errors in adjacent-note contrasts. The [search](../../../../../internal/study/decay/keyboard.go) tries individual and uniform loss changes for long keys and local exchange and loss changes around the affected boundaries. [Joint selection](../../../../../internal/study/decay/keyboard.go) constrains regressions relative to the two baselines. As the earlier results informed which notes to revisit, the evaluation frames are diagnostic, not independent validation. Blank fields mean missing or unmeasured data. The 10–12 second columns compare against the approved bank only.

## Full instrument

[Calibration checks](checks.csv) cover the 22 newly changed keys at 44.1 and 48 kHz. All 127 attack levels increased monotonically, and 12-second holds across eight velocities passed the peak and tail checks. The remaining overrides retain their earlier calibrations.

[Pedal measurements](pedal.csv) cover three eight-note groups at two sample rates, with the pedal up, half down and fully down. The test checks auxiliary damper position, release and repeated strikes with all 88 keys loaded. All 54 cases passed. In the revised bank the loudest 400–600 ms post-release window measured −68.43 dB relative to the opening 200 ms. After repeated strikes the loudest release was −61.43 dB. Peak magnitude stayed below 0.557. The [Go overlay](../../../../../internal/study/decay/playback.go) links both directions to the damper and retains per-key coupling across reset and independent retrigger tails.

[Native CPU results](cpu.csv) show median milliseconds per 128 stereo frames at 48 kHz. Each cell represents three runs of 300 blocks on a Ryzen 5 4600H, with resonance enabled, room mix and limiter off. The timed loop excludes note-on and setup. It allocated zero bytes per block.

| Struck | Pedal | Active groups | Approved | Prior | Revised |
|---:|---|---:|---:|---:|---:|
| 2 | Up | 26 | 0.417 | 0.772 | 0.789 |
| 8 | Up | 44 | 0.829 | 1.187 | 1.230 |
| 16 | Up | 53 | 1.082 | 1.489 | 1.599 |
| 24 | Up | 76 | 1.753 | 2.330 | 2.066 |
| 2 | Down | 88 | 1.869 | 2.305 | 2.411 |
| 8 | Down | 88 | 1.814 | 2.670 | 2.482 |
| 16 | Down | 88 | 1.892 | 2.556 | 2.425 |
| 24 | Down | 88 | 1.951 | 2.419 | 2.560 |

The deadline is 2.667 ms. The revised pedal-down medians use 90–96% of that budget. One eight-note run averaged 2.949 ms. Sympathetic resonance activates unstruck groups, explaining why even two played notes can be expensive. These local runs were under system load and measure throughput, not callback jitter or browser performance. The run over budget indicates a risk of audio glitches. No actual dropout was measured.

## Reproduction

Use the [previous study's setup](../keyboard/README.md) through the variable overlay build with a fresh scratch directory. Then run from the project root.

```sh
set -e
for step in keyboard-survey follow-sweep follow-select keyboard-overlay; do
  "$STUDIES" decay "$step" "$D"
done
go test -c -tags asm -overlay="$D/keyboard.json" -o "$D/keyboard.test" ./piano
for mode in approved prior refined; do
  ONLY="$mode" "$D/keyboard.test" -test.run '^TestKeyboardRelease$' -test.parallel 2 -test.v > "$D/$mode.log"
done
for pedal in up down; do
  PEDAL="$pedal" "$D/keyboard.test" -test.run '^$' -test.bench '^BenchmarkKeyboard$' -test.benchtime 300x -test.count 3 > "$D/$pedal.log"
done
"$STUDIES" decay follow-report "$D"
```

The report and fitted overrides appear under the scratch follow directory.
