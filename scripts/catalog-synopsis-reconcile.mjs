import assert from 'node:assert/strict'
import {spawn} from 'node:child_process'
import {setTimeout as wait} from 'node:timers/promises'
import {mysqlPool} from '../backend/mysql.mjs'

assert.equal(process.env.DB_DRIVER,'mysql')
assert.equal(process.env.DB_NAME,'thongtha')
const db=mysqlPool()
try{
 for(;;){
   const [[base]]=await db.query('SELECT state,note FROM studio_synopsis_sync WHERE id=1')
   const [legacy]=await db.query("SELECT state,note FROM studio_legacy_catalog_sync WHERE section<>'priority'")
   if(base?.state==='paused'||legacy.some(x=>x.state==='paused'))throw Error('Lượt nguồn đã tạm dừng; không tự gửi thêm yêu cầu.')
   if(base?.state==='finished'&&legacy.length===10&&legacy.every(x=>x.state==='finished'))break
   await wait(90000)
 }
 const [[row]]=await db.query('SELECT EXISTS (SELECT 1 FROM studio_source_catalog c LEFT JOIN studio_source_synopses s USING(source_id) WHERE s.source_id IS NULL) pending')
 if(row.pending){
   await new Promise((resolve,reject)=>{
     const child=spawn(process.execPath,['scripts/catalog-synopses.mjs','--all'],{stdio:'inherit'})
     child.once('error',reject)
     child.once('exit',code=>code===0?resolve():reject(Error('Lượt giới thiệu bổ sung chưa hoàn thành.')))
   })
 }
 console.log('Đã đối chiếu mô tả cho kho sau khi bổ sung danh mục cũ.')
}finally{await db.end()}
