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
  assert.match(await (await get('/')).text(),/href="\/fanqie\/library\.html">Thư viện</)
  for(const asset of ["/home.js","/sail.svg","/fanqie/library.html","/fanqie/library.css","/fanqie/library.js","/fanqie/rank.html","/fanqie/rank.css","/fanqie/rank.js","/fanqie/search.html","/fanqie/search.css","/fanqie/search.js"])assert.equal((await get(asset)).status,200)
  assert.match(await (await get('/fanqie/library.html')).text(),/Thư viện truyện · Thong Thả/)
  const identity=await get('/css')
  assert.equal(identity.status,200)
  assert.match(await identity.text(),/Thong Thả · Chọn chữ và logo/)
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
 assert.match(readFileSync(dir+'/index.html','utf8'),/data-api="demo"/)
 assert.match(readFileSync(dir+'/css/index.html','utf8'),/Bộ icon app · 25 mẫu/)
 for(const c of JSON.parse(readFileSync(dir+'/stories.json'))[0].chapters)
   assert.equal(readFileSync(dir+'/'+c.id+'.wav').toString('ascii',0,4),'RIFF')
 build(dir+'/live','https://audio.example.org/')
 assert.ok(readFileSync(dir+'/live/index.html','utf8').includes('data-api="https://audio.example.org"'))
 assert.ok(readFileSync(dir+'/live/app.js','utf8').includes('Đã kết nối API'))
 assert.throws(()=>build(dir,'http://audio.example.org'))
})
test('signed Google tokens require correct audience, issuer and verified email',async()=>{
 const {generateKeyPair,SignJWT}=await import('jose')
 const {googleIdentity}=await import('./accounts.mjs')
 const {publicKey,privateKey}=await generateKeyPair('RS256')
 const sign=verified=>new SignJWT({email:'a@example.org',email_verified:verified}).setSubject('123').setProtectedHeader({alg:'RS256'}).setAudience('client').setIssuer('https://accounts.google.com').setIssuedAt().setExpirationTime('1m').sign(privateKey)
 const token=await sign(true)
 assert.equal((await googleIdentity(token,'client',publicKey)).sub,'123')
 await assert.rejects(googleIdentity(token,'other',publicKey))
 await assert.rejects(googleIdentity(await sign(false),'client',publicKey))
})
test('accounts, progress, shelf separation and reader',async t=>{
 const dir=mkdtempSync(tmpdir()+'/library-')
 process.env.DATA_DIR=dir+'/db'
 process.env.BACKUP_DIR=dir+'/backups'
 const {openLibrary}=await import('./db.mjs?accounts')
 const db=openLibrary()
 const server=serve(db)
 await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve))
 t.after(async()=>{await new Promise(resolve=>server.close(resolve));db.close();rmSync(dir,{recursive:true,force:true})})
 const request=(path,body,token)=>fetch('http://127.0.0.1:'+server.address().port+'/api/'+path,{method:body?'POST':'GET',headers:token?{Authorization:'Bearer '+token}:{},body:JSON.stringify(body)})
 const a={email:'test@example.org',password:'correct-123456'}
 const first=await (await request('register',a)).json()
 assert.ok(first.token)
 assert.notEqual(db.prepare('SELECT hash FROM users').get().hash,a.password)
 assert.equal((await request('register',a)).status,409)
 assert.equal((await request('login',{...a,password:'wrong-12345'})).status,401)
 assert.equal((await request('shelf',{story:1,saved:true})).status,401)
 await request('shelf',{story:1,saved:true},first.token)
 await request('shelf',{story:1,page:'a2',seconds:5},first.token)
 assert.equal((await request('shelf',{story:2,page:'a1'},first.token)).status,400)
 const second=await (await request('register',{...a,email:'second@example.org'})).json()
 assert.deepEqual(second.items,[])
 await request('logout',{},first.token)
 assert.equal((await request('shelf',{story:1,saved:true},first.token)).status,401)
 const back=await (await request('login',a)).json()
 assert.equal(back.items[0].saved,1)
 assert.equal(back.items[0].seconds,5)
 const books=await (await request('stories')).json()
 assert.ok(books[1].chapters.length>=1000)
 assert.match((await (await request('pages/z36898237')).json()).source,/read.zongheng.com/)
 assert.match((await (await request('pages/a1')).json()).body,/An nghe/)
 assert.equal((await request('pages/missing')).status,404)
})
test('public mode denies credentials, text import is explicit and persistent',async t=>{
 const dir=mkdtempSync(tmpdir()+'/public-')
 process.env.DATA_DIR=dir+'/db'
 process.env.BACKUP_DIR=dir+'/backups'
 const {openLibrary}=await import('./db.mjs?public')
 const {readText,importChapter}=await import('./scripts/import-text.mjs')
 const db=openLibrary()
 const server=serve(db,false)
 await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve))
 t.after(async()=>{await new Promise(resolve=>server.close(resolve));db.close();rmSync(dir,{recursive:true,force:true})})
 const base='http://127.0.0.1:'+server.address().port+'/api/'
 assert.equal((await (await fetch(base+'me')).json()).disabled,true)
 for(const path of ['login','register','google','shelf'])assert.equal((await fetch(base+path,{method:'POST'})).status,403)
 writeFileSync(dir+'/sample.txt','Đây là văn bản kiểm thử.')
 const body=await readText(dir+'/sample.txt')
 importChapter(db,'z36898237',body,'vi')
 assert.throws(()=>importChapter(db,'z36898237',body,'vi'))
 assert.throws(()=>importChapter(db,'a1',body,'vi'))
 const reopened=openLibrary()
 assert.equal(reopened.prepare('SELECT body FROM pages WHERE id=?').get('z36898237').body,body)
 reopened.close()
})

