# Steinway B physical model · C6 handoff

**22 December 2026.** Start from the [joint hammer and string fit](c6-joint.md).
The latest [velocity sweep](c6-excitation.md) explains why the subsequent
[two-partial fit](c6-dual.md) remains an experiment. The next constrained
calibration is proposed below. It has not been run. Playback is unchanged.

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
for study in joint partial dual excitation; do
  go run ../../../cmd/studies prediction "c6-$study-report" "c6-$study-study"
done
```

Expect a `Verified` line for each of the four archives. These checks
recompute the reports from tracked measurements. The private physical
simulations skip when `FIELD_RUN` is unset.

## Replay the latest simulation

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
The [separate stereo channel check](c6-partial.md#verification-and-reproduction)
requires FFmpeg and the three original Iowa C6 recordings in `IOWA_DIR`.
Those recordings are excluded and unnecessary for the replay above.

## What to check

The aim is one physical piano with a continuous response to hammer speed.
The Iowa Steinway B has three recorded dynamics on C6 (key 84). Commands
32, 80 and 127 represent pp, mf and ff. Their physical speeds are unknown.
Each split trains on two recordings and evaluates the third. The research
has already used this key repeatedly. Keep the eight reserved keys untouched.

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

## Proposed next experiment

1. Start from the three joint winners using `dualSeeds` in
   [c6_dual_test.go](../../internal/study/prediction/c6_dual_test.go).
   Preserve the baseline as a fallback. Use a fresh output directory and
   distinct checkpoint names. `TestC6DualFit` repeats the old search and
   overwrites its own checkpoints.
2. Before ranking H2 gains, require pooled late H1 RMS on the **two
   training strikes** to stay within the corresponding joint result.
   The [exact limits](../../internal/study/prediction/c6-excitation-study/fundamental.csv)
   are approximately 0.513, 0.773 and 0.643 dB for omitted 32, 80 and 127.
   Compute them from the seeds. All three previous winners fail this check.
3. Use the [felt evidence](felt-evidence.md) to constrain the force law.
   Check H2/H1 across velocities 1–127 during selection. Document the
   treatment of unsupported dips before looking at omitted results.
   Avoid assuming the recording is monotonic or treating MIDI as measured speed.
4. Retain the existing level, touch, spectral and energy checks. Freeze
   each winner before scoring the omitted strike. Use the direct solver
   to check the accelerated result. Report held H1, H2, whole-note
   distance and the velocity curve against the joint baseline, even if
   no change qualifies. A denser independent recording would help judge
   the dip. The current three levels cannot settle it.
