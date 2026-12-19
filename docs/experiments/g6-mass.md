# Steinway G6 · Hammer mass and stiffness

Could compensating for an incorrect hammer mass or contact stiffness
explain the large wire gaps in the [felt experiment](g6-felt.md)?

## Controlled test

Return to the [original contact fit](g6-contact.md). Keep exponent 3,
rate loss 0.25, memory off and the nominal strike speeds. Freeze tuning,
string mass, damping, hammer footprint, bridge and board. Cross the
[existing effective mass range](../../internal/study/prediction/physical/excitation.go)
(0.75, 1 and 1.25 times nominal) with contact stiffness multipliers
0.5, 0.75, 1, 1.5 and 2. Stiffness scales the force at fixed compression.
Mass changes the acceleration of the hammer under that force.

For each pair try 37 sets of relative wire gaps. Score both solvers
together on mf and ff. Compare the training winners with simultaneous
contact, gaps up to 80 µm and gaps up to 160 µm. Each winner uses one
hammer and one geometry across all speeds. Evaluate pp separately.
Per-strike normalization retains the within-note swell without requiring
a common gain across recordings.

The force trace sums samples with positive total force in the first
second of pp, excluding any intervals of separation. Impulse is the
integral of total force. Both are simulated quantities at 48 kHz.

## Results

All 15 mass and stiffness pairs selected 160 µm for at least one wire
when allowed. Eight selected it for two wires. The nominal mass was
6.1033 g. The lowest training loss used 7.6291 g, the highest mass tested,
and the original stiffness. Loss fell 0.46% relative to the prior
contact fit. The best setting at 80 µm came within 0.29% of this minimum.

| Training selection | Mass × | Stiffness × | Gaps (µm) | Training loss | pp modal change (dB) | pp DWG change (dB) |
|---|---:|---:|---|---:|---:|---:|
| Original contact fit | 1 | 1 | 160, 160, 0 | 0.493790 | +0.81 | +4.12 |
| Simultaneous | 1 | 0.75 | 0, 0, 0 | 0.495443 | −9.67 | −9.77 |
| Up to 80 µm | 1.25 | 1.5 | 80, 0, 0 | 0.492900 | −8.77 | −8.66 |
| Up to 160 µm | 1.25 | 1 | 160, 80, 0 | 0.491495 | −2.31 | −1.42 |

The recorded fundamental rises **16.26 dB from 299 to 427 ms**.
The full search winner improves the timing of the first minimum from
213 ms to 171 ms in modal and 128 ms in DWG (recorded 128 ms). Both
place the second minimum at 384 ms, two analysis hops after the recorded
299 ms. The rise starts too late. None of the five settings that beat
the original contact fit on training loss improved pooled pp sustain error.

| Held-out error, averaged over solvers | Original contact | Full search winner | Relative change |
|---|---:|---:|---:|
| Attack | 0.6920 | 0.6316 | −8.7% |
| Sustain, equal frame weight | 0.8710 | 1.0276 | +18.0% |
| Sustain, pooled | 0.5185 | 0.5587 | +7.8% |
| Sustain against channel power | 0.8182 | 0.9715 | +18.7% |

## Force and interpretation

The winning hammer and geometry increase pp impulse from about 11.9
to 14.9 mN·s. Total active contact changes by only two samples in each
solver (1.58 to 1.63 ms modal, 1.60 to 1.65 ms DWG). In contrast,
halving stiffness alone at nominal mass and the original gaps extends
contact by 11 samples in both solvers with less than 0.3% change in
impulse. That setting comes within 0.05% of the winning training loss.
These physically different solutions score very similarly on mf and ff.

Keep the bounded reference. The additional freedom improves attack but
fails to predict the recovery or remove the clearance limit. Effective
mass and stiffness remain uncertain given two training strikes, unknown
true speeds and repeated inspection of this one soft strike.

## Reproduction

The nominal pair reproduced all 405 recording and control frames from
the felt study at saved precision. Run from the repository root, appending
the central cache directory after the AIFF directory if needed.

```sh
work=$(mktemp -d)
go run ./internal/study/prediction -g6-mass -steinway "$IOWA_DIR" > "$work/frames.csv" 2> "$work/settings"
python3 -B internal/study/prediction/treble_summary.py "$work/frames.csv" "$work/settings" > "$work/results.csv"
```

[Training scores, gaps and forces](../../internal/study/prediction/g6-mass.log.txt) ·
[Held-out scores](../../internal/study/prediction/g6-mass.csv).
