import {catalog} from './library.mjs'
import {account} from './accounts.mjs'
import {loadConverter} from './scripts/vietphrase.mjs'
import {createServer} from 'node:http'
import {readFileSync} from 'node:fs'
import {openLibrary,tick} from './db.mjs'

let converter=null
function getConverter(){
  if(!converter)converter=loadConverter('dict')
  return converter
}

export function serve(db,accountsEnabled=process.env.ACCOUNTS_ENABLED==='true'||(process.env.ACCOUNTS_ENABLED===undefined&&!process.env.HOST)) {
  return createServer(async (req,res)=>{
    const path=req.url.split('?')[0]
    const send=(code,body='',type='text/plain')=>{
      res.writeHead(code,{'Content-Type':type,'Content-Length':Buffer.byteLength(body)})
      res.end(body)
    }
    try {
      const json=(code,obj={})=>send(code,JSON.stringify(obj),'application/json')
      res.setHeader('Access-Control-Allow-Origin','*')
      res.setHeader('Access-Control-Allow-Headers','Authorization, Content-Type')
      res.setHeader('Access-Control-Allow-Methods','GET, POST, OPTIONS')
      if(req.method==='OPTIONS')return send(204)
      if(/^\/api\/(me|register|login|logout|google|shelf)$/.test(path)){
        res.setHeader('Cache-Control','no-store')
        if(!accountsEnabled)return path==='/api/me'?json(200,{disabled:true,items:[]}):json(403,{error:'Chưa mở tài khoản trên máy chủ này.'})
        return await account(db,req,path,json)
      }
      if (!['GET','HEAD'].includes(req.method)) return send(405)
      const assets=new Map([['/',['index.html','text/html']],['/css',['css/index.html','text/html']],['/css/',['css/index.html','text/html']],['/app.js',['app.js','text/javascript']],['/style.css',['style.css','text/css']],['/kiem.png',['kiem.png','image/png']],['/river.svg',['river.svg','image/svg+xml']]])
      assets.set('/home.js',['home.js','text/javascript'])
      assets.set('/sail.svg',['sail.svg','image/svg+xml'])
      if(assets.has(path)){
        const [name,type]=assets.get(path)
        return send(200,readFileSync('public/'+name),type+'; charset=utf-8')
      }
      if((path.startsWith('/fanqie/')||path.startsWith('/test/'))&&!path.includes('..')){
        const file='public'+path
        const ext=path.slice(path.lastIndexOf('.')+1).toLowerCase()
        const mime={css:'text/css; charset=utf-8',js:'text/javascript; charset=utf-8',html:'text/html; charset=utf-8',json:'application/json; charset=utf-8',png:'image/png',jpg:'image/jpeg',jpeg:'image/jpeg',gif:'image/gif',webp:'image/webp',svg:'image/svg+xml',woff:'font/woff',woff2:'font/woff2',ttf:'font/ttf'}[ext]
        if(mime){
          try{return send(200,readFileSync(file),mime)}catch{return send(404)}
        }
      }
      if(path==='/api/health')return send(200,db.prepare("SELECT 'ok' AS status FROM stories LIMIT 1").get().status)
      if(path==='/api/stories')return json(200,catalog(db))
      if(path==='/api/convert'&&req.url.includes('chapter=')){
        const chId=Number(new URL(req.url,'http://localhost').searchParams.get('chapter'))
        if(!Number.isInteger(chId)||chId<1)return json(400,{error:'Chương không hợp lệ'})
        try{
          const ch=JSON.parse(readFileSync('public/test/chapters/'+chId+'.json','utf8'))
          const conv=getConverter()
          return json(200,{id:ch.id,title:conv.convertTitle(ch.title),body:conv.convert(ch.body),dictSize:conv.size})
        }catch{return json(404,{error:'Không tìm thấy chương'})}
      }
      const page=path.match(/^\/api\/pages\/([a-z0-9]+)$/)?.[1]
      if(page){
        const row=db.prepare('SELECT * FROM pages WHERE id=?').get(page)
        return row?json(200,row):json(404)
      }
      const id=path.match(/^\/api\/audio\/(\d+)$/)?.[1]
      const size=id && db.prepare('SELECT length(audio) AS n FROM chapters WHERE id=?').get(id)?.n
      if (!size) return send(404)
      res.setHeader('Accept-Ranges','bytes')
      const range=req.headers.range
      let start=0,end=size-1
      if(range!==undefined){
        const m=/^bytes=(\d*)-(\d*)$/.exec(range)
        start=m?.[1]?Number(m[1]):Math.max(0,size-Number(m?.[2]))
        if(m?.[1] && m[2]) end=Math.min(end,Number(m[2]))
        if(!m || !(start<=end)){
          res.setHeader('Content-Range','bytes */'+size)
          return send(416)
        }
        res.setHeader('Content-Range',`bytes ${start}-${end}/${size}`)
      }
      res.writeHead(range?206:200,{'Content-Type':'audio/wav','Content-Length':end-start+1})
      if(req.method==='HEAD') return res.end()
      const chunk=db.prepare('SELECT substr(audio,?,?) AS bytes FROM chapters WHERE id=?')
      function pump(){
        while(start<=end && !res.destroyed){
          const n=Math.min(262144,end-start+1)
          const bytes=chunk.get(start+1,n,id).bytes
          start+=n
          if(!res.write(bytes)) return res.once('drain',pump)
        }
        res.end()
      }
      pump()
    } catch(error) {
      console.error(error)
      if(res.headersSent) res.destroy()
      else send(500)
    }
  })
}

if(import.meta.main){
  const db=openLibrary()
  function check(){try{tick()}catch(e){console.error('Backup failed',e)}}
  check()
  setInterval(check,60000)
  const port=Number(process.env.PORT||(process.argv.includes('--dev')?3090:3080))
  serve(db).listen(port,process.env.HOST||'127.0.0.1',()=>console.log('http://localhost:'+port))
}
