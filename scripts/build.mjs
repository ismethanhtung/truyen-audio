import {cpSync,mkdirSync,readFileSync,writeFileSync,copyFileSync} from 'node:fs'
import {join} from 'node:path'
export function build(out,origin){
 const base=origin?new URL(origin).origin:''
 if(origin&&(!base.startsWith('https://')||![base,base+'/'].includes(origin)))throw Error('Cần URL HTTPS')
 cpSync('public',out,{recursive:true})
 const html=readFileSync('public/index.html','utf8')
 writeFileSync(join(out,'index.html'),html.replace('<html ', '<html data-public="true" ').replace('data-api=""','data-api="'+(base||'demo')+'"'))
 if(!origin){
   for(const n of [1,2])copyFileSync('seed/'+n+'.wav',join(out,n+'.wav'))
   copyFileSync('seed/stories.json',join(out,'stories.json'))
 }
}
if(import.meta.main)build('dist',process.env.API_ORIGIN)
