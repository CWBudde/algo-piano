# Meta Upright C4 diagnosis

Run `go run ./cmd/studies strikecheck compare LISTEN_DIR` on the existing private
shared soundboard comparison. The command reads mono 48 kHz PCM16 clips named
`MIDI-VELOCITY-source.wav` and `MIDI-VELOCITY-STAGE-SOLVER.wav`. Keep clips local.
The analysis uses six pilot keys and four nominal velocities, no reserved keys.

## Where the error changed

After matching the first 200 ms RMS, compare the bridge and shared board
stages with the recording. Use 4096-sample Hann frames every 2048 samples
in the first second, below 12 kHz. Positive changes mean more error.

| C4 velocity | Modal change | DWG change |
| ----------: | -----------: | ---------: |
|          32 |     −0.02822 |   −0.02843 |
|          56 |     −0.00551 |   −0.00454 |
|          80 |     +0.07983 |   +0.08070 |
|         127 |     +0.04407 |   +0.04428 |

All eight deltas match the original floating-point scores within 0.00001.
The printed bands are remainder followed by H1 through H6, with boundaries
halfway between nominal harmonics. For each frame, divide each band's change
in squared residual by the sum of both residual norms and the reference norm.
This partitions the unsquared relative error exactly, including improvements.

At velocity 80, bridge strength was zero, the fitted C4 used one wire, and
the local board (template 7) used a 6 kHz low-pass and resonance weight 0.35.
The pooled board uses a 1.2 kHz low-pass and weight 3 at 263 Hz, close to C4.
This favors the fundamental after level matching. The filter is static within
the strike. It shifts spectral balance while the underlying decay mismatch
persists. The pooling, filter family and training objective changed together.

| DWG frames (zero based) | Mean change | Contribution over 22 frames |
| ----------------------- | ----------: | --------------------------: |
| 0–1                     |    +0.06674 |                    +0.00607 |
| 2–4                     |    −0.03507 |                    −0.00478 |
| 5–11                    |    +0.02823 |                    +0.00898 |
| 12–21                   |    +0.15495 |                    +0.07043 |

The last ten frames start at 512–896 ms and account for 87% of the net
regression. In those frames the fundamental alone adds 0.08530 to the
late mean. The table shows integrated band levels relative to the source.

| Partial | Bridge (dB) | Shared board (dB) |
| ------- | ----------: | ----------------: |
| H1      |       +1.05 |             +3.04 |
| H2      |       −2.38 |             −2.96 |
| H3      |       −4.44 |             −7.71 |
| H4      |       +5.04 |             −2.76 |
| H5      |       +0.86 |            −10.22 |
| H6      |       −6.18 |            −14.02 |

The subsequent hammer change recovers 0.00522 overall in DWG. For listening,
select C4 at 80, switch Bridge and Board during the second half of the first
second, then check Source and Hammer. Repeat at 32 where the score improved.
Preference remains open.

## Decay and beating

Demodulate each nominal partial with a 200 ms Hann window at 50 ms steps.
Fit a line to the log amplitude at centers from 200 to 1000 ms. Ripple is
the RMS departure from that line. Values below are loss in dB/s and ripple
in dB for C4 at 80, using the final hammer stage.

| Partial |    Recording |        Modal |          DWG |
| ------- | -----------: | -----------: | -----------: |
| H1      | 25.89 / 1.20 | 23.42 / 0.02 | 23.42 / 0.02 |
| H2      | 26.10 / 0.85 | 23.37 / 0.00 | 23.41 / 0.00 |
| H3      | 18.72 / 1.21 | 23.37 / 0.00 | 23.46 / 0.00 |
| H4      |  5.29 / 4.24 | 23.37 / 0.00 | 23.53 / 0.00 |

H4 fluctuates strongly, so its slope is a poor summary. These are effective
partial levels. Nearby resonances, noise and multiple strings can all affect them.

Across 24 strikes per rendering, screen H1–H4 for two decaying components
by fitting a complex second-order recurrence at 100 ms lag over centers
200–1900 ms. Require a 0.6–5 Hz split and losses between 0 and 50 dB/s.
Trim 300 ms from either end separately and require each frequency and loss
to remain within 0.12 Hz and 3 dB/s of the full estimate. These exploratory
thresholds and the ±5 Hz unambiguous offset range limit sensitivity.

The synthetic test recovers a 1.4 Hz pair with unequal decay and rejects a
single tone. Only synthesized E2 at velocity 32 passes the screen in both
solvers, with H3 and H4 splits of 0.854 and 1.139 Hz and losses around
6.8 dB/s. None of the 96 source tracks passes. This leaves individual wire
tuning, damping and realistic beating unresolved. A two-second mixed recording
cannot establish the absence of beating from this result.
