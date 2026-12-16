// Build independent study overlays. Never edit the generated baseline.
const fs = require('node:fs')
const path = require('node:path')
const d = process.env.D
const read = file => fs.readFileSync(file, 'utf8')
function replace(src, from, to) {
  if (src.split(from).length !== 2) throw Error('expected one match for '+from)
  return src.replace(from,to)
}
for (const mode of process.argv.slice(2)) {
  if (!['reuse','primary','combined'].includes(mode)) throw Error(mode)
  for (const prefix of ['', 'web_']) {
    const overlay = JSON.parse(read(path.join(d,prefix+'batch.json')))
    function patch(file, transform) {
      const key = path.resolve('piano',file+'.go')
      const target = path.join(d,prefix+mode+'_'+file+'.go')
      fs.writeFileSync(target, transform(read(overlay.Replace[key])))
      overlay.Replace[key] = target
    }
    if (mode !== 'primary') patch('cpu_axis', src => {
      src = replace(src,'var input [4]float32','input := &g.vec.input')
      src = replace(src,'g.vec.input = input','')
      src = replace(src,'g.vec.disperse(&input)','g.vec.disperse(input)')
      return replace(src,'finishExchange(g, input, vec)','finishExchange(g, *input, vec)')
    })
    if (mode !== 'reuse') {
      patch('ringing', src => replace(replace(src,'queue                                 *axisBatch',
        'primary primaryState\n\tqueue *axisBatch'),'sb.batch.flush()', 'sb.batch.flushPrimary()\n\t\tsb.batch.flush()'))
      patch('reset', src => replace(src,'case *RingingStringGroup:', 'case *RingingStringGroup:\n\t\t\tg.primary = primaryState{}'))
      patch('fitted', src => replace(src, 'g.reflectIncident(cross, bridge, sample, 0)', `if g.queue != nil && g.age == nil {
    if !g.primary.checked {g.primary.prepare(g)}
    if g.primary.ready {
      g.runPrimary(sample,cross,bridge)
      return sample
    }
  }
  g.reflectIncident(cross, bridge, sample, 0)`))
      patch('cpu_axis', src => {
        if (prefix) src = replace(src,'type axisBatch struct {','type axisBatch struct {\n primary primaryBatch')
        return src+'\n'+read(path.join(__dirname,'primary.go.in'))+'\n'+
          read(path.join(__dirname,prefix?'primary_web.go.in':'primary_native.go.in'))
      })
      if (!prefix) patch('cpu_held_test',src=>replace(src,'g.enableProxy(&p.ringing.bank.attackAge[n])',''))
    }
    fs.writeFileSync(path.join(d,prefix+mode+'.json'),JSON.stringify(overlay))
  }
}
const wat = read(path.join(d,'batch.wat')).trimEnd()
if (!wat.endsWith(')')) throw Error('missing module end')
fs.writeFileSync(path.join(d,'exact.wat'),wat.slice(0,-1)+read(path.join(__dirname,'primary.wat.in'))+')\n')
// One complete cycle. Hash both channels outside each timed interval.
let live = read(path.join(__dirname,'live_test.go.in'))
live = replace(live,'import (','import (\n "crypto/sha256"\n "encoding/binary"')
live = replace(live,'const blocks = 120 * 375','const blocks = 60 * 375\n digest := sha256.New()\n var bytes [1024]byte')
live = replace(live,'now := time.Now()',`now := time.Now()
    for j,x := range buf {binary.LittleEndian.PutUint32(bytes[j*4:],math.Float32bits(x))}
    digest.Write(bytes[:])`)
live = replace(live,'if len(events) > 0 {','fmt.Printf("stereo,%x\\n",digest.Sum(nil))\n if len(events)>0 && events[0].Time < 60 {')
live = replace(live,'range 120 {','range 60 {')
const file = path.join(d,'exact_live_test.go')
fs.writeFileSync(file,live)
for (const mode of ['batch',...process.argv.slice(2)]) {
  const overlay = JSON.parse(read(path.join(d,mode+'.json')))
  overlay.Replace[path.resolve('piano/live_test.go')] = file
  fs.writeFileSync(path.join(d,mode+'_live.json'),JSON.stringify(overlay))
}
