import {readFileSync,writeFileSync} from 'node:fs'
export function parse(html){
 const rows=new Map()
 for(const [,id,name] of html.matchAll(/href="https:\/\/(?:book|read)\.zongheng\.com\/chapter\/672340\/(\d+)\.html"[^>]*>([^<]+)<\/a>/g))
   rows.set(id,name.trim())
 if(!rows.has('36898237') || rows.size<1000) throw Error('Mục lục không đầy đủ')
 return [...rows]
}
if(import.meta.main){
 const html=process.argv[2]?readFileSync(process.argv[2],'utf8'):await fetch('https://book.zongheng.com/showchapter/672340.html',{signal:AbortSignal.timeout(30000)}).then(r=>r.text())
 const rows=parse(html)
 writeFileSync('seed/kiem.json',JSON.stringify(rows))
 console.log(rows.length)
}
