import {mounts} from '../src/App.mjs'
import {cpSync,readFileSync,writeFileSync,copyFileSync} from 'node:fs'
import {join} from 'node:path'
import {withTopbar} from '../backend/template.mjs'
import {loadConverter,convertChapterTitles} from '../backend/vietphrase.mjs'
export function build(out,origin){
 const base=origin?new URL(origin).origin:''
 if(origin&&(!base.startsWith('https://')||![base,base+'/'].includes(origin)))throw Error('Cần URL HTTPS')
 for(const [source,url] of mounts) cpSync(source,join(out,url),{recursive:true})
 const html=withTopbar(readFileSync(join(out,'index.html'),'utf8'))
 writeFileSync(join(out,'index.html'),html.replace('<html ', '<html data-public="true" ').replace('data-api=""','data-api="'+(base||'demo')+'"'))
 for(const page of ['novel/index.html','novel/reader.html','test/read.html','shelf/index.html','fanqie/library.html','fanqie/rank.html','fanqie/search.html']){
   const input=withTopbar(readFileSync(join(out,page),'utf8')).replace('data-public="false"','data-public="true"')
   writeFileSync(join(out,page),input.replace('data-api=""','data-api="'+(base||'demo')+'"'))
 }
 const account=withTopbar(readFileSync(join(out,'account/index.html'),'utf8'))
 writeFileSync(join(out,'account/index.html'),account.replace('data-public="false"','data-public="true"'))
 if(!origin){
   cpSync('seed/kiem-lai',join(out,'test/chapters'),{recursive:true})
   const toc=JSON.parse(readFileSync('seed/kiem-lai/index.json','utf8'))
   const chapters=convertChapterTitles(toc.chapters,loadConverter('dict'))
   writeFileSync(join(out,'novel/kiem-lai-toc.json'),JSON.stringify({...toc,chapters}))
   for(const n of [1,2])copyFileSync('seed/'+n+'.wav',join(out,n+'.wav'))
   const demo=JSON.parse(readFileSync('seed/stories.json','utf8'))
   demo[0].audioCount=demo[0].chapters.length
   demo.push({id:2,title:'Kiếm Lai',author:'Phong Hỏa Hí Chư Hầu',genre:'Tiên hiệp',total:chapters.length,chapters})
   writeFileSync(join(out,'stories.json'),JSON.stringify(demo))
 }
}
if(import.meta.main)build('dist',process.env.API_ORIGIN)
