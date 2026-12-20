import test from 'node:test'
import assert from 'node:assert/strict'
import {mkdtempSync,rmSync,readFileSync,writeFileSync,readdirSync,copyFileSync} from 'node:fs'
import {tmpdir} from 'node:os'
import {execFileSync} from 'node:child_process'
import {DatabaseSync} from 'node:sqlite'
import {serve} from '../backend/main.mjs'

process.env.LEGACY_CHAPTER_DIR='tests/fixtures/kiem-lai'

test('API and recovery',async t=>{
  const dir=mkdtempSync(tmpdir()+'/audio-')
  t.after(()=>rmSync(dir,{recursive:true,force:true}))
  process.env.DATA_DIR=dir+'/db'
  process.env.BACKUP_DIR=dir+'/backups'
  const {openLibrary,snapshot,tick}=await import('../backend/db.mjs?test')
  const db=openLibrary()
  const server=serve(db)
  await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve))
  const get=(path,range)=>fetch('http://127.0.0.1:'+server.address().port+path,{headers:range?{range}:{}})
  assert.match(await (await get('/')).text(),/href="\/thu-vien">Thư viện</)
  for(const asset of ["/home.js","/sail.svg","/thu-vien","/fanqie/library.css","/fanqie/library.js","/bang-xep-hang","/fanqie/rank.css","/fanqie/rank.js","/tim-kiem","/fanqie/search.css","/fanqie/search.js"])assert.equal((await get(asset)).status,200)
  for(const path of ['/','/truyen/2','/tu-truyen','/thu-vien','/bang-xep-hang','/tim-kiem']){
    const page=await get(path)
    assert.equal(page.status,200)
    const html=await page.text()
    assert.match(html,/class="thongtha-topbar"/)
    assert.match(html,/href="\/tu-truyen">Tủ truyện/)
    assert.match(html,/class="tt-app-icon"[^>]*><img src="\/fanqie\/assets\/img\/logo-header\.png"/)
    assert.match(html,/class="tt-guest-links" hidden/)
    assert.match(html,/class="tt-avatar"[^>]* hidden/)
  }
  assert.match(await (await get('/tu-truyen')).text(),/id="shelfRows"/)
  assert.match(await (await get('/shared/legacy-shelf.js')).text(),/location.replace/)
  assert.match(await (await get('/test/ben-ke/')).text(),/legacy-shelf\.js/)
  assert.match(await (await get('/thu-vien')).text(),/Thư viện truyện · Thong Thả/)
  assert.equal((await get('/_local/library-preview')).status,404)
  for(const [old,canonical] of [['/fanqie/library.html','/thu-vien'],['/fanqie/rank.html','/bang-xep-hang'],['/fanqie/search.html','/tim-kiem']]){
    const moved=await fetch('http://127.0.0.1:'+server.address().port+old+'?q=kiem&page=2',{redirect:'manual'})
    assert.equal(moved.status,308)
    assert.equal(moved.headers.get('location'),canonical+'?q=kiem&page=2')
  }
  const identity=await get('/css')
  assert.equal(identity.status,200)
  assert.match(await identity.text(),/Thong Thả · Chọn chữ và logo/)
  for(const path of ['/dang-nhap','/dang-ky','/tai-khoan']){
    const page=await get(path)
    assert.equal(page.status,200)
    const html=await page.text()
    assert.match(html,/class="thongtha-topbar" data-page="auth"/)
    assert.match(html,/class="tt-auth-nav"/)
    assert.match(html,/id="accountForm"[^>]* hidden/)
  }
  assert.match((await get('/account/account.js')).headers.get('content-type'),/javascript/)
  const video=await get('/account/ambient.mp4','bytes=0-11')
  assert.equal(video.status,206)
  assert.match(video.headers.get('content-type'),/video\/mp4/)
  assert.equal(Buffer.from(await video.arrayBuffer()).toString('ascii',4,8),'ftyp')
  assert.equal((await get('/account/ambient.mp4','bytes=-0')).status,416)
  assert.equal(await (await get('/api/health')).text(),'ok')
  assert.equal((await get("/api/stories")).headers.get("access-control-allow-origin"),"*")
  assert.equal((await (await get('/api/stories')).json())[0].chapters.length,2)
  const toc=await (await get('/api/books/2')).json()
  assert.equal(toc.total,toc.chapters.length)
  assert.ok(toc.chapters.every(c=>!/\p{Script=Han}/u.test(c.title)))
  assert.deepEqual(toc.chapters.slice(0,2).map(c=>[c.id,c.title]),[[1,'Chương 1 — Kinh Trập'],[2,'Chương 2 — Mở cửa']])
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
  const run=()=>execFileSync(process.execPath,['backend/db.mjs','restore'],{stdio:'pipe'})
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
 const {build}=await import('../scripts/build.mjs')
 const dir=mkdtempSync(tmpdir()+'/build-')
 t.after(()=>rmSync(dir,{recursive:true,force:true}))
 build(dir,'demo')
 assert.match(readFileSync(dir+'/index.html','utf8'),/data-api="demo"/)
 assert.match(readFileSync(dir+'/account/index.html','utf8'),/data-public="true"/)
 assert.match(readFileSync(dir+'/account/index.html','utf8'),/data-accounts="false"/)
 const library=readFileSync(dir+'/thu-vien/index.html','utf8')
 assert.match(library,/data-public="true"/)
 assert.match(library,/data-catalog-preview="false"/)
 assert.doesNotMatch(library,/data-catalog-live="true"/)
 assert.throws(()=>readFileSync(dir+'/fanqie/library.html'))
 assert.match(library,/class="thongtha-topbar" data-page="library"/)
 assert.match(library,/id="libSearchForm"/)
 assert.throws(()=>readFileSync(dir+'/novel/kiem-lai-toc.json'))
 assert.equal(JSON.parse(readFileSync(dir+'/stories.json')).length,1)
 build(dir+'/default',undefined,{production:true})
 for(const page of ['index.html','account/index.html','shelf/index.html','novel/reader.html'])
   assert.match(readFileSync(dir+'/default/'+page,'utf8'),/data-accounts="true"/,page)
 build(dir+'/preview',undefined,{production:false})
 assert.match(readFileSync(dir+'/preview/account/index.html','utf8'),/data-accounts="false"/)
 const config=JSON.parse(readFileSync('vercel.json','utf8'))
 assert.deepEqual(config.rewrites.filter(r=>r.source.startsWith('/api/')).map(r=>[r.source,r.destination]),
   ['me','login','register','logout','google','shelf'].map(x=>['/api/'+x,'https://truyen-api.thanhtung.xyz/api/'+x]))
 assert.match(readFileSync(dir+'/default/index.html','utf8'),/data-api="https:\/\/truyen-api\.thanhtung\.xyz"/)
 assert.match(readFileSync(dir+'/default/thu-vien/index.html','utf8'),/data-catalog-live="true"/)
 assert.throws(()=>readFileSync(dir+'/default/stories.json'))
 assert.throws(()=>readFileSync(dir+'/AdminPanel/studio.html'))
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
 const {googleIdentity}=await import('../backend/auth.mjs')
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
 const {openLibrary}=await import('../backend/db.mjs?accounts')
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
 assert.equal(books[1].chapters.length,2)
 assert.match((await (await request('pages/z36898237')).json()).source,/read.zongheng.com/)
 assert.match((await (await request('pages/a1')).json()).body,/An nghe/)
 assert.equal((await request('pages/missing')).status,404)
})
test('public mode denies credentials, text import is explicit and persistent',async t=>{
 const dir=mkdtempSync(tmpdir()+'/public-')
 process.env.DATA_DIR=dir+'/db'
 process.env.BACKUP_DIR=dir+'/backups'
 const {openLibrary}=await import('../backend/db.mjs?public')
 const {readText,importChapter}=await import('../scripts/import-text.mjs')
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
 const {renderHome}=await import('../src/legacy/home.js')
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
 const css=readFileSync('src/legacy/style.css','utf8')
 assert.match(css,/url\(\/sail.svg\)/)
 assert.doesNotMatch(css,/url\([^)]*(?:banner-\d+\.jpg|fanqie)/)
})

