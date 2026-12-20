import {sourcePath,pages,legacyCatalogRoutes} from '../src/App.mjs'
import {withTopbar} from './template.mjs'
import {readFileSync,createReadStream,statSync} from 'node:fs'

export async function serveView({db,path,req,send,res}) {
  const legacyUrl = new URL(req.url,'http://localhost')
  const redirect = location => {
    res.setHeader('Location',location)
    return send(308)
  }
  const digits = value => /^[1-9]\d*$/.test(value||'') && Number.isSafeInteger(Number(value))
  if(path==='/test/ben-ke')return redirect('/test/ben-ke/'+legacyUrl.search)
  if(path==='/test/ben-ke/')return send(200,readFileSync('src/legacy/test/ben-ke/index.html'),'text/html; charset=utf-8')
  if(path==='/test/book.html'){
    const bookId=legacyUrl.searchParams.get('id')
    return digits(bookId)?redirect('/truyen/'+bookId):send(404)
  }
  if(path==='/test/kiem-lai.html')return redirect('/truyen/2')
  if(path==='/test/read.html'){
    const bookId=legacyUrl.searchParams.get('book')||'2'
    const seq=legacyUrl.searchParams.get('c')||'1'
    if(!digits(bookId)||!digits(seq))return send(404)
    const query=new URLSearchParams()
    if(legacyUrl.searchParams.get('lang')!=='vi')query.set('lang','zh')
    const paragraph=legacyUrl.searchParams.get('p')
    if(digits(paragraph))query.set('p',paragraph)
    return redirect('/truyen/'+bookId+'/chuong/'+seq+(query.size?'?'+query:''))
  }
  if((!db||db.mysql)&&/^\/truyen\/txt[0-9]{1,10}\/?$/.test(path)){
    if(path.endsWith('/'))return redirect(path.slice(0,-1)+legacyUrl.search)
    res.setHeader('X-Robots-Tag','noindex, nofollow')
    const markup=withTopbar(readFileSync(sourcePath(pages['/truyen/:id']),'utf8'))
    return send(200,db?.mysql?markup.replace('<html ','<html data-catalog-live="true" '):markup,'text/html; charset=utf-8')
  }
  const novel=path.match(/^\/truyen\/([1-9]\d*)(?:\/chuong\/([1-9]\d*))?(\/)?$/)
  if(novel){
    const [,id,seq,slash]=novel
    if(!digits(id)||(seq&&!digits(seq)))return send(404)
    if(slash)return redirect(path.slice(0,-1)+legacyUrl.search)
    const file=sourcePath(pages[seq?'/truyen/:id/chuong/:seq':'/truyen/:id'])
    const exists=!db||await db.prepare('SELECT 1 FROM stories WHERE id=?').get(Number(id))
    return send(exists?200:404,withTopbar(readFileSync(file,'utf8')),'text/html; charset=utf-8')
  }
  if(Object.hasOwn(legacyCatalogRoutes,path))return redirect(legacyCatalogRoutes[path]+legacyUrl.search)
  if(path.endsWith('/')&&Object.values(legacyCatalogRoutes).includes(path.slice(0,-1)))
    return redirect(path.slice(0,-1)+legacyUrl.search)
  if(path==='/tu-truyen/')return redirect('/tu-truyen'+legacyUrl.search)
  if(path.endsWith('/')&&['/dang-nhap','/dang-ky','/tai-khoan'].includes(path.slice(0,-1)))return redirect(path.slice(0,-1)+legacyUrl.search)
  if(Object.hasOwn(pages,path) && !path.includes(':')){
    const tab=({'/dang-nhap':'login','/dang-ky':'register','/tai-khoan':'account'})[path]
    const markup=withTopbar(readFileSync(sourcePath(pages[path]),'utf8'),{tab})
    const libraryMarkup=path==='/thu-vien'?(!db ? markup.replace('data-catalog-preview="false"','data-catalog-preview="true"') : db.mysql ? markup.replace('<html ','<html data-catalog-live="true" '):markup):markup
    return send(200,libraryMarkup,'text/html; charset=utf-8')
  }
  if(/^\/(?:shared|shelf|novel|account)\/[a-z-]+\.(js|css)$/.test(path)){
    try{return send(200,readFileSync(sourcePath(path.slice(1))),path.endsWith('.js')?'text/javascript':'text/css')}
    catch{return send(404)}
  }
  if(path==='/account/ambient.svg')return send(200,readFileSync('public/account/ambient.svg'),'image/svg+xml; charset=utf-8')
  if(path==='/account/ambient.mp4'){
    const file='public/account/ambient.mp4'
    const size=statSync(file).size
    let start=0,end=size-1
    const range=req.headers.range
    res.setHeader('Cache-Control','public, max-age=3600')
    res.setHeader('Accept-Ranges','bytes')
    if(range!==undefined){
      const match=/^bytes=(\d*)-(\d*)$/.exec(range)
      if(match?.[1])start=Number(match[1])
      if(match?.[1]&&match[2])end=Math.min(end,Number(match[2]))
      if(!match?.[1]&&match?.[2])start=Math.max(0,size-Number(match[2]))
      if(!(match?.[1]||match?.[2])||!Number.isSafeInteger(start)||!Number.isSafeInteger(end)||start>end||(!match[1]&&Number(match[2])===0)){
        res.setHeader('Content-Range','bytes */'+size)
        return send(416)
      }
      res.setHeader('Content-Range',`bytes ${start}-${end}/${size}`)
    }
    res.writeHead(range===undefined?200:206,{'Content-Type':'video/mp4','Content-Length':end-start+1})
    if(req.method==='HEAD')return res.end()
    const media=createReadStream(file,{start,end})
    media.on('error',()=>res.destroy())
    res.on('close',()=>media.destroy())
    return media.pipe(res)
  }
  const assets=new Map([['/css',['css/index.html','text/html']],['/css/',['css/index.html','text/html']],['/app.js',['app.js','text/javascript']],['/style.css',['style.css','text/css']],['/kiem.png',['kiem.png','image/png']],['/river.svg',['river.svg','image/svg+xml']]])
  assets.set('/home.js',['home.js','text/javascript'])
  assets.set('/sail.svg',['sail.svg','image/svg+xml'])
  if(assets.has(path)){
    const [name,type]=assets.get(path)
    const body=readFileSync(sourcePath(name))
    return send(200,body,type+'; charset=utf-8')
  }
  if((path.startsWith('/fanqie/')||path.startsWith('/test/'))&&!path.includes('..')){
    const file=sourcePath(path.slice(1))
    const ext=path.slice(path.lastIndexOf('.')+1).toLowerCase()
    const mime={css:'text/css; charset=utf-8',js:'text/javascript; charset=utf-8',html:'text/html; charset=utf-8',json:'application/json; charset=utf-8',png:'image/png',jpg:'image/jpeg',jpeg:'image/jpeg',gif:'image/gif',webp:'image/webp',svg:'image/svg+xml',woff:'font/woff',woff2:'font/woff2',ttf:'font/ttf'}[ext]
    if(mime){
      try{
        return send(200,readFileSync(file),mime)
      }catch{return send(404)}
    }
  }
  return send(404)
}
