import {parse} from 'parse5'
import {DatabaseSync} from 'node:sqlite'
import {createHash} from 'node:crypto'
import {mkdirSync,readFileSync} from 'node:fs'
import {setTimeout as wait} from 'node:timers/promises'
import {normalize} from './font.mjs'

export const site='https://fanqienovel.com'
export function bookId(input){
 const match=String(input).trim().match(/^https:\/\/fanqienovel\.com\/page\/(\d{10,22})\/?(?:[?#].*)?$/)
 if(!match)throw Error('Cần link https://fanqienovel.com/page/…')
 return match[1]
}
const attr=(e,key)=>e.attrs?.find(a=>a.name===key)?.value||''
const has=(e,c)=>attr(e,'class').split(/\s+/).includes(c)
function* walk(e){
 if(['style','script','noscript'].includes(e.tagName))return
 if(e.tagName)yield e
 for(const child of e.childNodes||[])yield*walk(child)
}
const txt=e=>e?.value??(e?.childNodes||[]).map(txt).join('')
export function directory(html){
 const all=[...walk(parse(html))]
 const title=txt(all.find(e=>e.tagName==='h1')).trim()
 const author=txt(all.find(e=>has(e,'author-name-text'))).trim()
 const total=Number(txt(all.find(e=>e.tagName==='h3'&&txt(e).includes('目录'))).match(/([0-9]+)\s*章/)?.[1])
 const list=[]
 for(const a of all){
   if(!has(a,'chapter-item'))continue
   const link=a.childNodes.find(c=>c.tagName==='a')
   const id=attr(link||{},'href').match(/^\/reader\/(\d{10,22})$/)?.[1]
   const name=txt(link).trim()
   if(!id||!name)throw Error('Thiếu mã hoặc tên chương')
   list.push({id,name})
 }
 if(!title||!total||total!==list.length||new Set(list.map(c=>c.id)).size!==total)throw Error('Mục lục chưa đủ hoặc bị trùng')
 return {title,author,list}
}
export function extract(html,expectedName){
 const all=[...walk(parse(html))]
 const title=txt(all.find(e=>has(e,'muye-reader-title'))).trim()
 const count=Number(txt(all.find(e=>has(e,'muye-reader-subtitle'))).match(/本章字数：\s*(\d+)/)?.[1])
 const article=all.find(e=>has(e,'muye-reader-content'))
 if(!article||!count||title!==expectedName)throw Error('Sai chương hoặc trang nguồn thay đổi')
 const paragraphs=[...walk(article)].filter(e=>e.tagName==='p').map(txt)
 const actual=Array.from(paragraphs.join('')).length
 if(!actual)throw Error('Nội dung trống')
 const limited=html.includes('会员登录后，可在网页畅读全文')
 if(limited||actual!==count)return {state:limited?'preview':'mismatch',actual,count,body:null}
 const body=normalize(paragraphs.join('\n\n'),html.match(/awesome-font\/c\/([a-z0-9]+)\.woff/)?.[1])
 if(body.includes('\ufffd'))throw Error('Lỗi mã hoá')
 return {state:'full',actual,count,body}
}
export function store(file='data/cn/fanqie.sqlite'){
 mkdirSync('data/cn',{recursive:true,mode:0o700})
 const db=new DatabaseSync(file)
 db.exec(`PRAGMA busy_timeout=5000;
 CREATE TABLE IF NOT EXISTS books(id TEXT PRIMARY KEY,title TEXT,author TEXT,total INTEGER,updated INTEGER);
 CREATE TABLE IF NOT EXISTS chapters(book TEXT REFERENCES books,id TEXT,seq INTEGER,name TEXT,
 state TEXT DEFAULT 'pending',actual INTEGER,expected INTEGER,body TEXT,hash TEXT,checked INTEGER,
 PRIMARY KEY(book,id));
 CREATE INDEX IF NOT EXISTS ordered ON chapters(book,seq);
 CREATE TABLE IF NOT EXISTS drafts(hash TEXT,version TEXT,vi TEXT,PRIMARY KEY(hash,version));`)
 return db
}
export function index(db,id,{title,author,list}){
 const put=db.prepare(`INSERT INTO chapters(book,id,seq,name) VALUES(?,?,?,?)
 ON CONFLICT(book,id) DO UPDATE SET seq=excluded.seq,name=excluded.name`)
 db.exec('BEGIN IMMEDIATE')
 try{
   db.prepare('INSERT INTO books VALUES(?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET title=excluded.title,author=excluded.author,total=excluded.total,updated=excluded.updated').run(id,title,author,list.length,Date.now())
   db.prepare('UPDATE chapters SET seq=NULL WHERE book=?').run(id)
   list.forEach((c,i)=>put.run(id,c.id,i+1,c.name))
   db.exec('COMMIT')
 }catch(e){db.exec('ROLLBACK');throw e}
}
export function persist(db,chapter,html){
 const {state,count,actual,body}=extract(html,chapter.name)
 const hash=body&&createHash('sha256').update(body).digest('hex')
 if(hash&&db.prepare('SELECT 1 FROM chapters WHERE book=? AND hash=? AND id<>?').get(chapter.book,hash,chapter.id))throw Error('Nội dung trùng chương khác')
 db.prepare("UPDATE chapters SET state=?,actual=?,expected=?,body=?,hash=?,checked=? WHERE book=? AND id=? AND state!='full'").run(state,actual,count,body,hash,Date.now(),chapter.book,chapter.id)
 return {state,actual,count}
}
let chain=Promise.resolve(),next=0
const pending=new Map()
function request(path){
 if(pending.has(path))return pending.get(path)
 const task=chain.then(async()=>{
   await wait(Math.max(0,next-Date.now()))
   next=Date.now()+1100
   const r=await fetch(site+path,{redirect:'error',signal:AbortSignal.timeout(25000)})
   if(!r.ok){
     if([403,429].includes(r.status))next=Date.now()+60000
     throw Error('Fanqie HTTP '+r.status)
   }
   return r.text()
 }).finally(()=>pending.delete(path))
 chain=task.catch(()=>{})
 pending.set(path,task)
 return task
}
export async function sync(db,url,refresh=false){
 const id=bookId(url)
 const last=db.prepare('SELECT updated FROM books WHERE id=?').get(id)
 if(!last||refresh||Date.now()-last.updated>6*3600000)index(db,id,directory(await request('/page/'+id)))
 return id
}
export async function openChapter(db,id,seq){
 const query=db.prepare('SELECT * FROM chapters WHERE book=? AND seq=?')
 const c=query.get(id,seq)
 if(!c)throw Error('Không có chương này')
 if(c.state==='pending'||(c.state!=='full'&&Date.now()-c.checked>86400000))
   persist(db,c,await request('/reader/'+c.id))
 return query.get(id,seq)
}
export function stats(db){
 return db.prepare(`SELECT b.id,b.title,b.author,b.total,b.updated,
 sum(c.state='full') AS full,sum(c.state='preview') AS preview,sum(c.state='mismatch') AS mismatch
 FROM books b JOIN chapters c ON b.id=c.book WHERE c.seq IS NOT NULL GROUP BY b.id ORDER BY b.updated DESC`).all()
}
if(import.meta.main){
 if(process.argv[2])throw Error('Đã tắt nhập vào kho cục bộ. Mở https://truyen-api.thanhtung.xyz/thanhtung để nhập truyện.')
 const db=store()
 const [arg,limit]=process.argv.slice(2)
 if(arg){
   const urls=arg.startsWith('https:')?[arg]:readFileSync(arg,'utf8').trim().split(/\s+/)
   const max=Number(limit||0)
   if(!Number.isSafeInteger(max)||max<0)throw Error('Số chương không hợp lệ')
   for(const url of new Set(urls)){
     try{
       const id=await sync(db,url)
       const total=db.prepare('SELECT total FROM books WHERE id=?').get(id).total
       for(let i=1;i<=Math.min(max,total);i++){
         const c=await openChapter(db,id,i)
         console.log(id,i,c.state,c.actual+'/'+c.expected)
         if(c.state!=='full')break
       }
     }catch(e){
       console.error(url,e.message)
       process.exitCode=1
       if(/HTTP (401|403|429)/.test(e.message))break
     }
   }
 }
 console.table(stats(db))
 db.close()
}
