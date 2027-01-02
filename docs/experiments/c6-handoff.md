# Steinway B physical model · C6 handoff

**28 December 2026.** Start from the [joint hammer and string fit](c6-joint.md).
The [velocity sweep](c6-excitation.md) explains why the subsequent
[two-partial fit](c6-dual.md) remains an experiment. The
[constrained calibration](c6-contrast.md), the
[shared hammer law](c6-law.md) for four treble keys, the
[prediction of omitted keys](c6-omit.md), the
[refit without wire heights](c6-refit.md), the
[test of the wire heights](wire-heights.md), the
[refit of the acoustic field](field-refit.md), the
[search for the limits of the treble](treble-limits.md), the
[count of tones in the treble](treble-tones.md), the
[field without the top keys](middle-field.md), the
[hammer law from 60 to 88](middle-law.md), the
[weak pull towards that law](hammer-pull.md), the
[new search with a second direction](string-search.md), the
[same comparison from 60 to 84](middle-direction.md), the
[bound for a new field at the top](top-field.md), the
[measurement of the background](background.md), the
[test of a shared knock](shared-knock.md), the
[knock up to 2 kHz](wide-knock.md), the
[refit with this knock](knock-refit.md), the
[fits to three dynamics](three-dynamics.md), the
[control with own strings at other dynamics](own-strings.md), the
[measurement of the pitch of loud notes](loud-pitch.md), the
[test of uneven contact](uneven.md), the
[fits of the outer keys to three dynamics](outer-keys.md), the
[test of settings from neighbours](neighbour-keys.md), the
[test of two reasons why 93 fades faster](faster-fade.md), the
[fits of 13 fresh keys](fresh-keys.md), the
[comparison of shared soundboards](shared-board.md), the
[test of two other plates](smooth-plate.md), the
[test of own soundboards](own-board.md), the
[comparison with the recordings themselves](recorded-limits.md) and the
[soundboards for all three strikes](every-board.md) have now been run.
The new search and the second direction, on 88 to 101, the wider knock, on 98 and 101, and own soundboards, on 43 to 88, clearly improved the prediction. The others did not. The next experiment is described below. Playback is unchanged.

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
for study in c6-{joint,partial,dual,excitation,contrast,law,omit,refit} wire-heights field-refit treble-{limits,tones} middle-{field,law} hammer-pull string-search middle-direction top-field background {shared,wide}-knock knock-refit three-dynamics own-strings loud-pitch uneven outer-keys neighbour-keys faster-fade fresh-keys shared-board smooth-plate bare-plate own-board recorded-limits every-board; do
  go run ../../../cmd/studies prediction "$study-report" "$study-study"
