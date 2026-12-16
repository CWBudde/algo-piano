// Use the same strike response as the exact timing study, even in a dirty tree.
const fs = require('node:fs')
const path = require('node:path')
const d = process.env.D
for (const prefix of ['', 'web_']) {
  const overlay = require(path.resolve(d,prefix+'combined.json'))
  for (const name of ['data.go','dynamics.go']) {
    const source = path.resolve(d,name)
    fs.accessSync(source)
    overlay.Replace[path.resolve('dynamics',name)] = source
  }
  if (!prefix) overlay.Replace[path.resolve('piano/profile_dwg_test.go')] = path.join(__dirname,'profile_native.go.in')
  fs.writeFileSync(path.join(d,prefix+'profile_combined.json'),JSON.stringify(overlay))
}
