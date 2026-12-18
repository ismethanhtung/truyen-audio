import {copyFileSync, mkdirSync, readFileSync, writeFileSync} from 'node:fs'
import {join} from 'node:path'

export function build(out, origin) {
  let html = readFileSync('public/index.html','utf8')
  mkdirSync(out,{recursive:true})
  if (origin) {
    const url = new URL(origin)
    if (url.protocol !== 'https:' || ![url.origin,url.origin+'/'].includes(origin))
      throw Error('API_ORIGIN phải có dạng https://api.example.com')
    html = html.replaceAll("'/api/", "'"+url.origin+"/api/")
  } else {
    for (const n of [1,2]) copyFileSync('seed/'+n+'.wav',join(out,n+'.wav'))
    copyFileSync('seed/stories.json',join(out,'stories.json'))
    html = html.replace("'/api/stories'","'/stories.json'")
      .replace("'/api/audio/'+c.id","'/'+c.id+'.wav'")
      .replace('TRUYỆN AUDIO','NGHE THỬ')
  }
  writeFileSync(join(out,'index.html'),html)
}
if(import.meta.main) build('dist',process.env.API_ORIGIN)
