import {statfsSync} from 'node:fs'
import {bookLink,listUrl,listing,sections,pacedRequest} from './txt80.mjs'
import {fetchBook} from './fetch-book.mjs'
import {saveBook} from './save.mjs'
import {originArgs,originSql} from './origin.mjs'

const schema=[
  `CREATE TABLE IF NOT EXISTS txt80_sources(
    source_id VARCHAR(64) PRIMARY KEY,url TEXT,story INT,content_hash CHAR(64),
    original_description TEXT,source_date VARCHAR(64),expected BIGINT,received BIGINT,note TEXT)`,
  'CREATE TABLE IF NOT EXISTS import_runs(run_id BIGINT PRIMARY KEY, snapshot MEDIUMTEXT)',
  `CREATE TABLE IF NOT EXISTS import_items(
    run_id BIGINT,source_id VARCHAR(64),url TEXT,title TEXT,story INT,outcome VARCHAR(16),
    chapters INT,received BIGINT,note TEXT,updated BIGINT,PRIMARY KEY(run_id,source_id))`
]
const queues=new WeakMap()
export function queueFor(db,converter){
  if(!queues.has(db))queues.set(db,createQueue(db,converter).catch(e=>{queues.delete(db);throw e}))
  return queues.get(db)
}
function integer(n,max){
  if(!Number.isSafeInteger(n)||n<1||n>max)throw Error('Nhập số nguyên từ 1 đến '+max+'.')
  return n
}
function configure({links,section,page,pages,limit}){
  if(typeof links==='string'){
    const urls=links.trim().split(/\s+/)
    if(urls.length>200||links.length>50000)throw Error('Mỗi lần tối đa 200 liên kết.')
    const pending=[...new Map(urls.map(bookLink).map(b=>[b.key,b])).values()]
    return {pending,limit:pending.length,label:'Liên kết TXT80'}
  }
  listUrl(section,page)
  const last=page+integer(pages,10000)-1
  listUrl(section,last)
  return {pending:[],section,page,last,limit:integer(limit,50000),label:sections[section]+' · Trang '+page+'–'+last}
}
function disk(db){
  const {bavail,bsize}=statfsSync(db.mysql?'.':db.prepare('PRAGMA database_list').get().file||'.')
  return bavail*bsize
}
export async function createQueue(db,converter,request=pacedRequest(),space=()=>disk(db)){
  const sql=s=>db.prepare(s)
  for(const ddl of schema)db.mysql?await db.pool.query(ddl):db.exec(ddl)
  const latest=await sql('SELECT snapshot FROM import_runs ORDER BY run_id DESC LIMIT 1').get()
  let job=latest?JSON.parse(latest.snapshot):{state:'idle',stage:'Sẵn sàng'}
  let busy=false,changing=false,timer
  let stored=Number((await sql('SELECT COALESCE(SUM(received),0) bytes FROM txt80_sources').get()).bytes)
  const persist=()=>sql('UPDATE import_runs SET snapshot=? WHERE run_id=?').run(JSON.stringify(job),job.id)
  if(job.state==='running'){
    job.state='paused'
    job.stage='Máy chủ đã khởi động lại. Nhấn Tiếp tục để chạy tiếp.'
    await persist()
  }
  async function status(filter=''){
    const current=job
    const where=['failed','review','saved','skipped'].includes(filter)?' AND outcome=?':''
    const items=current.id?await sql('SELECT * FROM import_items WHERE run_id=?'+where+' ORDER BY updated DESC LIMIT 100')
      .all(current.id,...(where?[filter]:[])):[]
    const {total}=await sql('SELECT COUNT(*) total FROM stories').get()
    const {pending,...info}=current
    return {...info,items,total,sections,free:space(),busy}
  }
  function schedule(){
    clearTimeout(timer)
    if(job.state==='running')timer=setTimeout(tick,Math.max(10,(job.waitUntil||0)-Date.now())).unref()
  }
  async function record(book,outcome,note,story=null,chapters=0,size=0){
    const params=[job.id,book.key,book.url,job.title||book.key,story,outcome,chapters,size,note,Date.now()]
    await sql('REPLACE INTO import_items(run_id,source_id,url,title,story,outcome,chapters,received,note,updated) VALUES(?,?,?,?,?,?,?,?,?,?)').run(...params)
    if(outcome==='saved'||outcome==='review'){
      job.imported++
      job.chapters+=chapters
      job.bytes+=size
    }
    if(outcome!=='saved')job[outcome]++
    job.pending.shift()
    job.title=''
  }
  async function processOne(book){
    job.stage='Đọc thông tin truyện'
    job.title=book.key
    const known=await sql('SELECT s.title,s.id FROM txt80_sources t JOIN stories s ON s.id=t.story WHERE source_id=?').get(book.key)
    if(job.section&&await sql('SELECT 1 FROM import_items WHERE run_id=? AND source_id=?').get(job.id,book.key)){
      job.pending.shift()
      job.title=''
      return
    }
    if(known){
      job.title=known.title
      return record(book,'skipped','Đã có mã nguồn này',known.id)
    }
    const data=await fetchBook(book,request,converter,async(title,stage)=>{job.title=title;job.stage=stage})
    const {origin,list,source,title,author}=data
    const duplicate=await sql('SELECT story FROM imports WHERE source_hash=? LIMIT 1').get(origin.hash)
      ||await sql('SELECT id AS story FROM stories WHERE title=? AND author=?').get(title,author)
    if(duplicate){
      await sql(originSql).run(...originArgs(origin,duplicate.story,source.length))
      await sql("UPDATE book_metadata SET description=? WHERE story=? AND COALESCE(description,'')=''").run(data.metadata[3],duplicate.story)
      return record(book,'skipped','Trùng nội dung hoặc cùng tên và tác giả',duplicate.story)
    }
    job.stage='Lưu vào thư viện'
    const id=await saveBook(db,data)
    stored+=source.length
    const note=origin.warnings.join(' · ')
    await record(book,note?'review':'saved',note||'Số chương liên tục, dung lượng khớp',id,list.length,source.length)
  }
  function pause(message){
    job.state='paused'
    job.stage=message
  }
  async function step(){
    if(job.imported+job.failed>=job.limit||(!job.pending.length&&(!job.section||job.page>job.last))){
      job.state='finished'
      job.stage='Đã kết thúc lô'
      return
    }
    // Reserve additional headroom for the rolling MySQL dumps on the shared volume.
    if(space()<3*1024**3+(db.mysql?stored*32:0))return pause('Dung lượng dự phòng không đủ. Kiểm tra ổ đĩa và bản sao lưu.')
    const book=job.pending[0]
    try{
      if(book)await processOne(book)
      else{
        job.stage='Đang đọc trang '+job.page
        const page=listing(await request(listUrl(job.section,job.page)),job.section)
        job.pending=page.items
        job.sourceTotal=page.total
        if(page.pages)job.last=Math.min(job.last,page.pages)
        job.page++
      }
      job.tries=0
      job.waitUntil=0
    }catch(e){
      if(e.code?.startsWith('ER_')||e.code?.startsWith('SQLITE')||e.sql||e.sqlState||e.fatal)throw e
      const retry=e.status===429||e.status>=500||['TimeoutError','TypeError'].includes(e.name)
      if(retry&&++job.tries<3){
        job.waitUntil=Date.now()+Math.min(86400000,Math.max((e.retryAfter||0)*1000,5000*2**job.tries))
        job.stage=e.message+' · Chờ thử lại'
      }else if(!book||[403,429,503].includes(e.status))pause(e.message)
      else{
        await record(book,'failed',e.message)
        job.tries=0
      }
    }
  }
  async function tick(){
    if(busy||changing||job.state!=='running')return
    busy=true
    try{
      await step()
      if(job.state==='paused'&&job.stopping)job.stage='Đã dừng'
      await persist()
    }catch(e){
      console.error('Import',e.code||e.name)
      pause('Không thể lưu dữ liệu. Kiểm tra máy chủ trước khi tiếp tục.')
      await persist().catch(()=>{})
    }finally{busy=false;schedule()}
  }
  async function command(action,data={}){
    if(action==='status')return status(data.filter)
    if(changing||(busy&&action!=='stop'))throw Error('Đang xử lý. Vui lòng chờ.')
    changing=true
    try{
      if(action==='stop'&&job.state==='running'){
        job.stopping=true
        pause(busy?'Đang dừng sau mục hiện tại':'Đã dừng')
        await persist()
      }else if(action==='resume'&&job.state==='paused'){
        Object.assign(job,{state:'running',stage:'Tiếp tục',stopping:false,tries:0})
        await persist()
      }else if(['start','retry'].includes(action)&&job.state!=='running'){
        let config
        if(action==='retry'){
          const failed=await sql("SELECT url FROM import_items WHERE run_id=? AND outcome='failed' ORDER BY updated LIMIT 200").all(job.id||0)
          if(!failed.length)throw Error('Không có truyện lỗi.')
          config=configure({links:failed.map(r=>r.url).join('\n')})
        }else config=configure(data)
        const next={id:Math.max(Date.now(),(job.id||0)+1),state:'running',stage:'Đang chuẩn bị',imported:0,failed:0,review:0,skipped:0,bytes:0,chapters:0,tries:0,...config}
        await sql('INSERT INTO import_runs VALUES(?,?)').run(next.id,JSON.stringify(next))
        job=next
      }else throw Error('Trạng thái lô đã thay đổi.')
    }finally{changing=false;if(!busy)schedule()}
    return status()
  }
  return {command}
}
