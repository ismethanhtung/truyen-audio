import {detail,mirrors,checkedUrl,sections} from './txt80.mjs'
import {decodeBook} from '../../src/lib/decode.mjs'
import {inspect} from './quality.mjs'
import {chapters} from './split.mjs'
import {digest} from '../storage.mjs'

export async function fetchBook(book,request,converter,onStage=async()=>{}){
  const meta=detail(await request(book.url))
  const vi=s=>s?converter().convert(s).trim():''
  const title=vi(meta.title).replace(/(?<![\p{L}\p{M}\p{N}])\p{Ll}/gu,c=>c.toLocaleUpperCase('vi'))||meta.title
  const author=vi(meta.author)||meta.author
  if(title.length>200||author.length>160)throw Error('Tên truyện hoặc tác giả quá dài.')
  await onStage(title,'Tìm tệp TXT')
  const urls=mirrors(await request(meta.download,'html',book.url))
  let source,decoded,error
  for(const url of urls){
    await onStage(title,'Đang tải TXT')
    try{
      source=await request(url,'txt',meta.download)
      const result=decodeBook(source)
      if(/<html|<!doctype|<script|^\s*[{[]\s*"/i.test(result.text.slice(0,1024))||result.text.trim().length<100)
        throw Error('Tệp không chứa văn bản truyện hợp lệ.')
      if(meta.expected && source.length<meta.expected*.65)throw Error('Tệp ngắn hơn nhiều so với kích thước công bố.')
      decoded=result
      break
    }catch(e){if([403,429].includes(e.status))throw e;error=e}
  }
  if(!decoded)throw error||Error('Không lấy được TXT.')
  await onStage(title,'Kiểm tra chương')
  const list=chapters(decoded.text)
  const warnings=inspect(list,source.length,meta.expected)
  if(!meta.description)warnings.push('Thiếu mô tả')
  let cover=null
  if(meta.cover){
    try{cover=await request(checkedUrl(meta.cover,'cover').href,'cover',book.url)}
    catch(e){if(e.status===429)throw e;warnings.push('Không tải được ảnh bìa')}
  }
  const status=/完结|完本/.test(meta.status)?'Hoàn thành':/连载/.test(meta.status)?'Đang ra':vi(meta.status)
  const metadata=[meta.title,meta.author,sections[book.section]||vi(meta.genre),vi(meta.description.slice(0,10000)),'zh',status,'']
  return {title,author,source,filename:book.key+'.txt',encoding:decoded.encoding,list,cover,metadata,
    origin:{...book,meta,hash:digest(source),warnings}}
}
