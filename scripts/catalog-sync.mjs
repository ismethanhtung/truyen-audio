// Metadata only. This program never opens any book, image or TXT URL.
import assert from 'node:assert/strict'
import {setTimeout as sleep} from 'node:timers/promises'
import {mysqlPool} from '../backend/mysql.mjs'
import {getConverter} from '../backend/books.mjs'
import {pacedRequest,listUrl,listing} from '../backend/imports/txt80.mjs'
import {browseCatalog} from '../backend/imports/catalog.mjs'
import {catalogSchema,lockName,upsertCatalog,serializeCatalogRow} from '../backend/imports/catalog-store.mjs'

const full=process.argv[2]==='--all'
const sample=process.argv[2]==='--sample'
if(!sample&&!full)throw Error('node scripts/catalog-sync.mjs --sample | --all')
assert.equal(process.env.DB_DRIVER,'mysql')
assert.equal(process.env.DB_NAME,'thongtha')
const pool=mysqlPool()
let connection,locked=false,stop=false,pagesRead=0
process.on('SIGTERM',()=>{stop=true})
process.on('SIGINT',()=>{stop=true})
const getPage=pacedRequest(1800)
try{
  connection=await pool.getConnection()
  const [[{held}]]=await connection.query('SELECT GET_LOCK(?,0) AS held',[lockName])
  if(held!==1)throw Error('Đang có một lượt đồng bộ danh mục.')
  locked=true
  for(const sql of catalogSchema)await connection.query(sql)
  await connection.query('INSERT IGNORE INTO studio_source_sync(id) VALUES(1)')
  const [[start]]=await connection.query('SELECT next_page,source_pages,source_total FROM studio_source_sync WHERE id=1')
  let page=start.next_page,last=start.source_pages||10000,total=start.source_total||0
  await connection.query("UPDATE studio_source_sync SET state='running', note='', updated_at=? WHERE id=1",[Date.now()])
  while(!stop&&page<=last&&(full||pagesRead<50)){
    const url=listUrl('all',page)
    let catalog
    for(let tries=0;;tries++){
      try{
        catalog=await browseCatalog(null,getConverter,{section:'all',page},async()=>listing(await getPage(url),'all',{metadata:true}))
        break
      }catch(e){
        if([403,429].includes(e.status)||tries>=2||(!e.status&&e.name==='Error'))throw e
        await sleep(Math.max(3000*(tries+1),(e.retryAfter||0)*1000))
      }
    }
    if(!catalog.items.length)throw Error('Trang danh mục không có mục hợp lệ.')
    if(!catalog.pages&&!start.source_pages)throw Error('Nguồn không cho biết số trang. Dừng để kiểm tra, không quét mù.')
    last=catalog.pages||last
    total=catalog.total||total
    const now=Date.now()
    const rows=catalog.items.map(item=>serializeCatalogRow(item,now))
    await connection.beginTransaction()
    try{
      await connection.query(upsertCatalog,[rows])
      await connection.execute('UPDATE studio_source_sync SET next_page=?,source_pages=?,source_total=?,updated_at=? WHERE id=1',[page+1,last,total,now])
      await connection.commit()
    }catch(e){await connection.rollback();throw e}
    pagesRead++
    if(pagesRead%10===0||page===last)console.log('Đã lưu đến trang',page,'/',last)
    page++
  }
  const finished=page>last
  const note=finished?'Đã duyệt đến trang cuối theo nguồn':sample?'Xong lô thử 50 trang':'Đã dừng, lần sau tiếp tục từ trang kế tiếp'
  await connection.execute('UPDATE studio_source_sync SET state=?,note=?,updated_at=? WHERE id=1',[finished?'finished':'paused',note,Date.now()])
  const [[stats]]=await connection.query("SELECT COUNT(*) n, COUNT(NULLIF(cover_url,'')) covers FROM studio_source_catalog")
  console.log(JSON.stringify({pagesRead,lastPage:page-1,sourcePages:last,sourceTotal:total,books:stats.n,covers:stats.covers,finished}))
}catch(e){
  const why=e.status?'Nguồn trả HTTP '+e.status:e.code||e.message
  if(locked)await connection.execute("UPDATE studio_source_sync SET state='paused',note=?,updated_at=? WHERE id=1",[String(why).slice(0,300),Date.now()]).catch(()=>{})
  console.error(why)
  process.exitCode=1
}finally{
  if(locked)await connection.query('SELECT RELEASE_LOCK(?)',[lockName]).catch(()=>{})
  connection?.release()
  await pool.end()
}
