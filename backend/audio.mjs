import {assetPath} from './storage.mjs'
import {createReadStream,statSync} from 'node:fs'

export async function serveAudio({path,db,req,res,send}) {
  const id=path.match(/^\/api\/audio\/(\d+)$/)?.[1]
  const row=id && await db.prepare(db.mysql?
    'SELECT c.asset,c.mime,a.size FROM chapter_audio c JOIN assets a ON a.hash=c.asset WHERE c.id=?':
    'SELECT asset,mime FROM chapter_audio WHERE id=?').get(id)
  if (!row) return send(404)
  const file=db.mysql?null:assetPath(db,row.asset)
  const size=row.size??statSync(file).size
  if (!size) return send(404)
  res.setHeader('Accept-Ranges','bytes')
  const range=req.headers.range
  let start=0,end=size-1
  if(range!==undefined){
    const m=/^bytes=(\d*)-(\d*)$/.exec(range)
    start=m?.[1]?Number(m[1]):Math.max(0,size-Number(m?.[2]))
    if(m?.[1] && m[2]) end=Math.min(end,Number(m[2]))
    if(!m || !(m[1]||m[2]) || !(start<=end)){
      res.setHeader('Content-Range','bytes */'+size)
      return send(416)
    }
    res.setHeader('Content-Range',`bytes ${start}-${end}/${size}`)
  }
  res.writeHead(range?206:200,{'Content-Type':row.mime,'Content-Length':end-start+1})
  if(req.method==='HEAD') return res.end()
  if(db.mysql){
    const data=await db.prepare('SELECT SUBSTRING(packed,?,?) bytes FROM assets WHERE hash=?').get(start+1,end-start+1,row.asset)
    return res.end(data.bytes)
  }
  const stream=createReadStream(file,{start,end})
  stream.on('error',()=>res.destroy())
  res.on('close',()=>stream.destroy())
  return stream.pipe(res)
}
