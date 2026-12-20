import {parse} from 'parse5'
import {setTimeout as sleep} from 'node:timers/promises'
import {decodeBook} from '../../src/lib/decode.mjs'

export const sections={all:'Tất cả thể loại',dushi:'Đô thị',yanqing:'Ngôn tình',xuanhuan:'Huyền huyễn',wuxia:'Võ hiệp, tiên hiệp',wangyou:'Võng du',junshi:'Quân sự, lịch sử',kehuan:'Khoa học viễn tưởng',danmei:'Đam mỹ, đồng nhân',wenxue:'Văn học',qita:'Khác'}
const origin='https://www.txt80.cc'
const hosts={
  html:['www.txt80.cc','txt80.cc'],
  cover:['img.txt80.cc','www.txt80.cc'],
  txt:['d.txt80.la','d.txt80.com','d.txt80.cc','d.txt02.com','d.txt02.cc','www.txt80.cc']
}
export function checkedUrl(value,kind='html',base=origin){
  const url=new URL(value.trim(),base)
  if(url.protocol==='http:')url.protocol='https:'
  if(url.protocol!=='https:'||url.port||url.username||url.password||!hosts[kind]?.includes(url.hostname))
    throw Error('Địa chỉ ngoài nguồn TXT80 được hỗ trợ.')
  url.hash=''
  return url
}
export function bookLink(value){
  const url=checkedUrl(value)
  const match=/^\/([a-z]+)\/(?:\d{4}\/\d{2}\/)?txt(\d{1,10})\.html?$/i.exec(url.pathname)
  if(!match||!Object.hasOwn(sections,match[1]))throw Error('Cần liên kết trang truyện TXT80 dạng /wuxia/txt123.html.')
  return {key:'txt'+match[2],url:origin+url.pathname,section:match[1]}
}
export function listUrl(section,page){
  if(!Object.hasOwn(sections,section)||!Number.isSafeInteger(page)||page<1||page>10000)throw Error('Danh mục hoặc trang không hợp lệ.')
  return origin+'/'+section+'/'+(page===1?'':'index_'+page+'.html')
}
const attr=(node,key)=>node?.attrs?.find(a=>a.name===key)?.value||''
function nodes(root,test,out=[]){
  if(!root||['script','style','noscript'].includes(root.tagName))return out
  if(test(root))out.push(root)
  for(const c of root.childNodes||[])nodes(c,test,out)
  return out
}
const tag=(root,name)=>nodes(root,n=>n.tagName===name)
const has=(node,cls)=>attr(node,'class').split(/\s+/).includes(cls)
function text(node){
  if(!node||['script','style','noscript'].includes(node.tagName)||attr(node,'id').startsWith('ad_'))return ''
  if(node.tagName==='br')return '\n'
  return node.value??(node.childNodes||[]).map(text).join('')
}
const clean=node=>text(node).replace(/[ \t\r]+/g,' ').replace(/\n+/g,'\n').trim()
export function listing(html,section,{metadata=false}={}){
  const root=parse(html), items=new Map()
  for(const card of nodes(root,n=>has(n,'slist'))){
    const anchor=tag(tag(card,'h4')[0],'a')[0]
    if(!anchor)continue
    try{
      const book=bookLink(attr(anchor,'href'))
      if(section!=='all'&&section!==book.section)continue
      if(metadata){
        const name=clean(anchor)
        const byline=clean(nodes(card,n=>has(n,'xm'))[0])
        const facts=clean(nodes(card,n=>has(n,'l'))[0])
        const status=/小说状态\s*[:：]\s*([^|]+)/u.exec(facts)?.[1].trim()||''
        const fileSize=/小说大小\s*[:：]\s*([\d.]+\s*(?:[KMG]?B))/iu.exec(facts)?.[1]||''
        const date=/发布时间\s*[:：]\s*(\d{4}-\d{2}-\d{2})/u.exec(facts)?.[1]||''
        const author=/小说作者\s*[:：]\s*(.+)$/u.exec(byline)?.[1].trim()||''
        const img=tag(nodes(card,n=>has(n,'pic'))[0],'img')[0]
        let cover=''
        try{
          const src=attr(img,'data-src')||attr(img,'src')
          if(src)cover=checkedUrl(src,'cover').href
        }catch{}
        Object.assign(book,{title:(name.match(/^《([^》]+)》/u)?.[1]||name||book.key).slice(0,250),
          author:author.slice(0,160),status:status.slice(0,80),fileSize,date,cover})
      }
      items.set(book.key,book)
    }catch{}
  }
  if(!items.size)throw Error('Không thấy danh sách truyện. Kiểm tra trang nguồn.')
  const pager=clean(nodes(root,n=>attr(n,'id')==='splitpage')[0])
  return {items:[...items.values()],pages:Number(/共\s*(\d+)\s*页/.exec(pager)?.[1])||null,total:Number(/总数\s*(\d+)/.exec(pager)?.[1])||null}
}
export function detail(html){
  const root=parse(html)
  const fields=tag(root,'dd').map(clean)
  const field=key=>fields.find(s=>s.startsWith(key))?.replace(/^[^:：]+[:：]\s*/,'').trim()||''
  const title=clean(tag(root,'h2')[0]),author=field('小说作者')
  const section=nodes(root,n=>has(n,'softsayxq'))[0]
  const description=clean(nodes(section,n=>has(n,'cont'))[0]||section).split(/声明\s*[:：]|本站声明|免责声明/)[0].trim()
  const download=tag(root,'a').map(n=>attr(n,'href').trim()).find(h=>/\/down\/txt[\da-z]+\.html?$/i.test(h))
  if(!title||!author||!download)throw Error('Trang truyện thiếu tên, tác giả hoặc liên kết tải.')
  const size=field('小说大小').match(/([\d.]+)\s*(KB|MB|GB|B)/i)
  const expected=size?Math.round(+size[1]*({B:1,KB:1024,MB:1048576,GB:1073741824})[size[2].toUpperCase()]):0
  const cover=attr(tag(root,'img').find(n=>has(n,'pics3')),'src')
  return {title,author,description,cover,expected,genre:field('小说分类'),status:field('小说状态'),date:field('发布时间'),download:checkedUrl(download).href}
}
// Catalog blurbs only: ignore chapter excerpts and source boilerplate.
export function synopsis(html){
  const root=parse(html)
  const title=clean(tag(root,'h2')[0])
  const author=tag(root,'dd').map(clean).find(v=>/^小说作者\s*[:：]/u.test(v))?.replace(/^[^:：]+[:：]\s*/u,'')||''
  const box=nodes(root,n=>has(n,'softsayxq'))[0]
  if(!title||!author||!box)throw Error('Không nhận diện được trang giới thiệu TXT80.')
  const raw=clean(nodes(box,n=>has(n,'cont'))[0]||box)
  return {title,author,description:Array.from(raw
    .split(/(?:^|\s)(?:声明\s*[:：]|本站声明|免责声明|第\s*[0-9零〇一二三四五六七八九十百千万]+\s*[章回节卷](?:\s|[:：])|正文\s*[:：])/u)[0]
    .trim()).slice(0,1200).join('')}
}
export function mirrors(html){
  const urls=new Set()
  for(const a of tag(parse(html),'a')){
    try{
      const url=checkedUrl(attr(a,'href'),'txt')
      if(/\.txt$/i.test(url.pathname))urls.add(url.href)
    }catch{}
  }
  if(!urls.size)throw Error('Trang tải không có liên kết TXT được hỗ trợ.')
  return [...urls]
}
const maxBytes={html:2*1024**2,cover:3*1024**2,txt:56*1024**2}
export async function request(value,kind='html',referer=origin,fetcher=fetch,check=null){
  let url=checkedUrl(value,kind)
  const signal=AbortSignal.timeout(kind==='txt'?90000:25000)
  for(let hop=0;hop<4;hop++){
    check?.(url)
    const res=await fetcher(url,{signal,redirect:'manual',headers:{referer:encodeURI(decodeURI(referer)),'user-agent':'ThongThaLibrary/1.0'}})
    if(res.status>=300&&res.status<400&&res.headers.get('location')){
      await res.body?.cancel()
      url=checkedUrl(res.headers.get('location'),kind,url)
      continue
    }
    if(!res.ok||res.status===206){
      await res.body?.cancel()
      const retryAfter=Number(res.headers.get('retry-after'))||0
      throw Object.assign(Error('HTTP '+res.status+' · '+url.host),{status:res.status,retryAfter})
    }
    const limit=maxBytes[kind],length=Number(res.headers.get('content-length'))
    if(length>limit){await res.body?.cancel();throw Error('Tệp vượt giới hạn '+limit/1024**2+' MB.')}
    const chunks=[]
    let size=0
    for await (const chunk of res.body){
      size+=chunk.length
      if(size>limit)throw Error('Tệp quá lớn.')
      chunks.push(chunk)
    }
    if(!size||(length&&!res.headers.has('content-encoding')&&size!==length))throw Error('Tệp tải về thiếu byte.')
    const bytes=Buffer.concat(chunks)
    if(kind==='html')return decodeBook(bytes).text
    if(kind==='cover' && ![ 'ffd8ff','89504e' ].includes(bytes.subarray(0,3).toString('hex')))throw Error('Định dạng bìa không hỗ trợ.')
    if(kind==='txt'&&(/html|json|xml/i.test(res.headers.get('content-type')||'')||/<!doctype|<html|<script/i.test(bytes.subarray(0,2048).toString())||bytes.subarray(0,2).toString()==='PK'))throw Error('Máy chủ trả nội dung khác TXT.')
    return bytes
  }
  throw Error('Quá nhiều lần chuyển hướng.')
}
export function pacedRequest(interval=1400){
  let next=0
  return async(...args)=>{
    if(next>Date.now())await sleep(next-Date.now())
    try{return await request(...args)}finally{next=Date.now()+interval}
  }
}
