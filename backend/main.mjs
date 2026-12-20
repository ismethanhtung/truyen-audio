import {mysqlPool,mysqlDb} from './mysql.mjs'
import {serveView} from './views.mjs'
import {admin} from './admin.mjs'
import {serveBooks,getConverter} from './books.mjs'
import {account} from './auth.mjs'
import {serveAudio} from './audio.mjs'
import {createServer} from 'node:http'
import {remoteRoute,origin} from './ec2.mjs'
import {serveLocalStudio} from './local-studio.mjs'
import {localLibrary,localSourceBook} from './local-catalog.mjs'
import {readLocalLibrary,readLocalSourceBook} from './library-preview.mjs'

export function serve(db,accountsEnabled=process.env.ACCOUNTS_ENABLED==='true'||(process.env.ACCOUNTS_ENABLED===undefined&&!process.env.HOST)) {
  return createServer(async (req,res)=>{
    const path=req.url.split('?')[0]
    const send=(code,body='',type='text/plain')=>{
      res.writeHead(code,{'Content-Type':type,'Content-Length':Buffer.byteLength(body)})
      res.end(body)
    }
    try {
      if(path==='/_local/library-preview'||path.startsWith('/_local/library-preview/')){
        if(db||!['GET','HEAD'].includes(req.method))return send(404)
        const port=req.socket.localPort
        if(!['localhost:'+port,'127.0.0.1:'+port,'[::1]:'+port].includes(req.headers.host)||
            req.headers['sec-fetch-site']==='cross-site'||req.headers.origin&&req.headers.origin!=='http://'+req.headers.host)return send(403)
        res.setHeader('Cache-Control','no-store')
        try{
          const result=path==='/_local/library-preview'
            ?await localLibrary(new URL(req.url,'http://localhost').searchParams)
            :await localSourceBook(path.split('/').at(-1))
          return send(result?200:404,JSON.stringify(result),'application/json; charset=utf-8')
        }catch{return send(503,JSON.stringify({error:'Danh mục EC2 chưa sẵn sàng.'}),'application/json; charset=utf-8')}
      }
      if(!db&&(path==='/thanhtung'||path.startsWith('/thanhtung/')))return await serveLocalStudio(req,res,path,getConverter)
      if(!db&&remoteRoute(req,res,path))return
      if(path==='/thanhtung'||path.startsWith('/thanhtung/'))return await admin(db,req,res,path,getConverter)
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
      if(!path.startsWith('/api/') && !path.startsWith('/test/chapters/'))
        return await serveView({db,path,req,send,res})
      const library=path.match(/^\/api\/library(?:\/(txt[0-9]{1,10}))?$/)
      if(library){
        if(!db?.mysql)return json(404)
        try{
          const result=library[1]
            ?await readLocalSourceBook(db,library[1],{includeSourceSynopsis:false})
            :await readLocalLibrary(db,new URL(req.url,'http://localhost').searchParams)
          res.setHeader('Cache-Control','public, max-age=30, s-maxage=60')
          return json(result?200:404,result||{})
        }catch(error){
          if(error.code==='ER_NO_SUCH_TABLE')return json(503,{error:'Danh mục chưa sẵn sàng.'})
          throw error
        }
      }
      if(path==='/api/health')return send(200,(await db.prepare("SELECT 'ok' AS status FROM stories LIMIT 1").get()).status)
      if(path.startsWith('/api/audio/'))return await serveAudio({path,db,req,res,send})
      return await serveBooks({db,path,req,json,send,res})
    } catch(error) {
      console.error(error.code||error.name)
      if(res.headersSent) res.destroy()
      else send(500)
    }
  })
}

export async function start(){
  const port=Number(process.env.PORT||(process.argv.includes('--dev')?3090:3080))
  if(process.argv.includes('--dev')||!process.env.DB_DRIVER||process.env.DB_DRIVER==='sqlite'){
    return serve(null).listen(port,'127.0.0.1',()=>console.log('http://localhost:'+port+' → '+origin))
  }
  if(process.env.DB_DRIVER!=='mysql')throw Error('DB_DRIVER không hợp lệ')
  const db=mysqlDb(mysqlPool())
  const state=await db.prepare('SELECT count(*) n FROM stories').get()
  if(!state.n)throw Error('MySQL chưa có truyện. Chạy migration trước khi mở web.')
  console.log('MySQL ready',state.n,'stories')
  return serve(db).listen(port,process.env.HOST||'127.0.0.1',()=>console.log('http://localhost:'+port))
}
