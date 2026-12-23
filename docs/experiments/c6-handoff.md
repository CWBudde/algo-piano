# Steinway B physical model · C6 handoff

**23 December 2026.** Start from the [joint hammer and string fit](c6-joint.md).
The [velocity sweep](c6-excitation.md) explains why the subsequent
[two-partial fit](c6-dual.md) remains an experiment. The
[constrained calibration](c6-contrast.md), the
[shared hammer law](c6-law.md) for four treble keys, the
[prediction of omitted keys](c6-omit.md), the
[refit without wire heights](c6-refit.md), the
[test of the wire heights](wire-heights.md), the
[refit of the acoustic field](field-refit.md) and the
[search for the limits of the treble](treble-limits.md) have now been run.
None replaced the joint fit. The next experiment is proposed below and
has not been run. Playback is unchanged.

## Move to another computer

Copy the handoff directory privately. It contains a Git bundle of the
main branch, this handout, a checksum file and `c6-private-inputs.tar.gz`.
Keep the archive and extracted data outside Git. The archive contains
prepared recording data and fitted parameters. The Git bundle alone
is enough to check the published numerical tables.

Use a Unix shell, Git and Go 1.25 or newer. The reference run used Go
1.26.8 on Linux amd64. Go needs access to its module dependencies on
the first build. Use a fresh checkout. Start in the copied directory
and keep the same shell through the checks.

```sh
set -e
TRANSFER=$(pwd -P)
shasum -a 256 -c SHA256SUMS
git clone -b main "$TRANSFER/algo-piano.bundle" algo-piano
cd algo-piano
git log -1 --oneline
go version
go mod download
```

The clone's origin points to the local bundle. No connection to a fitting
server is needed. If you already have this commit, set `TRANSFER` to the
absolute path of the copied directory and start at the repository root.

## Check the results without private inputs

```sh
unset FIELD_RUN IOWA_DIR
go test -count=1 ./internal/study/prediction/... ./cmd/studies/...
cd internal/study/prediction
for study in c6-{joint,partial,dual,excitation,contrast,law,omit,refit} wire-heights field-refit treble-limits; do
  go run ../../../cmd/studies prediction "$study-report" "$study-study"
done
```

Expect a `Verified` line for each of the eleven archives. An older bundle may lack the
last ones. These checks
recompute the reports from tracked measurements. The private physical
simulations skip when `FIELD_RUN` is unset.

## Replay the velocity sweep

Stay in `internal/study/prediction`. Run this block in a subshell so
subsequent general test runs cannot accidentally start offline fits.
Each run gets a new directory. Keep the original archive intact.

```sh
(
  set -e
  FIELD_RUN=$(mktemp -d /tmp/piano-c6.XXXXXXXX)
  export FIELD_RUN GOMAXPROCS=6 GOMEMLIMIT=1450MiB
  echo "$FIELD_RUN"
  tar -xzf "$TRANSFER/c6-private-inputs.tar.gz" -C "$FIELD_RUN"
  go test -count=1 -v -timeout 15m -run '^TestC6Excitation$' .
  go run ../../../cmd/studies prediction c6-excitation-report \
    "$FIELD_RUN/report" --export-from "$FIELD_RUN"
  diff -qr c6-excitation-study "$FIELD_RUN/report"
)
```

Expect `PASS`, a verified report and no diff on the reference platform.
Check for a skipped test if the run finishes instantly. If another CPU
or Go version produces differences, inspect the CSV values before
interpreting any numerical change. Keep the checked-in reference intact.

The 45 regular files in the private archive replace the original
machine-specific symlinks. Each row includes the inputs of earlier rows
when used for a replay.

| Study stage | Additional files | Count |
|---|---|---:|
| Field and contact | `input.gob`, `round-43.json`, `panel-balance-03.json`, `contacts.json`, three `combined-combined-<velocity>--1.json` | 7 |
| Hammer | `inverse-1.json` | 1 |
| Joint | `joint-c6-00.json` through `joint-c6-19.json` | 20 |
| Two-partial | `dual-c6--1.json` and `dual-c6-00.json` through `dual-c6-15.json` | 17 |

