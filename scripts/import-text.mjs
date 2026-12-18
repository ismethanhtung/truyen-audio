import {readFileSync} from 'node:fs'
import {openLibrary,snapshot} from '../db.mjs'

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
 const row=db.prepare('SELECT kind FROM pages WHERE id=? AND story=2').get(id)
 if(!row)throw Error('Chương không tồn tại')
 if(row.kind.startsWith('Toàn văn'))throw Error('Chương đã có văn bản')
 db.prepare('UPDATE pages SET body=?,kind=? WHERE id=?').run(text,kind==='vi'?'Toàn văn tiếng Việt':'Toàn văn tiếng Trung',id)
}
if(import.meta.main){
 const [, ,id,lang,input]=process.argv
 if(!input)throw Error('node scripts/import-text.mjs z36898237 vi file.txt')
 const text=await readText(input)
 const db=openLibrary()
 try{
   console.log('Backup',snapshot())
   importChapter(db,id,text,lang)
   console.log('Đã nhập',id,text.length)
 }finally{db.close()}
}
