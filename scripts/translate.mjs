// Run separately from the HTTP process. Each chapter commits independently.
import {mysqlDb,mysqlPool} from '../backend/mysql.mjs'
import {translated} from '../backend/books.mjs'

export async function translateChapters(db,story,start=1,end=Number.MAX_SAFE_INTEGER){
  if(![story,start,end].every(n=>Number.isSafeInteger(n)&&n>0)||end<start)
    throw Error('Cần mã truyện và khoảng chương hợp lệ')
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
  return count
}
if(import.meta.main){
  if(process.env.DB_DRIVER!=='mysql')throw Error('Yêu cầu DB_DRIVER=mysql trên EC2 hoặc qua đường hầm. Không ghi SQLite.')
  const db=mysqlDb(mysqlPool())
  try{console.log('Số mục có bản dịch',await translateChapters(db,...process.argv.slice(2).map(Number)))}
  finally{await db.close()}
}
