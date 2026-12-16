// Aggregate sampled stacks, counting each sample in one phase only.
const fs = require('node:fs')
const path = require('node:path')
const assert = require('node:assert/strict')
const file = name => path.join(process.env.D, name)
const load = name => JSON.parse(fs.readFileSync(file(name), 'utf8'))
const combined = process.argv.includes('--combined')
const out = file(combined ? 'combined-profile' : 'profile')
fs.mkdirSync(out, {recursive:true})
const phases = [], leaves = [], details = [], stages = []
function summarize(engine, section, samples) {
  const groups = new Map(), functions = new Map()
  const breakdown = new Map(), costs = new Map()
  let total = 0
  for (const [stack, count] of samples) {
    const trace = stack.join(' ')
    let phase = 'other'
    if (/fastExchange/.test(trace) && /runtime\.(mallocgc|newobject)/.test(trace)) phase = 'secondary allocation'
    // flushPrimary can call fastExchange. Charge those nested samples to the secondary.
    else if (/fastExchange|finishExchange|axisBatch[^ ]*\.(flush|run)\b/.test(trace)) phase = 'secondary exchange'
    else if (/reflectIncident|runPrimary|finishPrimary|flushPrimary/.test(trace)) phase = 'primary reflection'
    else if (/RingingStringGroup.*?\.incident\b/.test(trace)) phase = 'primary incident'
    else if (/injectResonanceSample|ResonanceEngine.*injectSample/.test(trace)) phase = 'sympathetic injection'
    else if (/fittedReceiver/.test(trace)) phase = 'receiver'
    else if (/RingingStringGroup.*?\.processSample/.test(trace)) phase = 'group dispatch and scatter'
    else if (/processWithBridge/.test(trace)) phase = 'remaining bank loop'
    groups.set(phase,(groups.get(phase)||0)+count)
    if (combined) {
      let stage = phase
      if (phase === 'secondary exchange') {
        stage = /finishExchange/.test(trace) ? 'secondary filters and coupling' :
          /fastExchange/.test(trace) ? 'secondary input and queue' : 'secondary dispersion and batch dispatch'
      } else if (phase === 'sympathetic injection') {
        stage = /filterResonanceDrive/.test(trace) ? 'resonance filtering' :
          /\.injectResonance\b/.test(trace) ? 'resonance delay writes' : 'resonance dispatch and drive'
      } else if (phase === 'primary reflection') {
        stage = /reflectIncident/.test(trace) ? 'primary scalar fallback' : 'primary SIMD and dispatch'
      }
      costs.set(stage,(costs.get(stage)||0)+count)
    }
    const leaf = stack[0] || '(anonymous)'
    functions.set(leaf,(functions.get(leaf)||0)+count)
    const location = phase+' / '+leaf
    breakdown.set(location,(breakdown.get(location)||0)+count)
    total+=count
  }
  assert(total > 0,section)
  const rows = table => [...table].sort((a,b)=>b[1]-a[1]).map(([label,n])=>
    [engine,section,JSON.stringify(label),n,total,(100*n/total).toFixed(2)].join(','))
  if (combined) {
    assert.equal([...costs.values()].reduce((a,b)=>a+b,0),total)
    stages.push(...rows(costs))
  }
  phases.push(...rows(groups))
  leaves.push(...rows(functions))
  details.push(...rows(breakdown))
}
const cpu = load('browser.cpuprofile')
const hits = new Map()
for (const id of cpu.samples) hits.set(id, (hits.get(id)||0)+1)
const result = load(combined ? 'combined.stereo.browser' : 'batch.browser')
if (combined) {
  const expected = require('./results/exact/hashes.json').combined
  assert.equal(result.hash,expected.webLeft)
  assert.equal(result.rightHash,expected.webRight)
  assert.equal(result.calls,5671168)
  const log = fs.readFileSync(file('native.log'),'utf8').trim().split('\n')
  assert(log.includes('stereo,'+expected.nativeStereo))
  assert(log.includes('PASS'))
}
assert.equal(result.hash,require('./results/batch/left-sha256.json').batch)
assert.equal(result.rows.length,11250)
const parents = new Map(), nodes = new Map()
for(const n of cpu.nodes) {
  nodes.set(n.id,n)
  for(const child of n.children||[]) parents.set(child,n.id)
}
const parts = {prelude:[],chords:[],release:[]}
for(const n of cpu.nodes) {
  if(!hits.has(n.id)) continue
  const stack=[]
  for(let id=n.id;id;id=parents.get(id)) {
    const name=nodes.get(id).callFrame.functionName.replace(/^github.com_cwbudde_algo_piano_piano\./,'')
    stack.push(name)
    const marker=/^profile(Prelude|Chords|Release)$/.exec(name)
    if(marker) {
      parts[marker[1].toLowerCase()].push([stack,hits.get(n.id)])
      break
    }
  }
}
for(const [section,samples] of Object.entries(parts)) {
  summarize('wasm',section,samples)
  const traces=fs.readFileSync(file(section+".traces"),"utf8")
  const native=[]
  for(const trace of traces.split(/^-+\+-+$/m).slice(1)) {
    const lines=trace.trim().split('\n')
    if(!lines[0])continue
    assert.equal(lines.shift().trim().split(/\s+/).pop(),section)
    const count=Number(lines[0].trim().split(/\s+/)[0])
    assert(count>0)
    native.push([lines.map(line=>line.trim().replace(/^\d+\s+/,'').replace(/^github.com\/cwbudde\/algo-piano\/piano\./,'')),count])
  }
  summarize('native',section,native)
}
for (const [name,data] of [['phase',phases],['leaf',leaves],['detail',details],['stage',stages]]) {
  if (!data.length) continue
  fs.writeFileSync(path.join(out,name+'.csv'),['engine,section,'+name+',samples,total,percent',...data,''].join('\n'))
}
