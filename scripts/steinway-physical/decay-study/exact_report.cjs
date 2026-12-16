// Verify the audio before publishing timing data.
const fs = require('node:fs')
const path = require('node:path')
const assert = require('node:assert/strict')
const d = process.env.D
const read = file => fs.readFileSync(path.resolve(d,file),'utf8')
const lines = file => read(file).trim().split('\n')
const reference = file => lines(path.join(__dirname,'results/cpu',file))
const hashes = {}
const rows = ['engine,pass,mode,section,blocks,mean_ms,over_budget,over_percent,late_finish,helper_calls']
const sections = [['all',0,60],['prelude',0,39],['chords',39,57],['release',57,60]]
const seconds = ['engine,pass,mode,second,blocks,mean_ms,over_budget,late_finish']
const fmt = x => x.toFixed(5)

function summarize(engine,pass,mode,blocks,calls='') {
  const native = engine==='native'
  const perSecond = native ? 1 : 187.5
  assert.equal(blocks.length,60*perSecond)
  function slice(a,b) {
    const group = blocks.slice(Math.ceil(a*perSecond),Math.ceil(b*perSecond))
    const count = group.length*(native?375:1)
    const sum = key => group.reduce((s,r)=>s+r[key],0)
    const mean = sum(0)/group.length
    const over = sum(1)
    const late = native?sum(2):''
    assert(mean>0 && Number.isFinite(mean))
    return {count,mean,over,late}
  }
  for(const [section,a,b] of sections) {
    const {count,mean,over,late} = slice(a,b)
    rows.push([engine,pass,mode,section,count,fmt(mean),over,fmt(100*over/count),late,section==='all'?calls:''].join(','))
  }
  for(let i=0;i<60;i++) {
    const {count,mean,over,late} = slice(i,i+1)
    seconds.push([engine,pass,mode,i,count,fmt(mean),over,late].join(','))
  }
}

const injection = process.argv.includes('--injection')
const secondary = injection || process.argv.includes('--secondary')
const chords = ['mode,pass,window,blocks,mean_ms,p95_ms,p99_ms,max_ms,over_budget,over_percent,min_groups,max_groups']
function chordStats(mode,pass,log) {
  const blocks = log.filter(x=>x.startsWith('chord,')).map(x=>x.split(',').slice(1).map(Number))
  assert.equal(blocks.length,18*375)
  blocks.forEach(([i,ns,n],j)=>assert(i===j && ns>0 && n>0))
  // Each eight-note attack starts on a whole second. Separate the first
  // block and the remainder of the first 40 ms from the steady portion.
  for(const [label,start,end] of [['all',0,375],['strike',0,1],['early',1,15],['later',15,375]]) {
    const group = blocks.filter(([i])=>i%375>=start && i%375<end)
    const ns = group.map(x=>x[1]).sort((a,b)=>a-b)
    const active = group.map(x=>x[2])
    const over = ns.filter(x=>x>2666666).length
    const quantile = p=>fmt(ns[Math.ceil(p*ns.length)-1]/1e6)
    chords.push([mode,pass,label,ns.length,fmt(ns.reduce((a,b)=>a+b)/ns.length/1e6),
      quantile(.95),quantile(.99),quantile(1),over,fmt(100*over/ns.length),Math.min(...active),Math.max(...active)].join(','))
  }
}
function nativePass(mode,pass) {
  const log = lines(mode+(pass===1?'':'.repeat')+'.native')
  assert(log.includes('PASS'))
  if(injection) chordStats(mode,pass,log)
  const stereo = log.find(line=>line.startsWith('stereo,')).split(',')[1]
  assert.match(stereo,/^[a-f0-9]{64}$/)
  summarize('native',pass,mode,log.filter(x=>/^\d+,/.test(x)).map(line=>{
    const v=line.split(',').map(Number)
    return [v[1],v[5],v[6]]
  }))
  return stereo
}
if (injection) {
  const strikes = JSON.parse(read('events.json')).filter(e=>e.type===144 && e.time>=39 && e.time<57)
  for(let t=39;t<57;t++) assert.equal(strikes.filter(e=>e.time===t).length,8)
  assert.equal(strikes.length,144)
  for(const pass of [1,2]) assert.equal(nativePass('combined',pass),require('./results/exact/hashes.json').combined.nativeStereo)
}
for(const mode of (injection?['secondary','injection']:secondary?['combined','secondary']:['batch','reuse','primary','combined'])) {
  const stereo = nativePass(mode,1)
  const web = JSON.parse(read(mode+(secondary?'.stereo':'')+'.browser'))
  const repeat = JSON.parse(read(mode+(secondary?'.repeat':'')+'.stereo.browser'))
  assert.equal(web.hash,require('./results/batch/left-sha256.json').batch)
  assert.equal(repeat.hash,web.hash)
  assert.match(repeat.rightHash,/^[a-f0-9]{64}$/)
  hashes[mode] = {nativeStereo:stereo,webLeft:web.hash,webRight:repeat.rightHash}
  if (secondary) {
    assert.equal(nativePass(mode,2),stereo)
    assert.equal(web.rightHash,repeat.rightHash)
    assert.deepEqual(hashes[mode],require('./results/exact/hashes.json').combined)
  } else assert.deepEqual(hashes[mode],hashes.batch)
  for(const [i,result] of [web,repeat].entries()) {
    if (secondary) assert.equal(result.calls,5671168)
    else assert(result.calls>0)
    summarize('web',i+1,mode,result.rows.map(([ms])=>[ms,Number(ms>16/3)]),result.calls)
  }
}
function records(file,tag) {
  const log = lines(file)
  assert(log.includes('PASS'))
  return log.filter(x=>x.includes(tag)).map(x=>x.split(tag)[1]).sort()
}
const holds = records('check.log','held,')
assert.equal(holds.length,270)
assert.deepEqual(holds,reference('holds.csv').slice(1).sort())
const releases = records('release.log','measure,refined,')
assert.equal(releases.length,18)
assert.deepEqual(releases,reference('release.csv').filter(x=>x.startsWith('both,')).map(x=>x.slice(5)).sort())
const mixed = records('check.log','compare,').filter(x=>x.includes(',batch,'))
assert.equal(mixed.length,6)
assert(mixed.every(x=>Number(x.split(',').at(-1))===0))
const out = path.join(d,injection?'injection-results':secondary?'secondary-results':'exact')
fs.mkdirSync(out,{recursive:true})
if(injection) fs.writeFileSync(path.join(out,'chords.csv'),chords.join('\n')+'\n')
for (const [file,data] of Object.entries({'timing.csv':rows,'seconds.csv':seconds,'hashes.json':[JSON.stringify(hashes,null,2)]}))
  fs.writeFileSync(path.join(out,file),data.join('\n')+'\n')
console.log(rows.filter(x=>x.includes(',all,')).join('\n'))