import {loadConverter} from '../backend/vietphrase.mjs'
test('VietPhrase formats narration, dialogue and Kiếm Lai names', () => {
  const c = loadConverter('dict')
  assert.equal(c.convert('hắn nói：“吴爷爷！”\n　　陈平安。hắn nhìn 宁姚。'), 'Hắn nói: “Ông Ngô!”\nTrần Bình An. Hắn nhìn Ninh Diêu.')
  assert.equal(c.convert('gọi “山下”，rồi đi。'), 'Gọi “dưới núi”, rồi đi.')
  assert.equal(c.convert(''), '')
  assert.equal(c.convertTitle('第12章 小巷'), 'Chương 12 — Hẻm nhỏ')
})

import {inspectBody} from '../scripts/audit-vietphrase.mjs'
test('translation audit counts Han occurrences inside nonempty reader paragraphs', () => {
  assert.deepEqual(inspectBody('sạch\n\n có 诸mặt诸\n 了thoáng𠀀'), {
    paragraphs:3, issues:[[2,'诸诸'],[3,'了𠀀']]
  })
  assert.deepEqual(inspectBody(''), {paragraphs:0, issues:[]})
})

test('Kiếm Lai cards and reader use the common novel paths', () => {
  const data = readFileSync('src/constants/home.js','utf8')
  const reader = readFileSync('src/components/ReaderView/reader.html','utf8')
  const readerJs = readFileSync('src/components/ReaderView/reader.js','utf8')
  assert.match(data, /"?name"?: "Kiếm Lai"[^}]*"?href"?: "\/truyen\/2"/)
  assert.match(reader, /href="\/truyen\/2"/)
  assert.match(readerJs, /history.replaceState[^\n]*'\/truyen\/'/)
})

