import {listing,listUrl,sections,request} from './txt80.mjs'

const cache=new Map()
let active=false
async function sourcePage(section,page){
  const url=listUrl(section,page)
  const cached=cache.get(url)
  if(cached&&cached.until>Date.now())return cached.data
  if(active)throw Error('Đang tải một trang nguồn. Thử lại sau giây lát.')
  active=true
  try{
    const data=listing(await request(url),section,{metadata:true})
    if(cache.size>=32)cache.delete(cache.keys().next().value)
    cache.set(url,{until:Date.now()+180000,data})
    return data
  }finally{active=false}
}
export const sourceStatus=label=>{
  if(/连载/u.test(label))return 'Đang ra'
  if(/完结|完本/u.test(label))return 'Hoàn thành'
  if(/全集|全本/u.test(label))return 'Nguồn ghi: trọn bộ'
  return 'Chưa rõ'
}
export async function browseCatalog(db,converter,{section='all',page=1}={},load=sourcePage){
  listUrl(section,page)
  const result=await load(section,page)
  const ids=result.items.map(x=>x.key)
  const exists=db&&ids.length?await db.prepare(
    'SELECT t.source_id,t.story,t.note FROM txt80_sources t JOIN stories s ON s.id=t.story WHERE t.source_id IN ('+ids.map(()=>'?').join(',')+')'
  ).all(...ids):[]
  const saved=new Map(exists.map(x=>[x.source_id,x]))
  const vi=value=>{
    if(!value||!/\p{Script=Han}/u.test(value))return value
    return converter().convert(value).trim()||value
  }
  return {...result,section,page,items:result.items.map(item=>{
    const {title,author,status,section,...other}=item
    const match=saved.get(item.key)
    const converted=vi(title)
    return {...other,title:converted.replace(/(?<![\p{L}\p{M}\p{N}])\p{Ll}/gu,c=>c.toLocaleUpperCase('vi')),
      originalTitle:title,originalAuthor:author,author:vi(author),genre:sections[section],status:sourceStatus(status||''),originalStatus:status,
      savedStory:match?.story||null,needsReview:Boolean(match?.note)}
  })}
}