The first 28 files suffice to start a search from the joint winners.
All 45 suffice to rerun the [constrained calibration](c6-contrast.md#reproduction),
the [shared hammer law](c6-law.md#reproduction), the
[omitted-key study](c6-omit.md#reproduction), the
[refit](c6-refit.md#reproduction), the
[test of the wire heights](wire-heights.md#reproduction), the
[field refit](field-refit.md#reproduction) and the
[limits of the treble](treble-limits.md#reproduction). Each of the last four builds on the
results of the one before. The first two need about 77 and 84 hours of processor time.
The [separate stereo channel check](c6-partial.md#verification-and-reproduction)
requires FFmpeg and the three original Iowa C6 recordings in `IOWA_DIR`.
Those recordings are excluded and unnecessary for the replay above.

## What to check

The aim is one physical piano with a continuous response to hammer speed.
The Iowa Steinway B has three recorded dynamics on C6 (key 84). Commands
32, 80 and 127 represent pp, mf and ff. Their physical speeds are unknown.
Each split trains on two recordings and evaluates the third. The research
has already used this key repeatedly.

Work only on the 24 development keys: 25, 28, 31, 33, 39, 40, 43, 46, 50,
53, 57, 60, 62, 64, 67, 70, 73, 76, 81, 84, 88, 93, 98 and 101. Never
open the [eight reserved keys](campaign.md#reserved-keys), 30, 36, 52, 59,
69, 78, 86 and 94.

| Omitted velocity | Joint late H1 RMS | Two-partial late H1 RMS | Joint late H2 RMS | Two-partial late H2 RMS |
|---|---:|---:|---:|---:|
| 32 | 3.11 | 3.86 | 5.34 | 4.03 |
| 80 | 0.46 | 1.10 | 5.48 | 5.09 |
| 127 | 1.23 | 1.28 | 12.09 | 11.35 |

Errors in dB over 17 windows from 256 to 939 ms. H1 is the fundamental
and H2 the second partial. Lower is better. Mean omitted whole-note
distance worsened from **0.28698 to 0.30876** despite the H2 gains.

The fit omitting 80 reproduced most of the measured 80 → 127 rise in
late H2/H1 (12.21 of 12.86 dB). It also predicted −37.65 dB at 64.
Parts of the hammer force pulse cancel at H2 within each wire. There is
no recording at 64. Matched-speed tests implicate interacting stiffness
and felt loss. Changing the velocity mapping alone explained little.

The recordings do support a minimum. In the first window H2/H1 falls
14.8 dB from 32 to 80 and rises 10.3 dB to 127. The same fall and rise
occurs on [all five development keys from 84 up](c6-contrast.md#is-the-dip-a-property-of-the-piano)
and on none of the eight from 60 to 81. The depth between recordings
is unknown.

## What the constrained calibration showed

The first proposal here required late H1 on the training strikes to be
no worse than the joint fit. That fit is the best of 1,200 trials on exactly
this measure, so the limit left no room. None of the 134 feasible
two-partial trials met it. The run used a margin of 0.2 dB instead,
did not penalize dips and added the first-window ratio to the target.

| Over the omitted strikes | Distance | Late H1 RMS | Late H2 RMS |
|---|---:|---:|---:|
| Joint | 0.28698 | 1.95 | 8.26 |
| Two-partial | 0.30876 | 2.43 | 7.55 |
| Margin and ratio, stream 0 | 0.28665 | 1.93 | 7.75 |
| Margin and ratio, stream 1 | 0.29274 | 2.08 | 8.09 |

Both streams had to beat the joint fit. Only one did, by 0.1%. With
loud omitted the fit reproduced 40% of the fall from 32 to 80 although
both recordings were in its training set. Loud was also too dull on
keys 81 and 88 when omitted. The [felt evidence](felt-evidence.md) gives
no force scale or exponent for this piano, so it cannot narrow the search.

## What the shared hammer law showed

One force law and launch curve, smooth over keys 81, 84, 88 and 93,
failed the preset rule in all three streams. A control with a separate
hammer per key had the same search effort.

- **The shared law met the training limits in none of nine fits.** Most of the
  excess is level at C6. Part of that may come from the reference,
  which is each key's earlier hammer and not a measurement.
- **Wider bounds did not help with loud omitted.** Separate hammers
  got 0.384–0.389 against 0.382 for the existing fits.
- **The model can play loud but cannot infer it.** On 81, 84 and 88 the
  late H2/H1 error of the loud strike is 4–24 dB when omitted and
  0–3 dB when trained on. Two softer strikes do not determine it.
- **The old search bounds were too narrow.** Exponents now cover 1.5–4.5.
  2.0 is still preferred, in 21 of 36 separate winners.
- **The velocity check had a gap.** Fits a hair outside another limit
  skipped it. [Details](c6-law.md#a-gap-in-the-velocity-check).

## What the omitted keys showed

One smooth law trained on all dynamics of the neighbours predicted keys
88 and 84. Strings and acoustic field were the existing ones and have
heard pp and ff of the omitted key.

| Mean distance, three streams | 88 | 84 |
|---|---:|---:|
| Existing fit | 0.206 | 0.241 |
| Fitted to the key, no wire heights or face | 0.265 | 0.335–0.337 |
| Smooth law | 0.273–0.313 | 0.357–0.415 |
| Interpolated neighbours | 0.278–0.280 | 0.459–0.461 |

- **The preset rule failed.** The law beat interpolation in none of three
  streams on 88 and in two of three on 84.
- **Most of the loss is local regulation.** Unknown wire heights and hammer
  face cost more than the law itself. They may be real or may
  compensate for errors in the strings.
- **Keys 76, 81 and 88 almost share a law.** It ends 0.010–0.034 above the
  training limits but needs level steps of about 5–7 dB from 81 to 88.
- **The error at 93 is not in its hammer.** Keys 98 and 101 are worse.

## What the refit showed

Strings and hammer of 76, 81, 84 and 88 were refitted together, with equal
wire heights and an even face or with both free.

| Mean distance, three streams | Even | Free |
|---|---:|---:|
| 84, trained on all dynamics | 0.289–0.291 | 0.240–0.245 |
| 88, trained on all dynamics | 0.217–0.219 | 0.208–0.209 |
| All four keys, omitted strikes | 0.276–0.277 | 0.273–0.345 |

- **The parameters are unproven.** They improve the fit, mostly at pp. No stream
  predicts omitted strikes better by more than the range between streams.
  Do not use them in a prediction.
- **Part of their benefit was compensation.** Refitting the strings recovers about 85%
  of the loss on 88 and half on 84.
- **Their values are not stable.** They move by 0.45 of the search range in the
  median when another strike is omitted.
- **Two louder strikes do not determine them.** Free fits without pp
  miss it by up to 0.85.
- **All four existing C6 fits fail the new velocity check.** Their level falls by
  0.41–1.98 dB somewhere as the command rises.

## What the test of the wire heights showed

The same comparison on 64, 67, 70 and 73, always trained on pp and one
louder strike.

| Mean distance, three streams | Even | Free | Heights of another key |
|---|---:|---:|---:|
| Strikes in the training set | 0.221–0.223 | 0.203–0.207 | 0.218–0.219 |
| Omitted strikes | 0.266–0.272 | 0.272–0.280 | 0.271–0.282 |

- **Use equal heights and an even face in every prediction.** Free failed the
  preset rule. It was behind in two streams and level in the third.
- **This is no proof of equal heights.** On the four older keys free was ahead in the
  same comparison. Over all eight it is level in two of three streams.
- **The values are not shown to belong to the key.** Those of the own key are
  ahead of another key's by only 0.001–0.004 on training strikes.

## What the refit of the acoustic field showed

The field was refitted on the 13 keys from 60 up, with equal heights and an even face.

| Mean distance on omitted strikes, streams 0–2 | Present field | New field |
|---|---:|---:|
| All 13 keys | 0.350, 0.354, 0.347 | 0.346, 0.352, 0.353 |
| Keys 60 to 88 | 0.261, 0.265, 0.259 | 0.254, 0.260, 0.252 |
| Keys 93, 98 and 101 | 0.646, 0.652, 0.643 | 0.652, 0.660, 0.689 |

- **The preset rule failed. Keep the present field.** The new one loses on the top keys.
- **From 60 to 88 it is ahead in every stream.** We noticed that split after scoring.
- **No field of this kind fixes the top keys.** Gains for a single key remove less than 0.01 of
  0.58 in training.

## What limits the keys from 93 up

Two changes were tested on 93, 98 and 101 with a preset rule. Neither passed.

| Change of the omitted distance | 93 | 98 | 101 |
|---|---:|---:|---:|
| Soundboard with 393 free gains per key | −0.053 | −0.005 | −0.010 |
| Strings searched from anywhere | +0.018 | −0.020 | +0.013 |
| The same with a wider detuning, added later | +0.060 | −0.031 | −0.003 |

- **The later fundamental is the largest error at mf and ff.** It points to the string
  model.
- **D7 needs its wires about 17 cents apart.** Five of six fits agree, and so does an [older
  analysis](d7-modes.md). The search allowed 8.
- **A lower error is possible.** A recording at another loudness predicts mf and ff with
  0.40–0.58, the model with 0.59–0.72.
- **At pp on 98 and 101 much of the error may be background noise.**

## Proposed next experiment

Find out whether six resonances describe the top keys better than three, one per wire. Do
this before changing the string model.

1. Use 93, 98 and 101, with 88 as a control. Look only at the band around the fundamental, from
   the end of the hammer contact on.
2. Fit three and six decaying tones per key to the two heard strikes. Frequencies and decay times
   belong to the key and are shared by the strikes. Only levels and phases differ. This needs
   the waveforms, so prepare them from the original recordings first.
3. A tone model has free levels for each strike. For the omitted strike take the levels
   from the nearest heard one and score the shape of the decay alone.
4. Fix the rule first. Six must beat three on each top key and in both splits. Three
   must include a span of up to 28 cents, or the comparison repeats the mistake above.
5. If six passes, add the second direction of vibration to the string model. If not, keep
   three wires, raise the limit on their detuning and look at the damping.
6. Separately, refit the field on 60 to 88 alone, with the top keys left out. Then repeat the
   [prediction of omitted keys](c6-omit.md) there with one smooth hammer law.
7. Never fit against an omitted strike, and use new checkpoint names. The older `Fit` tests
   overwrite their own checkpoints.
