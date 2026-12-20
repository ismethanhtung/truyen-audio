import assert from 'node:assert/strict'
import {setTimeout as sleep} from 'node:timers/promises'
import {mysqlPool} from '../backend/mysql.mjs'
import {getConverter} from '../backend/books.mjs'
import {bookLink,pacedRequest,synopsis} from '../backend/imports/txt80.mjs'

const mode=process.argv[2]
assert.ok(['--sample','--all'].includes(mode),'Dùng --sample hoặc --all')
assert.equal(process.env.DB_DRIVER,'mysql')
assert.equal(process.env.DB_NAME,'thongtha')
const pool=mysqlPool()
const lockName='thongtha:studio:txt80:synopses'
const getPage=pacedRequest(3500)
let connection,locked=false,stop=false,checked=0
process.on('SIGINT',()=>{stop=true})
process.on('SIGTERM',()=>{stop=true})
const normalize=s=>s.normalize('NFKC').replace(/\s+/gu,'').toLocaleLowerCase()
const update=async(state,note='')=>connection.execute(
  'UPDATE studio_synopsis_sync SET state=?,note=?,updated_at=? WHERE id=1',[state,note,Date.now()])
try{
  connection=await pool.getConnection()
  const [[{held}]]=await connection.query('SELECT GET_LOCK(?,0) AS held',[lockName])
  if(held!==1)throw Error('Một tác vụ giới thiệu đang chạy.')
  locked=true
  await connection.query(`CREATE TABLE IF NOT EXISTS studio_source_synopses (
    source_id VARCHAR(16) NOT NULL PRIMARY KEY,
    description TEXT NOT NULL,
    state ENUM('saved','missing','gone') NOT NULL,
    checked_at BIGINT NOT NULL
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`)
  await connection.query(`CREATE TABLE IF NOT EXISTS studio_synopsis_sync (
    id TINYINT NOT NULL PRIMARY KEY,
    state VARCHAR(20) NOT NULL,
    note VARCHAR(300) NOT NULL DEFAULT '',
    updated_at BIGINT NOT NULL
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
  await connection.query("INSERT IGNORE INTO studio_synopsis_sync(id,state,updated_at) VALUES(1,'ready',0)")
  await update('running')
  let cursor=null
  while(!stop&&(mode==='--all'||checked<6)){
    const [[catalog]]=await connection.query('SELECT state,source_pages,next_page FROM studio_source_sync WHERE id=1')
    if(!catalog)throw Error('Chưa có lượt đồng bộ danh mục.')
    if(mode==='--all'&&catalog.state!=='finished'){
      if(catalog.state==='paused')throw Error('Danh mục chính tạm dừng; kiểm tra trước khi gửi thêm yêu cầu đến nguồn.')
      await update('waiting','Chờ danh mục chính hoàn tất để không gửi hai luồng yêu cầu cùng lúc.')
      await sleep(20000)
      continue
    }
    await update('running')
    const [rows]=await connection.execute(`SELECT c.source_id,c.source_url,c.original_title,c.original_author,c.source_number
      FROM studio_source_catalog c LEFT JOIN studio_source_synopses d USING(source_id)
      WHERE d.source_id IS NULL `+(cursor?'AND (c.source_number<? OR (c.source_number=? AND c.source_id<?)) ':'')+
      'ORDER BY c.source_number DESC,c.source_id DESC LIMIT 60',
      cursor?[cursor.source_number,cursor.source_number,cursor.source_id]:[])
    if(!rows.length){
      if(mode==='--all'){await update('finished','Đã kiểm tra tất cả truyện trong danh mục.');break}
      break
    }
    for(const row of rows){
      if(stop||(mode==='--sample'&&checked>=6))break
      let description='',state='missing'
      const url=bookLink(row.source_url)
      if(url.key!==row.source_id)throw Error('Mã truyện không khớp URL trong danh mục.')
      const withinBook=target=>{
        if(bookLink(target.href).key!==row.source_id||target.search.length)
          throw Error('Trang nguồn chuyển hướng ra ngoài trang truyện đã chọn.')
      }
      for(let tries=0;tries<3;tries++){
        try{
          const value=synopsis(await getPage(url.url,'html','https://www.txt80.cc/all/',fetch,withinBook))
          if(normalize(row.original_title)!==normalize(value.title) &&
            (!row.original_author||normalize(row.original_author)!==normalize(value.author)))
            throw Error('Tên và tác giả trên trang chi tiết không khớp danh mục.')
          description=getConverter().convert(value.description).trim()||value.description
          state=description?'saved':'missing'
          break
        }catch(e){
          if([404,410].includes(e.status)){state='gone';break}
          if([401,403,429].includes(e.status)||tries===2||
             (!e.status&&!['TimeoutError','TypeError','AbortError'].includes(e.name)))throw e
          await sleep(Math.max(5000*(tries+1),(e.retryAfter||0)*1000))
        }
      }
      await connection.execute('INSERT INTO studio_source_synopses(source_id,description,state,checked_at) VALUES(?,?,?,?)',
        [row.source_id,description,state,Date.now()])
      cursor=row
      checked++
      if(checked%100===0)console.log('Đã kiểm tra thêm',checked)
    }
  }
  if(stop||mode==='--sample')
    await update('paused',stop?'Dừng an toàn; lần sau tiếp tục các truyện chưa kiểm tra.':'Xong lô kiểm thử.')
  const [counts]=await connection.query('SELECT state, COUNT(*) n FROM studio_source_synopses GROUP BY state')
  console.log(JSON.stringify({checked,counts}))
}catch(e){
  const why=e.status?'Nguồn trả HTTP '+e.status:e.code||e.message
  if(locked)await update('paused',String(why).slice(0,300)).catch(()=>{})
  console.error(why)
  process.exitCode=1
}finally{
  if(locked)await connection.query('SELECT RELEASE_LOCK(?)',[lockName]).catch(()=>{})
  connection?.release()
  await pool.end()
}
