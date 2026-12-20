import test from 'node:test'
import {spawnSync} from 'node:child_process'
import assert from 'node:assert/strict'
import {serve} from '../backend/main.mjs'
import {createServer} from 'node:http'
import {serveLocalStudio} from '../backend/local-studio.mjs'

test('local Studio renders a login on localhost without opening a DB',async t=>{
  const server=serve(null)
  await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve))
  t.after(()=>server.close())
  const base='http://127.0.0.1:'+server.address().port
  const res=await fetch(base+'/thanhtung',{redirect:'manual'})
  assert.equal(res.status,200)
  assert.match(await res.text(),/Mật khẩu quản trị/)
  const r=await fetch(base+'/thanhtung/import/start',{method:'POST',headers:{'content-type':'application/json'},body:'{}'})
  assert.equal(r.status,400)
  assert.equal((await fetch(base+'/truyen/18')).status,200)
})

test('localhost Studio forwards sessions and selected jobs to EC2 only',async t=>{
  const token='a'.repeat(64)
  const requests=[]
  const deps={
    async fetcher(url,opts){
      const path=new URL(url).pathname
      requests.push([url,opts])
      if(path==='/thanhtung/login')return new Response('OK',{headers:{'set-cookie':'story_admin='+token+'; Path=/thanhtung; HttpOnly; SameSite=Strict; Secure'}})
      if(path==='/thanhtung/decode.js')return new Response('/* authenticated */')
      if(path==='/thanhtung/books')return Response.json([{id:8,original_title:'书',original_author:'作者'}])
      if(path==='/thanhtung/import/start')return Response.json({state:'running'})
      return new Response('missing',{status:404})
    },
    async stored(data){
      assert.deepEqual(data,{limit:100,query:'sách'})
      return {items:[{title:'Sách mẫu'}],limit:100}
    },
    async browse(db,converter,data){
      assert.equal(db,null)
      assert.deepEqual(data,{section:'all',page:1})
      return {items:[{originalTitle:'书',originalAuthor:'作者'}]}
    }
  }
  const server=createServer((q,r)=>serveLocalStudio(q,r,new URL(q.url,'http://localhost').pathname,()=>{},deps))
  await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve))
  t.after(()=>server.close())
  const base='http://127.0.0.1:'+server.address().port
  const cookie='story_admin='+token
  const post=(path,data,headers={})=>fetch(base+'/thanhtung/'+path,{method:'POST',
    headers:{'content-type':'application/json',cookie,...headers},body:JSON.stringify(data)})
  const wrong=await post('login',{password:'test'},{origin:'https://elsewhere.test'})
  assert.equal(wrong.status,403)
  assert.equal(requests.length,0)
  const denied=await post('catalog2/list',{limit:100,query:'sách'},{cookie:''})
  assert.equal(denied.status,401)
  assert.equal(requests.length,0)
  const login=await post('login',{password:'test'})
  assert.match(login.headers.get('set-cookie'),/Path=\/thanhtung; HttpOnly; SameSite=Strict; Secure/)
  const page=await fetch(base+'/thanhtung',{headers:{cookie}})
  assert.match(await page.text(),/Danh mục TXT80/)
  assert.equal(requests[1][1].headers.Cookie,cookie)
  const savedCatalog=await post('catalog2/list',{limit:100,query:'sách'})
  assert.deepEqual(await savedCatalog.json(),{items:[{title:'Sách mẫu'}],limit:100})
  assert.equal(new URL(requests.at(-1)[0]).pathname,'/thanhtung/decode.js')
  const cat=await post('import/catalog',{section:'all',page:1})
  assert.equal((await cat.json()).items[0].possibleStory,8)
  const blocked=await post('import/start',{section:'all',page:1,rights:true})
  assert.equal(blocked.status,400)
  const started=await post('import/start',{links:'https://www.txt80.cc/qita/txt11.html',rights:true,limit:5000})
  assert.equal((await started.json()).state,'running')
  const [url,opts]=requests.at(-1)
  assert.equal(url,'https://truyen-api.thanhtung.xyz/thanhtung/import/start')
  assert.equal(opts.headers.Origin,'https://truyen-api.thanhtung.xyz')
  assert.deepEqual(JSON.parse(opts.body),{links:'https://www.txt80.cc/qita/txt11.html',rights:true})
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