test('library page filters real catalog fields and adapts to mobile', () => {
  const html = readFileSync('src/components/LibraryView/library.html','utf8')
  const css = readFileSync('src/components/LibraryView/library.css','utf8')
  const js = readFileSync('src/components/LibraryView/library.js','utf8')
  assert.match(html,/width=device-width, initial-scale=1/)
  assert.match(html,/lib-tabbar/)
  assert.match(css,/@media \(max-width: 768px\)/)
  assert.match(css,/@media \(max-width: 480px\)/)
  assert.match(css,/\.lib-cover \{\s+flex: none;\s+width: 126px;\s+height: 157px;/)
  assert.match(js,/getBooks\(\)/)
  assert.match(js,/PAGE_SIZE = 18/)
  assert.doesNotMatch(js,/Math\.random|fanqienovel/)
})

test('rank page ranks real catalog fields and adapts to mobile', () => {
  const html = readFileSync('src/components/LeaderboardView/rank.html','utf8')
  const css = readFileSync('src/components/LeaderboardView/rank.css','utf8')
  const js = readFileSync('src/components/LeaderboardView/rank.js','utf8')
  assert.match(html,/Bảng xếp hạng · Thong Thả/)
  assert.match(html,/lib-tabbar/)
  assert.match(css,/@media \(max-width: 768px\)/)
  assert.match(css,/@media \(max-width: 480px\)/)
  assert.match(css,/\.rank-cover \{[^}]*width: 112px;[^}]*height: 156px;/)
  assert.match(css,/#e3b87a/)
  assert.match(js,/getBooks\(\)/)
  assert.doesNotMatch(js,/Math\.random|fanqienovel/)
})

test('search page searches real catalog with suggestions and adapts to mobile', () => {
  const html = readFileSync('src/components/SearchView/search.html','utf8')
  const css = readFileSync('src/components/SearchView/search.css','utf8')
  const js = readFileSync('src/components/SearchView/search.js','utf8')
  assert.match(html,/Tìm kiếm truyện · Thong Thả/)
  assert.match(html,/lib-tabbar/)
  assert.match(css,/@media \(max-width: 768px\)/)
  assert.match(css,/@media \(max-width: 480px\)/)
  assert.match(css,/\.search-cover \{[^}]*width: 120px;[^}]*height: 160px;/)
  assert.match(css,/linear-gradient\(90deg, #ff9e00, #ff4d00\)/)
  assert.match(js,/getBooks\(\)/)
  assert.match(js,/PAGE_SIZE = 10/)
  assert.match(js,/thongtha-search-recent/)
  assert.doesNotMatch(js,/Math\.random|fanqienovel/)
  for (const f of ['src/components/Topbar/topbar.html','src/components/LeaderboardView/rank.js','src/components/LibraryView/library.js'])
    assert.match(readFileSync(f,'utf8'),/\/tim-kiem/)
})

test('admin authenticates and imports complete stories transactionally', async t => {
  const db=new DatabaseSync(':memory:')
  db.exec('CREATE TABLE stories(id INTEGER PRIMARY KEY,title TEXT,author TEXT);CREATE TABLE chapters(id INTEGER PRIMARY KEY,story_id INTEGER,title TEXT)')
  const {migrate}=await import('../backend/models.mjs')
  migrate(db)
  const server=serve(db)
  await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve))
  t.after(async()=>{await new Promise(resolve=>server.close(resolve));db.close()})
  const url='http://127.0.0.1:'+server.address().port+'/thanhtung/'
  let cookie=''
  const post=(path,data)=>fetch(url+path,{method:'POST',headers:{'Content-Type':'application/json',cookie},body:JSON.stringify(data)})
  assert.equal((await post('save',{})).status,401)
  assert.equal((await post('login',{password:'wrong'})).status,401)
  assert.equal((await post('books',{})).status,401)
  assert.equal((await post('title',{})).status,401)
  assert.equal((await post('import/start',{})).status,401)
  assert.equal((await post('import/status',{})).status,401)
  const login=await post('login',{password:process.env.ADMIN_PASSWORD||'thanhtung'})
  cookie=login.headers.get('set-cookie').split(';')[0]
  for (const [filename,title] of [['《剑来》作者：烽火戏诸侯.txt','Kiếm Lai'],['Mùa Hè.TXT','Mùa Hè'],
    ['tiên đạo phần cuối.txt','Tiên Đạo Phần Cuối'],['仙道尽头.txt','Tiên Đạo Phần Cuối']]) {
    assert.equal((await (await post('title',{filename})).json()).title,title)
  }
  assert.equal((await (await post('import/status',{})).json()).state,'idle')
  assert.equal((await post('import/start',{links:'http://localhost/'})).status,400)
  const book={title:'Truyện thử',author:'Tác giả',text:'Chương 1\nMột\nChương 2\nHai'}
  const studio = await (await fetch(url.slice(0,-1),{headers:{cookie}})).text()
  assert.match(studio, /<button[^>]*id="save">Lưu truyện/)
  assert.equal((await post('save',{...book,author:''})).status,400)
  assert.equal((await post('save',book)).status,201)
  assert.equal((await (await post('preview',book)).json()).count,2)
  assert.equal((await post('save',book)).status,400)
  assert.deepEqual(db.prepare("SELECT body FROM pages WHERE story=(SELECT id FROM stories WHERE title=?) ORDER BY seq").all(book.title).map(r=>r.body),['Một','Hai'])
  const books=await (await post('books',{})).json()
  assert.equal(books.find(b=>b.title===book.title).chapters,2)
  const publicBooks = url.replace('/thanhtung/','/api/books')
  const list = await (await fetch(publicBooks)).json()
  const added = list.find(b=>b.title===book.title)
  assert.equal(added.total,2)
  const source=Buffer.from('Chương 1\r\nLưu nguyên bản','utf16le')
  const upload={title:'Bản gốc',author:'Tác giả',genre:'Tản văn',filename:'original.txt',source:source.toString('base64'),encoding:'utf-16le'}
  assert.equal((await post('save',upload)).status,201)
  const imported=db.prepare('SELECT * FROM imports WHERE filename=?').get('original.txt')
  const {readAsset}=await import('../backend/storage.mjs')
  assert.deepEqual(readAsset(db,imported.source_hash),source)
  assert.equal((await (await fetch(publicBooks)).json()).find(b=>b.id===imported.story).genre,'Tản văn')
  const bad={...book,title:'Lỗi',text:'Chương 1\n------------'}
  assert.deepEqual((await (await post('preview',bad)).json()).issues,[1])
  assert.equal((await post('save',bad)).status,400)
  assert.equal(db.prepare("SELECT id FROM stories WHERE title='Lỗi'").get(),undefined)
  const endpoint = publicBooks+'/'+added.id
  assert.equal((await (await fetch(endpoint)).json()).chapters.length,2)
  assert.equal((await (await fetch(endpoint+'/2?lang=vi')).json()).body,'Hai')
  assert.equal((await fetch(endpoint+'/3')).status,404)
  const origin = new URL(publicBooks).origin
  const getRoute = path=>fetch(origin+path,{redirect:'manual'})
  const detail = await getRoute('/truyen/'+added.id)
  assert.equal(detail.status,200)
  assert.match(await detail.text(),/id="book-title"/)
  assert.equal((await getRoute('/truyen/999999')).status,404)
  const reader = await getRoute('/truyen/'+added.id+'/chuong/2')
  assert.equal(reader.status,200)
  const markup=await reader.text()
  assert.match(markup,/id="chapterSelect"/)
  assert.match(markup,/class="reader-tools"/)
  assert.match(markup,/src="\/novel\/reader.js"/)
  assert.match((await getRoute('/novel/reader.js')).headers.get('content-type'),/javascript/)
  assert.match((await getRoute('/novel/reader.css')).headers.get('content-type'),/text\/css/)
  const old = await getRoute('/test/book.html?id='+added.id)
  assert.equal(old.status,308)
  assert.equal(old.headers.get('location'),'/truyen/'+added.id)
  assert.equal((await getRoute('/test/kiem-lai.html')).headers.get('location'),'/truyen/2')
  const oldReader = await getRoute('/test/read.html?book='+added.id+'&c=2&lang=vi&p=3')
  assert.equal(oldReader.headers.get('location'),'/truyen/'+added.id+'/chuong/2?p=3')
  assert.match((await getRoute('/novel/book.js')).headers.get('content-type'),/javascript/)

  await post('logout',{})
  assert.equal((await post('save',book)).status,401)
})

