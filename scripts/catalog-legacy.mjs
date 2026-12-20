import assert from 'node:assert/strict'
import {setTimeout as wait} from 'node:timers/promises'
import {mysqlPool} from '../backend/mysql.mjs'
import {getConverter} from '../backend/books.mjs'
import {browseCatalog,sourceStatus} from '../backend/imports/catalog.mjs'
import {bookLink,checkedUrl,detail,listing,listUrl,pacedRequest,sections} from '../backend/imports/txt80.mjs'
import {cols,serializeCatalogRow} from '../backend/imports/catalog-store.mjs'

const titles=[
  ['xuanhuan/2017/08/txt7002.html','斗罗大陆','唐家三少','Đấu La Đại Lục','Đường Gia Tam Thiếu'],
  ['xuanhuan/2018/09/txt9206.html','斗破苍穹','天蚕土豆','Đấu Phá Thương Khung','Thiên Tàm Thổ Đậu'],
  ['wuxia/2018/09/txt9190.html','凡人修仙传','忘语','Phàm Nhân Tu Tiên','Vong Ngữ'],
  ['xuanhuan/2020/06/txt11505.html','诡秘之主','爱潜水的乌贼','Quỷ Bí Chi Chủ','Ái Tiềm Thủy Đích Ô Tặc'],
  ['xuanhuan/2017/07/txt1099.html','雪中悍刀行','烽火戏诸侯','Tuyết Trung Hãn Đao Hành','Phong Hỏa Hí Chư Hầu'],
  ['wangyou/2017/08/txt7001.html','全职高手','蝴蝶蓝','Toàn Chức Cao Thủ','Hồ Điệp Lam'],
  ['kehuan/2017/07/txt6411.html','吞噬星空','我吃西红柿','Thôn Phệ Tinh Không','Ngã Cật Tây Hồng Thị'],
  ['wuxia/2021/04/txt15022.html','大奉打更人','卖报小郎君','Đại Phụng Đả Canh Nhân','Mại Báo Tiểu Lang Quân']
]
const genres=['xuanhuan','wuxia','wangyou','kehuan','dushi','yanqing','junshi','danmei','wenxue','qita']
assert.deepEqual(new Set(genres),new Set(Object.keys(sections).filter(x=>x!=='all')))
const mode=process.argv[2]
assert.ok(['--priority','--all'].includes(mode),'Dùng --priority hoặc --all')
assert.equal(process.env.DB_DRIVER,'mysql')
assert.equal(process.env.DB_NAME,'thongtha')
const db=mysqlPool(), lock='thongtha:studio:txt80:legacy'
const getPage=pacedRequest(mode==='--priority'?3500:5500)
const insert='INSERT IGNORE INTO studio_source_catalog ('+cols.join(',')+') VALUES ?'
let c,locked=false,stopping=false,scope=''
for(const sig of ['SIGINT','SIGTERM'])process.on(sig,()=>{stopping=true})
const origin='https://www.txt80.cc'
const update=(section,state,note='')=>c.execute(
 'UPDATE studio_legacy_catalog_sync SET state=?,note=?,updated_at=? WHERE section=?',[state,note,Date.now(),section])
