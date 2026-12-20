import {readFileSync} from 'node:fs'
import {chapterFields} from '../backend/migration.mjs'
import {mysqlPool,mysqlDb} from '../backend/mysql.mjs'

// Trusted operator input only. Never expose arbitrary URL fetching as an HTTP route.
export async function readText(input){
 let text
 if(input.startsWith('https://')){
   const res=await fetch(input,{redirect:'error',signal:AbortSignal.timeout(15000)})
   if(!res.ok||!res.headers.get('content-type')?.startsWith('text/plain'))throw Error('Cần URL trực tiếp tới văn bản UTF-8')
   text=await res.text()
 }else text=readFileSync(input,'utf8')
 text=text.replace(/\r\n/g,'\n').trim()
 if(!text||text.length>500000||text.includes('\u0000')||text.includes('\ufffd')||/<html|<!doctype/i.test(text))throw Error('Văn bản không hợp lệ')
 return text
}
export function importChapter(db,id,text,kind){
 if(!/^z\d+$/.test(id)||!['vi','zh'].includes(kind))throw Error('Cần mã chương Zongheng và ngôn ngữ vi hoặc zh')
 const row=db.prepare('SELECT kind,title FROM pages WHERE id=? AND story=2').get(id)
 if(!row)throw Error('Chương không tồn tại')
 if(row.kind.startsWith('Toàn văn'))throw Error('Chương đã có văn bản')
 db.prepare('UPDATE pages SET body=?,kind=?,quality=?,source_hash=?,source_number=?,chars=? WHERE id=?').run(text,kind==='vi'?'Toàn văn tiếng Việt':'Toàn văn tiếng Trung',...chapterFields(row.title,text),id)
}
if(import.meta.main){
 const [, ,id,lang,input]=process.argv
 if(!input)throw Error('node scripts/import-text.mjs z36898237 vi file.txt')
 if(!/^z\d+$/.test(id)||!['vi','zh'].includes(lang))throw Error('Cần mã chương Zongheng và ngôn ngữ vi hoặc zh')
 if(process.env.DB_DRIVER!=='mysql')throw Error('Yêu cầu DB_DRIVER=mysql trên EC2 hoặc qua đường hầm. Không ghi SQLite.')
 const db=mysqlDb(mysqlPool())
 try{
   const text=await readText(input)
   const row=await db.prepare('SELECT title FROM pages WHERE id=? AND story=2').get(id)
   if(!row)throw Error('Chương không tồn tại')
   const result=await db.prepare("UPDATE pages SET body=?,kind=?,quality=?,source_hash=?,source_number=?,chars=? WHERE id=? AND story=2 AND kind NOT LIKE 'Toàn văn%'")
     .run(text,lang==='vi'?'Toàn văn tiếng Việt':'Toàn văn tiếng Trung',...chapterFields(row.title,text),id)
   if(!result.changes)throw Error('Chương đã có văn bản')
   console.log('Đã nhập',id,text.length)
 }finally{await db.close()}
}
