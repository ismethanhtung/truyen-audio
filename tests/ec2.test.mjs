import test from 'node:test'
import {spawnSync} from 'node:child_process'
import assert from 'node:assert/strict'
import {serve} from '../backend/main.mjs'

test('local Studio sends readers to EC2 and stale admin tabs cannot write locally',async t=>{
  const server=serve(null)
  await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve))
  t.after(()=>server.close())
  const base='http://127.0.0.1:'+server.address().port
  const res=await fetch(base+'/thanhtung',{redirect:'manual'})
  assert.equal(res.status,302)
  assert.equal(res.headers.get('location'),'https://truyen-api.thanhtung.xyz/thanhtung')
  for(const path of ['save','import/start','description','login']){
    const r=await fetch(base+'/thanhtung/'+path,{method:'POST',redirect:'manual'})
    assert.equal(r.status,409)
  }
  assert.equal((await fetch(base+'/truyen/18')).status,200)
})

test('chapter, translation and edition commands refuse to write to SQLite',()=>{
  const env={...process.env,DB_DRIVER:'sqlite'}
  for(const args of [
    ['scripts/import-text.mjs','z123','vi','unused.txt'],
    ['scripts/translate.mjs','2','1','2'],
    ['scripts/edition.mjs','audio','2','1','test','unused.wav']
  ]){
    const result=spawnSync(process.execPath,args,{env,encoding:'utf8'})
    assert.equal(result.status,1)
    assert.match(result.stderr,/Không ghi SQLite/)
  }
})
