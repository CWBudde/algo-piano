// Extend the exact combined overlay only. Both axes use the same filter layout.
const fs = require('node:fs')
const path = require('node:path')
const d = process.env.D
const read = name => fs.readFileSync(name,'utf8')
function edit(src, from, to) {
  if (src.split(from).length !== 2) throw Error('expected one match for '+from)
  return src.replace(from,()=>to)
}
function between(src, start, end) {
  const a=src.indexOf(start), b=src.indexOf(end,a)
  if (a<0 || b<=a) throw Error('missing filter code')
  return src.slice(a,b)
}

for (const prefix of ['', 'web_']) {
  const overlay = JSON.parse(read(path.join(d,prefix+'profile_combined.json')))
  if (!prefix) {
    overlay.Replace[path.resolve('piano/live_test.go')] = path.join(d,'exact_live_test.go')
    fs.writeFileSync(path.join(d,'combined_control.json'),JSON.stringify(overlay))
  }
  function patch(file, transform) {
    const key = path.resolve('piano',file+'.go')
    const target = path.join(d,prefix+'secondary_'+file+'.go')
    fs.writeFileSync(target, transform(read(overlay.Replace[key])))
    overlay.Replace[key] = target
  }
  patch('ringing', src => {
    src = edit(src,'vec                                   axisVector','vec primaryState')
    src = edit(src,'for _, aux := range g.secondAxis.strings','for i, aux := range g.secondAxis.strings')
    return edit(src,'aux.SetDamperAmount(damping)',`aux.SetDamperAmount(damping)
      g.vec.reflection[i] = aux.reflection`)
  })
  patch('fitted', src => edit(src,'g.vec.init(g.secondAxis)','g.resetSecondaryFilters()'))
  patch('cpu_axis', src => {
    src = edit(src,'g.vec.init(h)','g.resetSecondaryFilters()')
    src += `
// Clear the vector histories on reconnection and retirement. Damper updates
// refresh reflection separately. Retrigger tails own a copy of the state.
func (g *RingingStringGroup) resetSecondaryFilters() {
  g.vec = primaryState{}
  g.vec.prepare(g.secondAxis)
  for i,s := range g.secondAxis.strings { g.vec.reflection[i] = s.reflection }
}
`
    src = edit(src,'vectors [176]*axisVector','vectors [176]*primaryState')
    src = edit(src,'finishExchange(g, *input, vec)','finishExchange(g, *input, vec, false)')
    src = edit(src,'finishExchange(g, g.vec.input, true)','finishExchange(g, g.vec.prevY, true, true)')
    src = edit(src,'input [4]float32, vec bool','input [4]float32, vec, filtered bool')
    const scalar = 'b = v.processDCBlock(v.processLoopLoss(b))'
    src = edit(src,scalar,'if !filtered { '+scalar+' }')
    if (!prefix) {
      // Feed both interleaved dispersion results straight to the same SIMD
      // loss, shelf and DC equations as the primary strings.
      const body = between(src,'lp := flushPrimary','g.finishPrimary()')
      src += '\nfunc (v *primaryState) filterSecondary(z archsimd.Float32x4) {\n'+
        edit(body,'archsimd.LoadFloat32x4(&v.input)','z')+'}\n'
      src = edit(src,'z.Store(&v.input)\n\t\tu.Store(&w.input)','v.filterSecondary(z)\n\t\tw.filterSecondary(u)')
      src = edit(src,'v := q.vectors[j]\n\t\tv.disperse(&v.input)',
        'v := q.vectors[j]\n\t\tv.disperse(&v.input)\n\t\tv.filterSecondary(archsimd.LoadFloat32x4(&v.input))')
    }
    return src
  })
  fs.writeFileSync(path.join(d,prefix+'secondary.json'),JSON.stringify(overlay))
}

// Reuse the primary kernel's filter instructions verbatim in the secondary
// batch loop. The standalone dispersion fallback still has scalar filtering.
const wat = read(path.join(d,'exact.wat'))
const filters = between(wat,'      (local.set $lp','      (local.set $ptr')
const batch = read(path.join(__dirname,'batch.wat.in')).trimEnd()
const next = '      (local.set $ptr'
const extended = edit(edit(batch,'(local $v i32)',
  '(local $v i32) (local $lp v128) (local $y v128) (local $x v128)'),next,filters+next)
fs.writeFileSync(path.join(d,'secondary.wat'), edit(wat,batch,extended))
