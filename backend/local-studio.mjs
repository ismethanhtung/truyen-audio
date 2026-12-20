// Local UI only. Authentication, writes and import workers stay on EC2.
import {Readable} from 'node:stream'
import {pipeline} from 'node:stream/promises'
import {adminLogin,studio} from './admin.mjs'
import {origin} from './ec2.mjs'
import {browseCatalog} from './imports/catalog.mjs'
import {localStoredCatalog} from './local-catalog.mjs'

const postRoutes=new Set(['login','logout','books','description','title','preview','save',
  'import/start','import/stop','import/resume','import/retry','import/status','import/catalog','catalog2/list'])
const tokenPattern=/(?:^|;\s*)story_admin=([a-f0-9]{64})(?:;|$)/
const originOk=(host,port)=>host===('localhost:'+port)||host===('127.0.0.1:'+port)||host===('[::1]:'+port)
const failMessage='Không kết nối được Studio trên EC2. Không có dữ liệu nào được lưu trên máy này.'
const rightsMessage='Chọn truyện hoặc nhập liên kết và xác nhận quyền sử dụng trước khi nhập.'
async function json(req){
  let size=0
  const chunks=[]
  for await(const chunk of req){
    size+=chunk.length
    if(size>64000)throw Error('Yêu cầu quá lớn.')
    chunks.push(chunk)
  }
  const data=JSON.parse(Buffer.concat(chunks).toString('utf8'))
  if(!data||typeof data!=='object')throw Error('Dữ liệu không hợp lệ.')
  return data
}
export async function serveLocalStudio(req,res,path,converter,{fetcher=fetch,browse=browseCatalog,stored=localStoredCatalog}={}){
  res.setHeader('Cache-Control','no-store')
  res.setHeader('X-Robots-Tag','noindex, nofollow')
  res.setHeader('X-Frame-Options','DENY')
  const send=(status,body,type='text/plain')=>{
    res.writeHead(status,{'Content-Type':type+'; charset=utf-8'})
    res.end(req.method==='HEAD'?undefined:body)
  }
  const host=req.headers.host
  if(!originOk(host,req.socket.localPort)||req.headers.origin&&req.headers.origin!=='http://'+host)
    return send(403,'Chỉ truy cập Studio từ localhost.')
  const token=String(req.headers.cookie||'').match(tokenPattern)?.[1]
  const headers=token?{Cookie:'story_admin='+token}:{}
  const connect=(route,method='GET',body)=>{
    const out={...headers}
    if(method==='POST'){
      out['Content-Type']='application/json'
      out.Origin=origin
    }
    return fetcher(origin+route,{method,headers:out,body,duplex:body?'half':undefined,redirect:'manual',signal:AbortSignal.timeout(90000)})
  }
  async function forward(upstream){
    const out={}
    for(const key of ['content-type','x-content-type-options']){
      const value=upstream.headers.get(key)
      if(value)out[key]=value
    }
    const session=upstream.headers.get('set-cookie')
    if(session?.startsWith('story_admin='))out['set-cookie']=session
    res.writeHead(upstream.status,out)
    if(!upstream.body)return res.end()
    await pipeline(Readable.fromWeb(upstream.body),res)
  }
  try{
    if(path==='/thanhtung'&&['GET','HEAD'].includes(req.method)){
      if(!token)return send(200,adminLogin(),'text/html')
      const upstream=await connect('/thanhtung/decode.js')
      await upstream.body?.cancel()
      if(upstream.status===404||upstream.status===401)return send(200,adminLogin(),'text/html')
      if(!upstream.ok)return send(502,failMessage)
      return send(200,studio(),'text/html')
    }
    if(req.method==='GET'&&/^\/thanhtung\/(decode\.js|cover\/[1-9]\d*)$/.test(path))
      return await forward(await connect(path))
    if(req.method!=='POST'||!postRoutes.has(path.slice('/thanhtung/'.length)))return send(404,'Không tìm thấy.')
    if(req.headers['content-type']?.split(';')[0]!=='application/json')return send(415,'Cần JSON.')
    if(path==='/thanhtung/catalog2/list'){
      if(!token)return send(401,'Phiên đăng nhập đã hết.')
      const gate=await connect('/thanhtung/decode.js')
      await gate.body?.cancel()
      if([401,404].includes(gate.status))return send(401,'Phiên đăng nhập đã hết.')
      if(!gate.ok)return send(502,failMessage)
      try{return send(200,JSON.stringify(await stored(await json(req))),'application/json')}
      catch(e){return send(400,e.message)}
    }
    if(path==='/thanhtung/import/catalog'){
      // Existing EC2 API authenticates the session and supplies only metadata.
      const upstream=await connect('/thanhtung/books','POST','{}')
      if(!upstream.ok)return await forward(upstream)
      const stored=await upstream.json()
      let result
      try{result=await browse(null,converter,await json(req))}catch(e){return send(400,e.message)}
      const known=new Map(stored.filter(x=>x.original_title&&x.original_author).map(x=>[JSON.stringify([x.original_title,x.original_author]),x]))
      for(const item of result.items){
        const match=known.get(JSON.stringify([item.originalTitle,item.originalAuthor]))
        if(match)item.possibleStory=match.id
      }
      return send(200,JSON.stringify(result),'application/json')
    }
    if(path==='/thanhtung/import/start'){
      let data
      try{data=await json(req)}catch{return send(400,rightsMessage)}
      if(data.rights!==true||typeof data.links!=='string'||!data.links.trim())return send(400,rightsMessage)
      return await forward(await connect(path,'POST',JSON.stringify({links:data.links,rights:true})))
    }
    return await forward(await connect(path,'POST',req))
  }catch{
    if(res.headersSent)return res.destroy()
    return send(502,failMessage)
  }
}
