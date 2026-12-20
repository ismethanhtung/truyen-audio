import test from 'node:test'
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
