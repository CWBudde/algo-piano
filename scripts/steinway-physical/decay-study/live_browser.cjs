// Run the demo's audio callback on a blank page. No HTTP listener or audio files.
const { chromium } = require('playwright')
const fs = require('node:fs')
const path = require('node:path')
const dir = process.env.D
const main = fs.readFileSync('web/main.js', 'utf8')
const begin = main.indexOf('outputNode.onaudioprocess = ')
const end = main.indexOf('outputNode.connect(audioContext.destination)', begin)
if (begin < 0 || end < 0 || !main.includes('SCRIPT_BUFFER_SIZE = 256')) throw Error('demo changed')
const callback = main.slice(begin, end)
const events = JSON.parse(fs.readFileSync(path.join(dir, 'events.json')))
  .filter(e => e.time < 60 && (e.type === 176 || (e.key >= 48 && e.key <= 83)))
const profile = process.argv.includes('--profile')
const stereo = process.argv.includes('--stereo')
const exact = process.argv.includes('--exact') ? process.argv.slice(process.argv.indexOf('--exact')+1) : null
if (exact && (!exact.length || exact.some(m=>!['batch','reuse','primary','combined','secondary','injection'].includes(m)))) throw Error('invalid exact modes')
const batch = !!exact || profile || process.argv.includes('--batch')
const smoke = process.argv.includes('--smoke')
let reference
async function run(browser, mode) {
  const page = await browser.newPage()
  page.on('pageerror', e => console.error(e))
  page.on('console', m => { if (m.type() === 'error') console.error(m.text()) })
  await page.route('**/*', route => {
    const file = new URL(route.request().url()).pathname.slice(1)
    if (!file) return route.fulfill({ contentType: 'text/html', body: '<body></body>' })
    if (file!==mode+'.wasm' && !['keyboard.wasm','cpu.wasm','batch.wasm','wasm_exec.js','axis.wasm','filtered.wasm','bank.gz'].includes(file)) return route.abort()
    return route.fulfill({contentType:file.endsWith('.js')?'text/javascript':'application/octet-stream',
      path:path.join(dir,'web',file)})
  })
  await page.goto('http://127.0.0.1/')
  await page.addScriptTag({url:'/wasm_exec.js'})
  const session = profile && await page.context().newCDPSession(page)
  if (session) {
    await session.send('Profiler.enable')
    await session.send('Profiler.setSamplingInterval', {interval: 500})
    await session.send('Profiler.start')
  }
  const result = await page.evaluate(async ({mode,events,callback,seconds,batch,profile,exact,stereo}) => {
    const load = async name => (await fetch('/'+name)).arrayBuffer()
    window.useVector = batch || mode === 'vector'
    window.useBatch = batch && mode !== 'vector'
    window.useCheap = mode === 'cheap'
    const go = new Go()
    let kernel, calls = 0
    go.importObject.piano = {available:()=>0, advance:()=>{throw Error('wrong model')},
      primary:(v,n)=>{calls++;kernel.primary(v,n)}, disperse:(v,u)=>{calls++;kernel.disperse(v,u)}, batch:(v,n)=>{calls++;kernel.batch(v,n)}}
    const {instance} = await WebAssembly.instantiate(await load(exact?mode+'.wasm':batch?'batch.wasm':mode==='original'?'keyboard.wasm':'cpu.wasm'),go.importObject)
    const memory = instance.exports.mem
    kernel = (await WebAssembly.instantiate(await load(['secondary','injection'].includes(mode)?'filtered.wasm':'axis.wasm'),{go:{mem:memory}})).instance.exports
    go.run(instance)
    const ctx = new AudioContext({sampleRate:48000})
    wasmInit(ctx.sampleRate)
    if(!wasmLoadBank('dwg','yamaha-c3',new Uint8Array(await load('bank.gz'))) ||
       !wasmSetStringModel('dwg','','yamaha-c3')) throw Error('DWG load failed')
    let cursor=0, frames=0
    const demo={advance(n,rate) {
      frames+=n
      while(cursor<events.length && events[cursor].time<frames/rate){
        const e=events[cursor++]
        if(e.type===144) wasmNoteOn(e.key,e.value)
        else if(e.type===128) wasmNoteOff(e.key)
        else wasmSetSustain(e.value>=64)
      }
    }}
    const node=ctx.createScriptProcessor(256,0,2)
    const muted=ctx.createGain()
    muted.gain.value=0
    const render=new Function('outputNode','audioContext','wasmMemory','demo',
      'let wasmMemoryBuffer, audioReady=true; const RENDER_CHUNK_FRAMES=128;'+callback+';return outputNode.onaudioprocess')(node,ctx,memory,demo)
    // Keep an explicit parent frame for each section of the CPU profile.
    // Label by the first sample in a callback, as in the live report.
    function profilePrelude(e) { render(e) }
    function profileChords(e) { render(e) }
    function profileRelease(e) { render(e) }
    const rows=[], pcm=new Float32Array(seconds*48000)
    const right = stereo && new Float32Array(pcm.length)
    let start, prev, peak=0
    await ctx.resume()
    await new Promise((resolve,reject)=>{
      const timer=setTimeout(()=>reject(Error('audio timeout '+frames)),seconds*5000+10000)
      node.onaudioprocess=e=>{
        try{
          const now=performance.now()
          if(!frames) start=prev=now
          if (!profile) render(e)
          else if (frames < 39*48000) profilePrelude(e)
          else if (frames < 57*48000) profileChords(e)
          else profileRelease(e)
          const elapsed=performance.now()-now
          const left=e.outputBuffer.getChannelData(0)
          pcm.set(left,frames-256)
          if (right) right.set(e.outputBuffer.getChannelData(1),frames-256)
          for(const x of left)peak=Math.max(peak,Math.abs(x))
          rows.push([elapsed,now-prev,now-start])
          prev=now
          if(frames>=pcm.length){
            clearTimeout(timer);node.onaudioprocess=null;node.disconnect();resolve()
          }
        }catch(e){reject(e)}
      }
      node.connect(muted).connect(ctx.destination)
    })
    await ctx.close()
    if(!(peak>0 && Number.isFinite(peak))|| (mode==='vector' && !calls) ||
      (seconds===60 && cursor!==events.length))throw Error('invalid render')
    const digest=async data=>Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',data.buffer)),x=>x.toString(16).padStart(2,'0')).join('')
    const hash=await digest(pcm)
    const rightHash=right ? await digest(right) : undefined
    // Transfer only after timing, for a per-section comparison in memory.
    const chunks=[]
    if(!exact && batch && mode!=='batch'){
      const bytes=new Uint8Array(pcm.buffer)
      for(let i=0;i<bytes.length;i+=32768)
        chunks.push(btoa(String.fromCharCode(...bytes.subarray(i,i+32768))))
    }
    return {peak,hash,rightHash,calls,rows,chunks}
  },{mode,events,callback,batch,profile,exact,stereo,seconds:smoke?2:60})
  if (session) {
    const data = await session.send('Profiler.stop')
    await session.detach()
    fs.writeFileSync(path.join(dir, 'browser.cpuprofile'), JSON.stringify(data.profile))
  }
  if (result.chunks.length) {
    const bytes=Buffer.concat(result.chunks.map(c=>Buffer.from(c,'base64')))
    const pcm=new Float32Array(bytes.buffer,bytes.byteOffset,bytes.length/4)
    if(mode==='vector') reference=pcm
    else if (!smoke) {
      result.residual=[]
      for(const [a,b] of [[0,60],[0,39],[39,57],[57,60]]){
        let energy=0,error=0,peakError=0
        for(let i=a*48000;i<b*48000;i++){
          const delta=pcm[i]-reference[i]
          energy+=reference[i]**2
          error+=delta**2
          peakError=Math.max(peakError,Math.abs(delta))
        }
        result.residual.push({start:a,end:b,relative_db:10*Math.log10(error/energy),peakError})
      }
    }
  }
  delete result.chunks
  console.log(mode,result.rows.length,result.calls,result.peak,result.hash,result.rows.at(-1))
  if (exact && !smoke && result.hash !== '98ebd4c883ac974d73d7eb955a1878aa0c5852f13cc3859d4ed480449aab8ada') throw Error('PCM mismatch')
  if (!smoke) fs.writeFileSync(path.join(dir,mode+(process.argv.includes('--repeat')?'.repeat':'')+(stereo?'.stereo':'')+'.browser'),JSON.stringify(result))
  await page.close()
}
;(async()=>{
 const b=await chromium.launch({executablePath:process.env.CHROME,args:['--autoplay-policy=no-user-gesture-required','--disable-dev-shm-usage']})
 try {
  console.log(b.version())
  for(const mode of (exact || (profile?['batch']:batch?['vector','batch','cheap']:smoke?['vector']:['original','vector','scalar'])))await run(b,mode)
 } finally {await b.close()}
})().catch(e=>{console.error(e);process.exitCode=1})