const sizeMB=n=>n>=1024**2?Number((n/1024**2).toFixed(3))+' MB':n>=1024?Number((n/1024).toFixed(2))+' KB':n>0?n+' B':''
const identify=value=>value.normalize('NFKC').trim()
async function source(url,check){
  for(let tries=0;;tries++){
    try{return await getPage(url,'html',origin+'/',fetch,check)}
    catch(e){
      if([401,403,429].includes(e.status)||tries>=2||(!e.status&&!['TypeError','TimeoutError','AbortError'].includes(e.name)))throw e
      await wait(Math.max(5000*(tries+1),(e.retryAfter||0)*1000))
    }
  }
}
async function save(items){
  const rows=items.filter(x=>x.key!=='txt9205').map(x=>serializeCatalogRow(x,Date.now()))
  return rows.length?(await c.query(insert,[rows]))[0].affectedRows:0
}
async function checkPriority(entry){
  const [path,originalTitle,originalAuthor,title,author]=entry
  const book=bookLink(origin+'/'+path)
  const [[prior]]=await c.execute('SELECT source_id FROM studio_source_catalog WHERE source_id=?',[book.key])
  if(prior)return 0
  const info=detail(await source(book.url,x=>{
    if(x.search||bookLink(x.href).key!==book.key)throw Error('Trang nguồn chuyển ra ngoài chính truyện.')
  }))
  if(identify(info.title)!==originalTitle||identify(info.author)!==originalAuthor)
    throw Error('Trang nguồn không khớp bộ hoặc tác giả: '+book.key)
  let cover=''
  if(info.cover){try{cover=checkedUrl(info.cover,'cover').href}catch{}}
  return save([{...book,title,author,originalTitle,originalAuthor,cover,status:sourceStatus(info.status),originalStatus:info.status,
    date:/^\d{4}-\d{2}-\d{2}$/.test(info.date)?info.date:'',fileSize:sizeMB(info.expected)}])
}
try{
 c=await db.getConnection()
 const [[{holding}]]=await c.query('SELECT GET_LOCK(?,0) holding',[lock])
 if(holding!==1)throw Error('Đã có một lượt bổ sung danh mục cũ.')
 locked=true
 await c.query(`CREATE TABLE IF NOT EXISTS studio_legacy_catalog_sync (
   section VARCHAR(24) PRIMARY KEY, next_page INT NULL, source_pages INT NOT NULL DEFAULT 0,
   inserted INT NOT NULL DEFAULT 0,state VARCHAR(18) NOT NULL DEFAULT 'ready',
   note VARCHAR(300) NOT NULL DEFAULT '', updated_at BIGINT NOT NULL DEFAULT 0
 ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
 await c.query('INSERT IGNORE INTO studio_legacy_catalog_sync(section) VALUES ?',[['priority',...genres].map(x=>[x])])
 if(mode==='--priority'){
   scope='priority'
   await update(scope,'running')
   let count=0
   for(const entry of titles){
     if(stopping)break
     count+=await checkPriority(entry)
   }
   await c.execute('UPDATE studio_legacy_catalog_sync SET inserted=inserted+? WHERE section=?',[count,scope])
   await update(scope,stopping?'paused':'finished')
   console.log(JSON.stringify({stage:scope,inserted:count}))
 }else{
   for(const section of genres){
     scope=section
     if(stopping)break
     const [[state]]=await c.execute('SELECT * FROM studio_legacy_catalog_sync WHERE section=?',[section])
     if(state.state==='finished')continue
     await update(section,'running')
     async function fromPage(page){
       const url=listUrl(section,page)
       const answer=await source(url,target=>{
         if(target.search||target.pathname!==new URL(url).pathname)throw Error('Trang thể loại đổi hướng ngoài phạm vi.')
       })
       return browseCatalog(null,getConverter,{section,page},async()=>listing(answer,section,{metadata:true}))
     }
     let pages=state.source_pages, page=state.next_page, first
     if(page===null){
       first=await fromPage(1)
       pages=first.pages
       if(!Number.isSafeInteger(pages)||pages<1||pages>10000)throw Error('Nguồn không cung cấp số trang.')
       page=pages
       await c.execute('UPDATE studio_legacy_catalog_sync SET source_pages=?,next_page=? WHERE section=?',[pages,page,section])
     }
     console.log(section,'từ trang',page,'/',pages)
     while(page>0&&!stopping){
       const data=page===1&&first?first:await fromPage(page)
       await c.beginTransaction()
       try{
         const added=await save(data.items)
         await c.execute('UPDATE studio_legacy_catalog_sync SET next_page=?,inserted=inserted+?,updated_at=? WHERE section=?',[page-1,added,Date.now(),section])
         await c.commit()
       }catch(e){await c.rollback();throw e}
       if(page%20===0)console.log(section,'còn',page-1,'trang')
       page--
     }
     await update(section,stopping?'paused':'finished',stopping?'Dừng an toàn; lần sau tiếp tục từ mốc đã lưu.':'')
   }
 }
 const [result]=await c.query('SELECT section,state,source_pages,next_page,inserted FROM studio_legacy_catalog_sync')
 console.log(JSON.stringify(result))
}catch(e){
 const reason=e.status?'Nguồn trả HTTP '+e.status:e.code||e.message
 if(locked&&scope)await update(scope,'paused',String(reason).slice(0,300)).catch(()=>{})
 console.error(reason)
 process.exitCode=1
}finally{
 if(locked)await c.query('SELECT RELEASE_LOCK(?)',[lock]).catch(()=>{})
 c?.release()
 await db.end()
}
