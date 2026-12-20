import {sections,checkedUrl,bookLink} from './imports/txt80.mjs'
const genreCase=Object.entries(sections).filter(([key])=>key!=='all')
  .map(([key,label])=>`WHEN '${key}' THEN '${label}'`).join(' ')
const collate='COLLATE utf8mb4_0900_ai_ci'
const dataset=`WITH library AS (
  SELECT s.id, NULL AS source_key, s.id AS source_number,
    s.title ${collate} AS title, s.author ${collate} AS author,
    COALESCE(m.original_title,'') ${collate} AS originalTitle,
    COALESCE(m.genre,CASE WHEN s.id=2 THEN 'Tiên hiệp' WHEN s.id<=4 THEN 'Truyện ngắn' ELSE 'Chưa phân loại' END) ${collate} AS genre,
    COALESCE(m.description,'') ${collate} AS description,
    '' AS remote_cover,(i.cover_hash IS NOT NULL OR i.cover IS NOT NULL) AS hasCover,
    COUNT(p.id) AS total,COUNT(p.active_audio) AS audioCount
  FROM stories s
  LEFT JOIN book_metadata m ON m.story=s.id
  LEFT JOIN story_imports i ON i.story=s.id
  LEFT JOIN pages p ON p.story=s.id AND p.published=1
  GROUP BY s.id
  UNION ALL
  SELECT NULL,c.source_id,c.source_number,c.title,c.author,c.original_title,
    (CASE c.section ${genreCase} ELSE 'Chưa phân loại' END) ${collate},'',c.cover_url,0,0,0
  FROM studio_source_catalog c
  WHERE NOT EXISTS (
    SELECT 1 FROM txt80_sources t JOIN stories s ON s.id=t.story
    WHERE t.source_id=c.source_id COLLATE utf8mb4_0900_as_cs
  )
)`

export function libraryFilters(params){
  const clauses=[],args=[]
  const q=(params.get('q')||'').normalize('NFC').trim().slice(0,150)
  if(q){
    const like='%'+q.replace(/[!%_]/g,c=>'!'+c)+'%'
    clauses.push(`(title LIKE ? ESCAPE '!' OR author LIKE ? ESCAPE '!' OR originalTitle LIKE ? ESCAPE '!')`)
    args.push(like,like,like)
  }
  const genre=params.get('genre')
  if(genre&&genre!=='all'){clauses.push('genre=?');args.push(genre.slice(0,100))}
  const format=params.get('format')
  if(format==='audio')clauses.push('audioCount>0')
  if(format==='text')clauses.push('total>0 AND audioCount=0')
  if(format==='ready')clauses.push('total>0')
  const size={short:'total BETWEEN 1 AND 9',mid:'total BETWEEN 10 AND 100',long:'total>100'}
  if(Object.hasOwn(size,params.get('size')))clauses.push(size[params.get('size')])
  const value=Number(params.get('page'))
  const page=Number.isSafeInteger(value)&&value>0?Math.min(value,10000):1
  return {where:clauses.length?' WHERE '+clauses.join(' AND '):'',args,page}
}
function safeCover(value){
  try{return value?checkedUrl(value,'cover').href:''}catch{return ''}
}
export async function readLocalLibrary(db,params){
  const {where,args,page}=libraryFilters(params),limit=18
  const all=await db.prepare(dataset+' SELECT DISTINCT genre FROM library ORDER BY genre').all()
  const {n}=await db.prepare(dataset+' SELECT COUNT(*) n FROM library'+where).get(...args)
  const pages=Math.max(1,Math.ceil(n/limit)),current=Math.min(pages,page)
  const sort=params.get('sort')
  const stable='source_number DESC, source_key DESC'
  const order=sort==='chapters'?'total DESC, '+stable:sort==='az'?'title ASC, '+stable:
    'ROW_NUMBER() OVER (PARTITION BY (source_key IS NOT NULL) ORDER BY COALESCE(id=2,0) DESC, '+stable+'), (source_key IS NOT NULL)'
  const items=await db.prepare(dataset+' SELECT * FROM library'+where+' ORDER BY '+order+' LIMIT ? OFFSET ?')
    .all(...args,limit,(current-1)*limit)
  return {total:n,page:current,pages,genres:all.map(x=>x.genre),items:items.map(({remote_cover,source_key,...row})=>({
    ...row,id:row.id??source_key,cover:safeCover(remote_cover),pending:row.id===null
  }))}
}

export async function readLocalSourceBook(db,key,{includeSourceSynopsis=true}={}){
  if(!/^txt[0-9]{1,10}$/.test(key))return null
  const known=await db.prepare('SELECT s.id FROM txt80_sources t JOIN stories s ON s.id=t.story WHERE t.source_id=?').get(key)
  if(known)return {canonicalId:known.id}
  const row=await db.prepare('SELECT title,author,section,status,cover_url,source_url FROM studio_source_catalog WHERE source_id=?').get(key)
  if(!row)return null
  const summary=await db.prepare('SELECT description,state FROM studio_source_synopses WHERE source_id=?').get(key)
    .catch(e=>{if(e.code!=='ER_NO_SUCH_TABLE')throw e})
  const full=summary?.state==='saved'?summary.description||'':''
  const words=full.trim().split(/\s+/u)
  const excerpt=Array.from(words.slice(0,25).join(' '))
  const description=includeSourceSynopsis?full:excerpt.slice(0,240).join('')+(words.length>25||excerpt.length>240?'…':'')
  let sourceUrl=''
  try{const link=bookLink(row.source_url);if(link.key===key)sourceUrl=link.url}catch{}
  return {title:row.title,author:row.author,genre:sections[row.section]||'',status:row.status,
    description,descriptionState:summary?.state||'pending',sourceUrl,
    cover:safeCover(row.cover_url),chapters:[]}
}
