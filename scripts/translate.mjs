// Run separately from the HTTP process. Each chapter commits independently.
import {mysqlDb,mysqlPool} from '../backend/mysql.mjs'
import {openLibrary} from '../backend/db.mjs'
import {translated} from '../backend/books.mjs'

const [story,start=1,end=Number.MAX_SAFE_INTEGER]=process.argv.slice(2).map(Number)
if(![story,start,end].every(n=>Number.isSafeInteger(n)&&n>0)||end<start)
  throw Error('Cần mã truyện và khoảng chương hợp lệ')
const db=process.env.DB_DRIVER==='mysql'?mysqlDb(mysqlPool()):openLibrary()
try {
  if(!db.mysql)db.exec('PRAGMA busy_timeout=5000')
  const chapters=await db.prepare("SELECT seq FROM pages WHERE story=? AND seq BETWEEN ? AND ? AND published=1 AND quality='ok' ORDER BY seq").all(story,start,end)
  if(!chapters.length)throw Error('Không có chương hợp lệ')
  const read=db.prepare('SELECT id page,source_hash,title,body FROM pages WHERE story=? AND seq=? AND published=1')
  let count=0
  for(const {seq} of chapters){
    const chapter=await read.get(story,seq)
    if(!/\p{Script=Han}/u.test(chapter.title+chapter.body))continue
    await translated(db,chapter)
    count++
    if(count%50===0)console.log('Đã kiểm tra đến mục',seq)
  }
  console.log('Số mục có bản dịch',count)
}finally{await db.close()}
