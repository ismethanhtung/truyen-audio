import {request} from 'node:https'

export const origin='https://truyen-api.thanhtung.xyz'

// Local development serves edited frontend files. The EC2 API owns all state.
export function remoteRoute(req,res,path){
  if(path==='/thanhtung'||path.startsWith('/thanhtung/')){
    res.setHeader('Cache-Control','no-store')
    if(['GET','HEAD'].includes(req.method)){
      res.writeHead(302,{Location:origin+'/thanhtung'})
      res.end()
    }else{
      res.writeHead(409,{'Content-Type':'text/plain; charset=utf-8'})
      res.end('Trang quản trị đã chuyển lên EC2. Tải lại trang để tiếp tục.')
    }
    return true
  }
  if(!path.startsWith('/api/')&&!path.startsWith('/test/chapters/'))return false
  const headers={}
  for(const key of ['content-type','content-length','range','authorization']){
    if(req.headers[key])headers[key]=req.headers[key]
  }
  const upstream=request(origin,{path:req.url,method:req.method,headers},response=>{
    const out={}
    for(const key of ['content-type','content-length','content-range','accept-ranges','cache-control','x-content-type-options']){
      if(response.headers[key])out[key]=response.headers[key]
    }
    res.writeHead(response.statusCode,out)
    response.on('error',()=>res.destroy())
    response.pipe(res)
  })
  upstream.setTimeout(90000,()=>upstream.destroy(Error('EC2 timeout')))
  upstream.on('error',()=>{
    if(res.headersSent)return res.destroy()
    res.writeHead(502,{'Content-Type':'application/json; charset=utf-8'})
    res.end(JSON.stringify({error:'Không kết nối được EC2.'}))
  })
  res.on('close',()=>upstream.destroy())
  req.pipe(upstream)
  return true
}
