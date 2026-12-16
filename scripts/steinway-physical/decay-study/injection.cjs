// One optimization only. Cache the fixed 0.82 sympathetic tap whenever
// the delay length is established. Retrigger copies keep that length.
const fs = require('node:fs')
const path = require('node:path')
const d = process.env.D
const read = file => fs.readFileSync(file,'utf8')
function edit(src, from, to) {
  if (src.split(from).length !== 2) throw Error('expected one match for '+from)
  return src.replace(from,to)
}
function cacheTap(src,length) {
  const allocation = 's.delayLine = make([]float32, '+length+'+delayHeadroom)'
  return edit(src,allocation,allocation+'\n\ts.resonanceTap = s.injectionOffset(.82)')
}
// Record individual chord block costs after rendering, before TestLive sorts
// its per-second slices. Apply the same measurement to both controls.
const test = path.join(d,'injection_live_test.go')
const marker = 'fmt.Println("second,mean_ms'
fs.writeFileSync(test,edit(read(path.join(d,'exact_live_test.go')),marker,
  `for i,r := range data[39*375:57*375] {fmt.Printf("chord,%d,%d,%d\\n", i,r.ns,r.active)}
  `+marker))
for(const [mode,base] of [['combined','combined_control'],['secondary','secondary'],
                          ['injection','secondary'],['web_injection','web_secondary']]) {
  const overlay = JSON.parse(read(path.join(d,base+'.json')))
  if (!mode.startsWith('web_')) overlay.Replace[path.resolve('piano/live_test.go')] = test
  function patch(name,transform) {
    const key = path.resolve('piano',name+'.go')
    const target = path.join(d,mode+'_'+name+'.go')
    fs.writeFileSync(target,transform(read(overlay.Replace[key]||key)))
    overlay.Replace[key] = target
  }
  if(mode.endsWith('injection')) {
    patch('string_waveguide',src=>cacheTap(edit(src,'type StringWaveguide struct {',
      'type StringWaveguide struct {\n\tresonanceTap int'),'intDelay'))
    patch('fitted',src=>cacheTap(src,'m'))
    patch('ringing',src=>edit(src,'s.writePos + s.injectionOffset(.82)','s.writePos + s.resonanceTap'))
  }
  fs.writeFileSync(path.join(d,mode+'_study.json'),JSON.stringify(overlay))
}