import {chapters as splitManuscript} from '../backend/admin.mjs'
test('TXT repeated headings retain the outer number and body', () => {
  const title = '第六十一章 现在我强的可怕'
  assert.deepEqual(splitManuscript(title+'\r\n\r\n    第63章 现在我强的可怕\n正文'), [{title,body:'正文'}])
  assert.throws(()=>splitManuscript('第1章 初入\n第2章 李家\n正文'), /thiếu nội dung/)
})

import {decodeBook} from '../src/lib/decode.mjs'
test('TXT import detects Vietnamese, GBK and Big5 and allows manual selection',()=>{
  assert.equal(decodeBook(Buffer.from('Chương đầu')).text,'Chương đầu')
  assert.equal(decodeBook(Buffer.from('b5dad2bbd5c2','hex')).text,'第一章')
  assert.equal(decodeBook(Buffer.from('b2c4a440b3b9','hex')).text,'第一章')
  assert.equal(decodeBook(Buffer.from('d6d0','hex'),'gb18030').text,'中')
  assert.throws(()=>decodeBook(Buffer.from([255]),'utf-8'),/ký tự/)
  const title='第五百三十四章 顾璨还是那个顾璨'
  assert.deepEqual(splitManuscript(title+'\n    第五百三十四章\n正文'),[{title,body:'正文'}])
})
