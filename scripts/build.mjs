import {mounts,legacyCatalogRoutes} from '../src/App.mjs'
import {cpSync,readFileSync,writeFileSync,copyFileSync,rmSync} from 'node:fs'
import {join} from 'node:path'
import {withTopbar} from '../backend/template.mjs'
import {origin as ec2Origin} from '../backend/ec2.mjs'
export function build(out,origin=ec2Origin){
 const target=origin||ec2Origin
 const demo=target==='demo'
 const base=demo?'':new URL(target).origin
 if(!demo&&(!base.startsWith('https://')||![base,base+'/'].includes(target)))throw Error('Cần URL HTTPS')

 for(const old of Object.keys(legacyCatalogRoutes))rmSync(join(out,old.slice(1)),{force:true})
 for(const [source,url] of mounts) cpSync(source,join(out,url),{recursive:true})
 const html=withTopbar(readFileSync(join(out,'index.html'),'utf8'))
 writeFileSync(join(out,'index.html'),html.replace('<html ', '<html data-public="true" ').replace('data-api=""','data-api="'+(base||'demo')+'"'))
 for(const page of ['novel/index.html','novel/reader.html','test/read.html','shelf/index.html','thu-vien/index.html','bang-xep-hang/index.html','tim-kiem/index.html']){
   const input=withTopbar(readFileSync(join(out,page),'utf8')).replace('data-public="false"','data-public="true"')
   writeFileSync(join(out,page),input.replace('data-api=""','data-api="'+(base||'demo')+'"'))
 }
 const account=withTopbar(readFileSync(join(out,'account/index.html'),'utf8'))
 writeFileSync(join(out,'account/index.html'),account.replace('data-public="false"','data-public="true"'))
 if(demo){
   for(const n of [1,2])copyFileSync('seed/'+n+'.wav',join(out,n+'.wav'))
   const sample=JSON.parse(readFileSync('seed/stories.json','utf8'))
   sample[0].audioCount=sample[0].chapters.length
   writeFileSync(join(out,'stories.json'),JSON.stringify(sample))
 }
}
if(import.meta.main)build('dist',process.env.API_ORIGIN)
