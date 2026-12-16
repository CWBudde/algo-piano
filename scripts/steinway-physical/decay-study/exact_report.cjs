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

for(const mode of ['batch','reuse','primary','combined']) {
  const log = lines(mode+'.native')
  assert(log.includes('PASS'))
  const stereo = log.find(line=>line.startsWith('stereo,')).split(',')[1]
  assert.match(stereo,/^[a-f0-9]{64}$/)
  summarize('native',1,mode,log.filter(x=>/^\d+,/.test(x)).map(line=>{
    const v=line.split(',').map(Number)
    return [v[1],v[5],v[6]]
  }))
  const web = JSON.parse(read(mode+'.browser'))
  const repeat = JSON.parse(read(mode+'.stereo.browser'))
  assert.equal(web.hash,require('./results/batch/left-sha256.json').batch)
  assert.equal(repeat.hash,web.hash)
  assert.match(repeat.rightHash,/^[a-f0-9]{64}$/)
  hashes[mode] = {nativeStereo:stereo,webLeft:web.hash,webRight:repeat.rightHash}
  assert.deepEqual(hashes[mode],hashes.batch)
  for(const [i,result] of [web,repeat].entries()) {
    assert(result.calls>0)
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
const out = path.join(d,'exact')
fs.mkdirSync(out,{recursive:true})
for (const [file,data] of Object.entries({'timing.csv':rows,'seconds.csv':seconds,'hashes.json':[JSON.stringify(hashes,null,2)]}))
  fs.writeFileSync(path.join(out,file),data.join('\n')+'\n')
console.log(rows.filter(x=>x.includes(',all,')).join('\n'))
