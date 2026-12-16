"""Write matched listening sets from TestBoardExamples' 48 kHz mono files."""
import sys
import wave
from pathlib import Path

import numpy as np

source, dest = map(Path, sys.argv[1:3])
original = Path(sys.argv[3]) if len(sys.argv) > 3 else None
modes = [('uncoupled', 'Uncoupled'), ('parallel', 'Parallel'), ('passive', 'Physical')]
if original:
    modes = [('original', 'First physical bridge'), ('passive', 'Revised physical bridge'), ('parallel', 'Parallel')]

dest.mkdir(parents=True, exist_ok=True)
page = ['''<!doctype html><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<link rel="icon" href="data:,">
<title>Steinway B · Bridge study</title>
<style>body{background:#19191c;color:#eee;font:16px system-ui;margin:4vw auto;max-width:1100px;padding:1em}
h2{color:#efb67a}section{display:grid;grid-template-columns:repeat(auto-fit,minmax(280px,1fr));gap:1em}
audio{display:block;width:100%;margin-top:.5em}h3{margin-top:2em}p{line-height:1.55}</style>
<h1>Steinway B · Bridge study</h1>
<p>Dry, full keyboard, 48 kHz. In the octave test, listen after the brief C4 tap.
C3 is held silently for three seconds after release. Each row is level matched.
Switch within a row to continue at the same point. Restart a clip to hear its attack.</p>
<script>
// Simple local HTTP servers may ignore Range requests. Use seekable blobs.
document.addEventListener('DOMContentLoaded', () => {
  if (location.protocol === 'file:') return;
  for (const player of document.querySelectorAll('audio')) {
    fetch(player.src).then(r => {
      if (!r.ok) throw Error(r.status);
      return r.blob();
    }).then(blob => {
      if (player.paused && !player.currentTime) {
        player.preload = 'metadata';
        player.src = URL.createObjectURL(blob);
      }
    }).catch(() => {}); // Keep the original URL on failure.
  }
});
document.addEventListener('play', e => {
  const next = e.target;
  for (const player of document.querySelectorAll('audio')) {
    if (player === next || player.paused) continue;
    player.pause();
    if (player.closest('section') === next.closest('section')) next.currentTime = player.currentTime;
  }
}, true);
</script>''']
clips = [('octave', 'C4 over silent C3'), ('notes', 'C4 and C major'),
         ('prelude', 'Rachmaninoff · Prelude in C-sharp minor, excerpt')]
if original:
    clips.insert(0, ('registers', 'Across the keyboard · octave taps over C2, A2, D3, A3, E4 and A4'))
for model in ['dwg', 'modal']:
    page.append(f'<h2>{model.upper() if model == "dwg" else "Modal"}</h2>')
    for clip, title in clips:
        page.append(f'<h3>{title}</h3><section>')
        signals = {}
        for mode, _ in modes:
            path = source / f'{model}-{mode}-{clip}.f32'
            if mode == 'original':
                path = original / f'{model}-passive-{clip}.f32'
            x = np.fromfile(path, '<f4').astype(float)
            ref = x[:4800] if clip == 'octave' else x
            signals[mode] = x / np.sqrt(np.mean(ref**2))
        gain = min(.08, .9/max(np.max(abs(x)) for x in signals.values()))
        for mode, label in modes:
            x = signals[mode]
            name = f'{model}-{mode}-{clip}.wav'
            assert np.isfinite(x).all()
            with wave.open(str(dest / name), 'wb') as w:
                w.setparams((1, 2, 48000, 0, 'NONE', ''))
                w.writeframes(np.rint(x*gain*32767).astype('<i2').tobytes())
            page.append(f'<label>{label}<audio controls preload="none" src="{name}"></audio></label>')
        page.append('</section>')
(dest / 'index.html').write_text('\n'.join(page))