test('Vietnamese home uses local sail artwork and links to the last chapter',async()=>{
 const {renderHome}=await import('./public/home.js')
 const ordered=Array.from({length:10},(_,i)=>({
  id:i+1,title:'Truyện '+i,author:'An',
  chapters:[{id:'a',seq:1,title:'Mở đầu'},{id:'b',seq:90,title:'第90章'}]
 }))
 const html=renderHome({ordered,slide:0,rankPage:0,recent:[],href:(b,c)=>'#read/'+b.id+'/'+c.id,
  esc:String,kind:()=>'Kỳ ảo',hasAudio:()=>false,jacket:()=>''})
 assert.match(html,/href="#read\/1\/b"/)
 assert.match(html,/class="muye-home-recommend-block"/)
 assert.match(html,/class="muye-bottom-choiceness"/)
 assert.match(html,/Chương 90/)
 assert.match(html,/data-rank-page="1"/)
 assert.match(html,/data-author="An"/)
 assert.match(html,/#library\/K%E1%BB%B3%20%E1%BA%A3o/)
 assert.doesNotMatch(html,/\p{Script=Han}|fanqie/u)
 const css=readFileSync('public/style.css','utf8')
 assert.match(css,/url\(\/sail.svg\)/)
 assert.doesNotMatch(css,/url\([^)]*(?:banner-\d+\.jpg|fanqie)/)
})

import {loadConverter} from './scripts/vietphrase.mjs'
test('VietPhrase formats narration, dialogue and Kiếm Lai names', () => {
  const c = loadConverter('dict')
  assert.equal(c.convert('hắn nói：“吴爷爷！”\n　　陈平安。hắn nhìn 宁姚。'), 'Hắn nói: “Ông Ngô!”\nTrần Bình An. Hắn nhìn Ninh Diêu.')
  assert.equal(c.convert('gọi “山下”，rồi đi。'), 'Gọi “dưới núi”, rồi đi.')
  assert.equal(c.convert(''), '')
  assert.equal(c.convertTitle('第12章 小巷'), 'Chương 12 — Hẻm nhỏ')
})

import {inspectBody} from './scripts/audit-vietphrase.mjs'
test('translation audit counts Han occurrences inside nonempty reader paragraphs', () => {
  assert.deepEqual(inspectBody('sạch\n\n có 诸mặt诸\n 了thoáng𠀀'), {
    paragraphs:3, issues:[[2,'诸诸'],[3,'了𠀀']]
  })
  assert.deepEqual(inspectBody(''), {paragraphs:0, issues:[]})
})

test('Kiếm Lai rank opens its book page with the complete Vietnamese reader directory', () => {
  const html = readFileSync('public/test/kiem-lai.html','utf8')
  const index = JSON.parse(readFileSync('public/test/chapters/index.json'))
  assert.match(readFileSync('public/fanqie/data.js','utf8'), /"name": "Kiếm Lai"[^}]*"href": "\/test\/kiem-lai.html"/)
  const ids = Array.from(html.matchAll(/href="\/test\/read.html\?c=(\d+)&amp;lang=vi"><span>/g), m => Number(m[1]))
  assert.deepEqual(ids,index.chapters.map(c=>c.id))
  assert.match(html, /class="jacket"/)
  assert.match(html, /href="\/test\/read.html\?c=1222&amp;lang=vi">Chương 1.222/)
  assert.match(html,/Ch\. 12<\/span>Hẻm nhỏ/)
})