done
```

Expect a `Verified` line for each of the thirty-six archives. An older bundle may lack the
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
- **At pp on 98 and 101 part of the error is background noise,** but [less than half](background.md) of the low sound.

## What the tones of the treble showed

Free decaying tones without any mechanics were fitted to the fundamental and scored on an omitted
strike. The [rule](treble-tones.md) asked for 93, 98 and 101 to pass. Only 98 and 101 did.

| Distance on omitted strikes, mf / ff | 93 | 98 | 101 |
|---|---:|---:|---:|
| String model | 0.44 / 0.90 | 0.41 / 0.44 | 0.48 / 0.53 |
| Three tones | 0.48 / 0.64 | 0.41 / 0.40 | 0.41 / 0.50 |
| Six tones | 0.41 / 0.72 | 0.27 / 0.29 | 0.40 / 0.38 |

- **D7 and F7 need more than three tones,** so three wires in one direction are not enough.
- **93 is a different problem.** The louder it is struck, the faster its fundamental fades, by 14
  dB at pp and 29 dB at ff.

## What the field without the top keys showed

A field fitted to 60 to 88 alone was closer in every stream, but on only 7 of 10 keys. The
[rule](middle-field.md) asked for eight. The present field stays. The top keys did not spoil it for
the others, and more refits of the field are not worth it for now.

## What the hammer law from 60 to 88 showed

One smooth law was fitted to eight keys and predicted the hammers of the other two, four times over.
It [failed the rule](middle-law.md).

| Mean distance on eight omitted keys | Law | Neighbours | Own hammer |
|---|---:|---:|---:|
| All three dynamics | 0.266 | 0.268 | 0.237 |
| The strike that nothing has heard | 0.277 | 0.278 | 0.263 |

- **The law is level with interpolation.** It was closer on 4 of 8 keys.
- **Half of the lead of the own hammers comes from strikes they have heard.**

## What the weak pull towards the law showed

The hammers of all ten keys were fitted again with a penalty on their distance from a smooth law, and
the strings with them. The [rule](hammer-pull.md) failed.

| Mean distance, both splits | No pull | Pull |
|---|---:|---:|
| Heard strikes | 0.231 | 0.233 |
| Omitted strikes | 0.260 | 0.262 |

- **No strength helped.** The pull was worse in every stream and closer on only 2 of 10 keys.
- **Free hammers do not cause the gap between heard and omitted strikes.** It stays the same even with
  hammers that follow the law almost exactly.
- **The hammer of a single key is poorly determined.** Other hammers with refitted strings do almost
  as well. Do not read the scatter from key to key as a property of the real hammers.

More work on the hammers of 60 to 88 is not worth it for now.

## What the new search and the second direction showed

The earlier searches tried about 120 hammers for each change of the strings. A
[new search](string-search.md) changes the strings about 100 times as often. Each question had its own rule.

| Mean distance on omitted strikes | 88 | 93 | 98 | 101 |
|---|---:|---:|---:|---:|
| Existing fit | 0.212 | 0.719 | 0.592 | 0.630 |
| New search | 0.212 | 0.685 | 0.526 | 0.592 |
| And a second direction | 0.178 | 0.634 | 0.514 | 0.528 |
| New search and uneven contact | 0.200 | 0.752 | 0.524 | 0.593 |

- **The new search passed on 93, 98 and 101.** The statement that the string search had converged was
  wrong.
- **The second direction passed on 98 and 101.** It is also ahead on 88 and 93, which did not count.
- **Uneven contact failed on 93.** It can fade faster at ff but does not predict it.
- **The settings of the second direction are poorly determined.** Do not read them as properties of the
  piano.

## What the second direction does below 88

The [same comparison](middle-direction.md) on the nine keys from 60 to 84 had one rule.

| Mean distance, 60 to 84 | Existing | New search | And a second direction |
|---|---:|---:|---:|
| Heard strikes | 0.231 | 0.225 | 0.204 |
| Omitted strikes | 0.267 | 0.267 | 0.263 |

- **The rule holds, but the gain is too small to matter.** Two is closer in every stream and on eight of
  nine keys. The rule asked for no minimum gain, which was a mistake.
- **Most of the gain on heard strikes is lost on omitted ones.** At ff it is gone, and C6 gets worse.
- **The new search changes nothing here.** It only held back the top keys.

Use the second direction from 88 up and keep the existing fits below.

## What a new field could still gain at the top

The present field was fitted with poor strings in the treble. With the better ones, each key got
[gains of its own](top-field.md) as an upper bound for any shared field.

| Mean distance on heard strikes | Present field | Own gains |
|---|---:|---:|
| 93, 98 and 101 | 0.530 | 0.521 |

- **The preset limit asked for a gain of 0.03, so the refit was not run.** Keep the present field.
- **On 98 and 101 much of the error lies far below the note.** At pp it is more than half. It shrinks the louder
  the strike.

## What the background of the recordings showed

The noise was measured [before and long after](background.md) every strike of the development keys.

| Late low sound at pp | 98 | 101 | Needed |
|---|---:|---:|---:|
| Share of the background | 0.37 | 0.21 | 0.50 |
| Fall of its error with the background added | 24% | 23% | 25% |

- **The rule failed. Keep the distance.** The background still causes 0.21 and 0.16 of the whole distance at
  pp on 98 and 101. Elsewhere it hardly matters.
- **The low sound comes with the strike.** It grows by about 20 dB from pp to ff.
- **Neighbouring keys share it.** At ff D7 and F7 have nearly the same low sound. The model has it 4 to 9 dB
  too weak and with the wrong pattern.

## What the shared knock showed

A pattern of the late low sound was fitted to three of 88, 93, 98 and 101 and scored [on the fourth](shared-knock.md).

| Late low part of the distance | 98 mf | 98 ff | 101 mf | 101 ff |
|---|---:|---:|---:|---:|
| Model | 0.211 | 0.117 | 0.174 | 0.093 |
| Shared knock | 0.069 | 0.017 | 0.072 | 0.031 |

- **Both rules passed.** One pattern serves mf and ff, and the sound grows roughly with the momentum of
  the hammer. The growth passed only narrowly, with uncertain speeds.
- **The model is nearly silent between 800 Hz and the note.** Its knock has 16 frequencies up to 720 Hz. The
  recordings are 15 to 40 dB louder above them.
- **The gain is worth more than a new soundboard.** The whole distance falls by 0.04 to 0.09 instead of 0.009.

## What the wider knock showed

One [added knock up to 2 kHz](wide-knock.md), driven by the hammer and equally strong on every key, was learned without the key it
predicts.

| Distance on omitted strikes | 88 | 93 | 98 | 101 |
|---|---:|---:|---:|---:|
| Present model | 0.178 | 0.634 | 0.514 | 0.528 |
| Same number of frequencies up to 720 Hz | 0.179 | 0.636 | 0.517 | 0.526 |
| Up to 2 kHz | 0.178 | 0.625 | 0.481 | 0.483 |

- **The rule passed,** on 98 only narrowly. From 60 to 84 nothing changes.
- **The level is about right now, the pattern only partly.** 98 at ff gains little, and the new knock is 4 to 11 dB
  too loud there.
- **Most of the remaining error lies around the note after the attack.** On omitted strikes that is 0.27 on 98,
  0.35 on 101 and 0.56 on 93.

## What the refit with the wider knock showed

Strings and hammers of 88 to 101 were [searched on with the new knock in place](knock-refit.md), and once more from random
strings.

| Mean distance | Old strings, no knock | Old strings, new knock | Refit, new knock |
|---|---:|---:|---:|
| Omitted strikes | 0.463 | 0.442 | 0.449 |
| Heard strikes | 0.444 | 0.412 | 0.404 |

- **The rule failed. Keep the old strings and hammers with the new knock.** They had not made up for the missing sound.
- **More search does not help** at the top. Refits gain on what they hear and lose on what they do not.

## What the fits to three dynamics showed

From 60 to 84 each key was fitted to [two or all three dynamics](three-dynamics.md), and to all three with a hammer or strings of its own at ff. All
fits also searched the strike point, hammer mass, stretch of the partials and pitch.

| Mean distance | pp | mf | ff | All three |
|---|---:|---:|---:|---:|
| Fits to two strikes, on the ones they heard | 0.232 | 0.206 | 0.219 | 0.219 |
| Fits to two strikes, on the omitted one | – | 0.249 | 0.287 | – |
| Fit to all three | 0.248 | 0.203 | 0.220 | 0.223 |
| Own hammer at ff | 0.248 | 0.200 | 0.216 | 0.221 |
| Own strings at ff | 0.233 | 0.203 | 0.201 | 0.212 |

- **The model can play all three dynamics.** Two strikes leave strings and hammer open. The dull sound at ff comes from that.
- **The hammer law holds.** Own strings passed their rule, but they also bring nine more numbers per key.
- **The four early numbers were not to blame.** Searching them does not bring omitted strikes closer.

## What own strings at other dynamics showed

As a control [mf got its own strings](own-strings.md) instead of ff, then pp.

| Own strings at | Mean gain | Role |
|---|---:|---|
| ff | 0.011 | From the fits above |
| mf | 0.005 | Decides, at most half as much needed |
| pp | 0.017 | Decides nothing, one run of three |

- **The rule for a change with loudness holds narrowly,** with a share of 46% and a limit of 50%. Without key 64 it would be 50.5%.
- **At pp the strings differ the most.** Tension grows with loudness, so it cannot be the whole reason.
- **Do not add second strings to the model.** They describe the change but do not explain it.

## What the pitch of loud notes showed

A string that vibrates widely is tighter, so a loud note should start sharp. We [measured this](loud-pitch.md) on 18 keys without any fit.

- **The rule failed.** Only 10 of 18 keys start sharp at ff, and 13 were needed. Tension cannot make a note start flat.
- **The partials of a note disagree,** so the wires do not get tighter together. Their mixture seems to change with loudness.
- **The model lacks this.** Between pp and ff its fundamental glides by less than 0.1 cents, in the recordings often by one or two.

## What uneven contact showed

The wire heights of the existing fits [do not predict](uneven.md) how the partials glide. They beat 83% of random assignments at mf and 8% at ff.
95% were needed.

- **Keep level wires.** The fitted heights look like spare freedom.
- **The cause of the change with loudness stays open,** but its effect is limited. We return to the goal of the campaign.

## What the outer keys showed

The other nine plain keys, 43 to 57 and 88 to 101, also got [one setting for all three dynamics](outer-keys.md).

| Keys | Fits to two strikes | One setting |
|---|---:|---:|
| 43 to 57 | 0.256 | 0.259 |
| 60 to 84 | 0.219 | 0.223 |
| 88 to 101 | 0.386 | 0.400 |
| All 18 | 0.266 | 0.273 |

- **One setting is enough on all of them but 93.** There it costs 0.035 where 0.015 was allowed, more with the soundboard fitted without ff than with the other.
- **The goal of 0.25 is missed even on heard strikes.** The three highest keys are at 0.41 to 0.51. The other 15 have a mean of 0.232.
- **More fits will not close this gap at the top.** The model lacks something there.

## What the neighbours showed

A key from 46 to 84 [cannot take its strings and hammer from the fitted keys on both sides](neighbour-keys.md).

| Setting | Mean distance |
|---|---:|
| Own | 0.237 |
| Hammer from neighbours | 0.352 |
| Strings from neighbours | 0.429 |
| Both from neighbours | 0.482 |

- **Only the stretch of the partials carries over.** Tuning, decay, bridge load, strike point and hammer mass do not.
- **Playback does not need it.** The reason given for this test was wrong. Recordings exist for every key from 24 to 107, so each key can be fitted to its own.
- **The fitted numbers of a key only work together.** Do not read a single one as a property of the piano.

## What the faster fade showed

[Two reasons](faster-fade.md) why the fundamental of 93 fades faster the louder it is struck had to predict a second microphone.

- **Tones that decay faster do not explain it.** They predict worse than no change.
- **A different mixture of the same tones does better.** Its error is 0.43 of the control with six tones and 0.73 with three, where 0.70 was allowed.
  The rule asked for both, so the question stays open.
- **98 changes its mixture too.** The effect is not special to 93.

## What the fresh keys showed

13 plain keys that had shaped neither the fits nor the soundboard got [one setting in the same way](fresh-keys.md).

| Keys | One setting |
|---|---:|
| 45, 48, 51 and 55 | 0.402 |
| 58, 61, 65, 68, 72 and 75 | 0.214 |
| 79, 82 and 87 | 0.341 |
| All 13 | 0.301 |
| 15 development keys, 43 to 88 | 0.235 |

- **The goal of 0.25 is missed on keys that did not shape the method,** even on strikes that the fits heard.
- **More search will not change this.** Three independent searches have means within 0.0001 of each other.
- **On the low keys the soundboard seems to be the cause.** A first look found the present one no better than none there.

## What the shared soundboards showed

[48 designs of a soundboard for all keys](shared-board.md) were judged on keys that they had not heard. Strings and hammer then followed.

| Keys | Present | None | New |
|---|---:|---:|---:|
| 13 fresh keys | 0.301 | 0.288 | 0.290 |
| 15 development keys | 0.235 | 0.298 | 0.297 |

- **No soundboard carried over.** The new one is no better than none on either group. The present one is worse than none on the keys that it has not heard.
- **The development keys are not easier.** Without a soundboard that has heard them, they are no closer than the fresh ones.
- **Distances with the present soundboard are too good** as a forecast for keys that did not shape it. Use 0.29, not 0.235.

## What the plates showed

The strings lose energy to a computed plate whose resonances nobody measured. [Two other plates](smooth-plate.md) were tried on the 28 plain keys from 43 to 88.

| Soundboard | Present plate | Without sharp resonances | Resonances moved |
|---|---:|---:|---:|
| None | 0.293 | 0.290 | 0.317 |
| Present | 0.265 | 0.270 | 0.298 |

- **The present plate stays.** At least 0.010 was needed.
- **Its resonance at 195 Hz does spoil 55.** Any other plate lowers the distance of that key by more than 0.1. Without 55, nothing is gained.
- **The plate does not predict which fundamentals fade fast.**

## What the own soundboards showed

[Each of the 28 keys got a soundboard of its own](own-board.md), fitted to two strikes and judged on the third.

| Strikes that were not heard | No soundboard | Own soundboard |
|---|---:|---:|
| 9 keys from 43 to 57 | 0.413 | 0.284 |
| 13 keys from 58 to 76 | 0.272 | 0.248 |
| 6 keys from 79 to 88 | 0.359 | 0.346 |
| **All 28** | 0.336 | **0.281** |

- **Use one soundboard per key from now on.** It passed the preset rule by a wide margin, and the gain holds at a loudness that it has not heard.
- **The goal of 0.25 is still missed.** From 79 upwards, three quarters of the distance come from how the fundamental swells and fades. No soundboard changes that.

## What the recordings themselves reach

[The recordings took the place of the model](recorded-limits.md) at the strikes that no fit has heard.

| Keys | Louder of the two heard recordings | Model with own soundboard |
|---|---:|---:|
| 43 to 57 | 0.245 | 0.284 |
| 58 to 76 | 0.232 | 0.248 |
| 79 to 88 | 0.304 | 0.346 |
| **All 28** | 0.252 | 0.281 |

- **At an unheard loudness, 0.25 is about what a real recording gives.** Do not expect a model to do much better from two strikes.
- **A plate that drains the high notes less is not worth a test.** Their fundamental changes from strike to strike. No fixed pattern can follow that.

## What the final soundboards showed

[Each of the 28 keys got a soundboard](every-board.md) fitted to all three strikes.

| Heard strikes | No soundboard | Own soundboard |
|---|---:|---:|
| 43 to 57 | 0.382 | 0.264 |
| 58 to 76 | 0.225 | 0.204 |
| 79 to 88 | 0.297 | 0.285 |
| **All 28** | 0.291 | **0.241** |

- **Heard strikes reach the goal of 0.25.** One of the four preset rules fails by 0.007 dB, in one fit of 84.
- **The loudness is wrong.** From pp to ff, the recordings of these keys get 19 to 33 dB louder and the model 9 to 32 dB. The mean error is 5 dB and the largest 15 dB.
- **A private listening page is ready.** It has not been rated.

## Proposed next experiment

Make each key get louder as the recordings do. The distance compares sounds of equal loudness, so the fits could not know.

1. Take the soundboards, strings and hammers of the last study. Add the recorded level of mf and ff relative to pp to the goal of the search, with an error of 2 dB allowed.
2. Let strings and hammer follow with and without this addition.
3. Ask whether the level error falls to 2 dB in the median, as the plan wants, while the mean distance stays within 0.25.
4. Archive the noise before each strike as well. The test needs recordings that share one gain, and in a [quick look](every-board.md#the-keys-do-not-get-louder-as-they-should) this noise was nearly the same everywhere.

No new recording is needed. If a listener rates the page first, the next experiment may change. Two other questions are open: what [changes the mixture of the tones](faster-fade.md) with
loudness on 93 and 98, and whether two strikes at the same loudness differ as much as strikes at different ones. The second needs recordings of repeated strikes.

**Opening more keys needs approval first.** 13 plain keys between 43 and 88 stay closed for a later check: 44, 47, 49, 54, 56, 63, 66, 71, 74, 77, 80, 83
and 85. The eight reserved keys stay closed too.
