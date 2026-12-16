# Does bridge loading explain short sustain?

**Keep the current bridge settings.** The passive board barely changed the tail. Removing the bridge improved some Yamaha notes at the cost of the early sustain and Kawai. A slow second string polarization helped Yamaha but needs joint fitting to preserve the attack and first two seconds.

The Go overlay selected the full-range DWG banks, then isolated one key at a time. We rendered MIDI 42, 60, 69, 76 and 80 at velocities 32, 80 and 127 for 12 seconds at 48 kHz, with no pedal or room. The 14 conditions produced 420 renders. All settings shared the same original strike and loop parameters. This isolates loading of the struck strings. It does not evaluate sympathetic resonance across the keyboard or repeated strikes.

We compared RMS levels in dB relative to each signal's first 200 ms. Mid measures absolute error over 1–2 s. Late averages absolute errors in consecutive half-second windows from 2 to 5 s, stopping before the first reference window below −48 dB. Each eligible strike counts once. All 15 Yamaha strikes qualified, as did 14 Kawai strikes (MIDI 76 velocity 32 excluded). This energy gate can admit noise. It differs from the harmonic gate in the keyboard survey.

| Condition | Yamaha late | Yamaha mid | Kawai late | Kawai mid |
|---|---:|---:|---:|---:|
| Stock bridge .004, crossfeed .0001 | 9.98 | 0.28 | 3.71 | 0.43 |
| Passive soundboard | 9.99 | 0.28 | 3.71 | 0.45 |
| Uncoupled | 7.27 | 2.90 | 8.65 | 3.09 |
| Bridge .002 | 7.95 | 1.47 | 5.48 | 1.58 |
| Bridge .008 | 15.41 | 2.77 | 5.34 | 2.14 |
| Crossfeed off | 9.74 | 0.29 | 3.82 | 0.44 |
| Second axis, equal scalar loss, 1/s | 11.15 | 4.49 | 4.48 | 4.77 |
| Second axis, 10% scalar loss, 1/s | 6.27 | 2.47 | 3.64 | 3.36 |
| Second axis, 10% scalar loss, 2/s | 5.89 | 1.30 | 3.71 | 2.67 |

The extra axis starts silent and copies each string's delay, dispersion and frequency-dependent losses. A symmetric mixer preserves common motion and multiplies differential motion by exp(−2 × rate / frequency) each round trip. Only the original axis radiates directly. At 2/s the slower axis improved 14 of 15 Yamaha tails, including a drop from 17.21 to 7.07 dB on MIDI 76 averaged over velocities. The same change shifted the first 200 ms by 1.25 dB on average for Yamaha and 1.02 dB for Kawai. Mean normalized magnitude-spectrum distance over 0–2 s rose from 0.158 to 0.239 and 0.238 to 0.335 respectively. This exploratory grid has no held-out validation and cannot establish the true physical mechanism.

Run from the repository root with YAMAHA and KAWAI set to the extracted source directories and RESULT to a fresh temporary CSV path. Run `bash scripts/steinway-physical/decay-study/coupling.sh` then `python3 scripts/steinway-physical/decay-study/coupling.py "$RESULT"`.
