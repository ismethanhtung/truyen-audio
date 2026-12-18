import test from 'node:test'
import assert from 'node:assert/strict'
import {mkdtempSync,rmSync,readFileSync,writeFileSync,readdirSync,copyFileSync} from 'node:fs'
import {tmpdir} from 'node:os'
import {execFileSync} from 'node:child_process'
import {DatabaseSync} from 'node:sqlite'
import {serve} from './server.mjs'

test('API and recovery',async t=>{
  const dir=mkdtempSync(tmpdir()+'/audio-')
  t.after(()=>rmSync(dir,{recursive:true,force:true}))
  process.env.DATA_DIR=dir+'/db'
  process.env.BACKUP_DIR=dir+'/backups'
  const {openLibrary,snapshot,tick}=await import('./db.mjs?test')
  const db=openLibrary()
  const server=serve(db)
  await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve))
  const get=(path,range)=>fetch('http://127.0.0.1:'+server.address().port+path,{headers:range?{range}:{}})
  assert.match(await (await get('/')).text(),/<audio/)
  assert.equal(await (await get('/api/health')).text(),'ok')
  assert.equal((await get("/api/stories")).headers.get("access-control-allow-origin"),"*")
  assert.equal((await (await get('/api/stories')).json())[0].chapters.length,2)
  const path='/api/audio/1'
  const wav=readFileSync('seed/1.wav')
  assert.deepEqual(Buffer.from(await (await get(path)).arrayBuffer()),wav)
  assert.equal(await (await get(path,'bytes=0-3')).text(),'RIFF')
  assert.equal((await get(path,'bytes=-4')).status,206)
  assert.equal((await get(path,'bytes=99999999-')).status,416)
  assert.equal((await get('/api/audio/99')).status,404)
  await new Promise(resolve=>server.close(resolve))
  db.close()
  const file=dir+'/db/library.sqlite'
  const edit=new DatabaseSync(file)
  edit.exec("UPDATE stories SET title='Custom'")
  edit.close()
  const backup=snapshot()
  tick()
  for(let i=0;i<17;i++)snapshot(true)
  assert.equal(readdirSync(dir+'/backups').filter(n=>n.startsWith('auto')).length,16)
  const restore=dir+'/backups/restore.sqlite'
  writeFileSync(restore,'broken')
  const run=()=>execFileSync(process.execPath,['db.mjs','restore'],{stdio:'pipe'})
  const before=readFileSync(file)
  assert.throws(run)
  assert.deepEqual(readFileSync(file),before)
  rmSync(file)
  openAfterReset()
  function openAfterReset(){
    copyFileSync(backup,restore)
    const restored=openLibrary()
    assert.equal(restored.prepare('SELECT title FROM stories').get().title,'Custom')
    restored.close()
  }
  const changed=new DatabaseSync(file)
  changed.exec("UPDATE stories SET title='Changed'")
  changed.close()
  run()
  const restored=openLibrary()
  assert.equal(restored.prepare('SELECT title FROM stories').get().title,'Custom')
  assert.deepEqual(Buffer.from(restored.prepare('SELECT audio FROM chapters WHERE id=1').get().audio),wav)
  restored.close()
})

test('Vercel demo and EC2 builds',async t=>{
  const {build}=await import('./scripts/build.mjs')
  const dir=mkdtempSync(tmpdir()+'/build-')
  t.after(()=>rmSync(dir,{recursive:true,force:true}))
  build(dir)
  assert.match(readFileSync(dir+'/index.html','utf8'),/stories.json/)
  for(const c of JSON.parse(readFileSync(dir+'/stories.json'))[0].chapters)
    assert.equal(readFileSync(dir+'/'+c.id+'.wav').toString('ascii',0,4),'RIFF')
  build(dir+'/live','https://audio.example.org/')
  const html=readFileSync(dir+'/live/index.html','utf8')
  assert.ok(html.includes('https://audio.example.org/api/stories'))
  assert.ok(html.includes('https://audio.example.org/api/audio/'))
  assert.throws(()=>build(dir,'http://audio.example.org'))
})

test('connection badge distinguishes API failure, recovery and static data',async t=>{
  const {runInNewContext}=await import('node:vm')
  const {build}=await import('./scripts/build.mjs')
  const dir=mkdtempSync(tmpdir()+'/badge-')
  t.after(()=>rmSync(dir,{recursive:true,force:true}))
  for(const origin of [undefined,'https://audio.example.org']){
    build(dir,origin)
    const script=readFileSync(dir+'/index.html','utf8').split('<script type="module">')[1].split('</script>')[0]
    const nodes={}
    const document={
      querySelector:key=>nodes[key]??={dataset:{},append(){}},
      createElement:()=>({append(){},setAttribute(){},lastChild:{}}),
      addEventListener(){}
    }
    let ok=false
    const ctx={document,window:document,setInterval(){},AbortSignal,
      fetch:async()=>({ok,json:async()=>JSON.parse(readFileSync('seed/stories.json'))})}
    runInNewContext(script,ctx)
    await new Promise(resolve=>setImmediate(resolve))
    assert.equal(nodes['#connection'].dataset.state,'error')
    assert.equal(nodes['#retry'].hidden,false)
    ok=true
    nodes['#retry'].onclick()
    await new Promise(resolve=>setImmediate(resolve))
    assert.equal(nodes['#connection'].dataset.state,origin?'ok':'demo')
    assert.equal(nodes['#retry'].hidden,true)
  }
})