test('library page filters real catalog fields and adapts to mobile', () => {
  const html = readFileSync('public/fanqie/library.html','utf8')
  const css = readFileSync('public/fanqie/library.css','utf8')
  const js = readFileSync('public/fanqie/library.js','utf8')
  assert.match(html,/width=device-width, initial-scale=1/)
  assert.match(html,/lib-tabbar/)
  assert.match(css,/@media \(max-width: 768px\)/)
  assert.match(css,/@media \(max-width: 480px\)/)
  assert.match(css,/\.lib-cover \{\s+flex: none;\s+width: 126px;\s+height: 157px;/)
  assert.match(js,/fetch\('\/api\/stories'/)
  assert.match(js,/PAGE_SIZE = 18/)
  assert.doesNotMatch(js,/Math\.random|fanqienovel/)
})

test('rank page ranks real catalog fields and adapts to mobile', () => {
  const html = readFileSync('public/fanqie/rank.html','utf8')
  const css = readFileSync('public/fanqie/rank.css','utf8')
  const js = readFileSync('public/fanqie/rank.js','utf8')
  assert.match(html,/Bảng xếp hạng · Thong Thả/)
  assert.match(html,/lib-tabbar/)
  assert.match(css,/@media \(max-width: 768px\)/)
  assert.match(css,/@media \(max-width: 480px\)/)
  assert.match(css,/\.rank-cover \{[^}]*width: 112px;[^}]*height: 156px;/)
  assert.match(css,/#e3b87a/)
  assert.match(js,/fetch\('\/api\/stories'/)
  assert.doesNotMatch(js,/Math\.random|fanqienovel/)
})

test('search page searches real catalog with suggestions and adapts to mobile', () => {
  const html = readFileSync('public/fanqie/search.html','utf8')
  const css = readFileSync('public/fanqie/search.css','utf8')
  const js = readFileSync('public/fanqie/search.js','utf8')
  assert.match(html,/Tìm kiếm truyện · Thong Thả/)
  assert.match(html,/lib-tabbar/)
  assert.match(css,/@media \(max-width: 768px\)/)
  assert.match(css,/@media \(max-width: 480px\)/)
  assert.match(css,/\.search-cover \{[^}]*width: 120px;[^}]*height: 160px;/)
  assert.match(css,/linear-gradient\(90deg, #ff9e00, #ff4d00\)/)
  assert.match(js,/fetch\('\/api\/stories'/)
  assert.match(js,/PAGE_SIZE = 10/)
  assert.match(js,/thongtha-search-recent/)
  assert.doesNotMatch(js,/Math\.random|fanqienovel/)
  for (const f of ['public/fanqie/app.js','public/fanqie/rank.js','public/fanqie/library.js'])
    assert.match(readFileSync(f,'utf8'),/\/fanqie\/search\.html/)
})
