# How much can the strike alone recover?

For each DWG, I held the string loops fixed and optimized all 72 real strike coefficients per velocity on C4, A4 and E5 at 32, 80 and 127. The constraint limits the RMS difference from the shipped waveform over the first 200 ms, relative to its RMS. It does not guarantee unchanged timbre.

| Piano | Attack allowance | 0.2–2 s | 2–3.5 s | Held out 3.5–5 s |
|---|---|---:|---:|---:|
| C3 | Original | 1.00 | 5.34 | 14.49 |
| C3 | 5% | 1.37 | 2.60 | 9.91 |
| C3 | 50% | 1.11 | 2.52 | 9.84 |
| Kawai | Original | 1.09 | 2.55 | 3.00 |
| Kawai | 5% | 1.11 | 1.64 | 3.05 |
| Kawai | 50% | 0.86 | 1.57 | 2.94 |

Cells give mean absolute dB error per strike, averaged equally across available strikes. Nonoverlapping 100 ms RMS levels are relative to each signal's first block. Tracking ends at the first reference block 48 dB down. This simple energy gate can include noise. Eight Yamaha and seven Kawai strikes contributed held-out data, some only briefly. Time was withheld from this experiment only. Existing bank fits may already have seen those frames.

On Yamaha the 5% fit helped C4 substantially, but E5 still missed the held-out level by 18.23 dB on average across two usable strikes. On Kawai, fitted-window improvements failed to carry through. Even allowing substantial attack changes yielded little additional late benefit. Prioritize decay parameters before fine-tuning the strike.

The search minimized mean squared dB error from 0.2 to 3.5 s using per-block Gram matrices from unit-force Go renders. Seven of 36 local solves reached the iteration cap. These are achieved values, with no global optimality claim. Fresh Go renders supplied all scores. Their valid block levels agreed with the projection within 0.004 dB and attack allowances within 0.006 percentage points.

Run with Python 3.12, NumPy and SciPy, single-threaded BLAS, a scratch globalfit renderer and the two extracted source directories. The measurement writes temporary matrices next to the renderer. Output columns give piano, note, velocity, allowance, measured difference, maximum projection error, the three table metrics and held-out block count.

```sh
export OPENBLAS_NUM_THREADS=1 PYTHONDONTWRITEBYTECODE=1
python3 excitation.py measure "$D/render" "$D/yamaha-c3" "$D/kawai-grand" 60 69 76
python3 excitation.py fit "$D/render" "$D/yamaha-c3" "$D/kawai-grand" 60 69 76
```
