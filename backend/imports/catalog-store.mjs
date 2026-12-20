import {sections} from './txt80.mjs'

export const catalogSchema=[
  `CREATE TABLE IF NOT EXISTS studio_source_catalog (
    source_id VARCHAR(16) NOT NULL PRIMARY KEY,
    source_number BIGINT UNSIGNED NOT NULL,
    section VARCHAR(24) NOT NULL,
    title VARCHAR(750) NOT NULL,
    original_title VARCHAR(250) NOT NULL,
    author VARCHAR(480) NOT NULL,
    original_author VARCHAR(160) NOT NULL,
    status VARCHAR(80) NOT NULL,
    source_status VARCHAR(80) NOT NULL,
    cover_url VARCHAR(1200) NOT NULL,
    source_url VARCHAR(300) NOT NULL,
    source_date VARCHAR(10) NOT NULL,
    file_size VARCHAR(32) NOT NULL,
    updated_at BIGINT NOT NULL,
    KEY by_number(source_number, source_id),
    KEY by_section(section, source_number, source_id)
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
  `CREATE TABLE IF NOT EXISTS studio_source_sync (
    id TINYINT NOT NULL PRIMARY KEY,
    next_page INT NOT NULL DEFAULT 1,
    source_pages INT NOT NULL DEFAULT 0,
    source_total INT NOT NULL DEFAULT 0,
    state VARCHAR(20) NOT NULL DEFAULT 'ready',
    note VARCHAR(300) NOT NULL DEFAULT '',
    updated_at BIGINT NOT NULL DEFAULT 0
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`
]
export const lockName='thongtha:studio:txt80:metadata'
const states=['Đang ra','Hoàn thành','Nguồn ghi: trọn bộ','Chưa rõ']
export const cols=['source_id','source_number','section','title','original_title','author','original_author','status','source_status','cover_url','source_url','source_date','file_size','updated_at']
const nonKeys=cols.slice(1)
export const upsertCatalog=`INSERT INTO studio_source_catalog (${cols.join(',')}) VALUES ?
  ON DUPLICATE KEY UPDATE ${nonKeys.map(col=>col+'=VALUES('+col+')').join(',')}`
export function serializeCatalogRow(item,now){
  const parsed=new URL(item.url)
  const section=parsed.pathname.split('/')[1]
  if(!Object.hasOwn(sections,section)||!/^txt[0-9]{1,10}$/u.test(item.key))throw Error('Mã hoặc thể loại truyện không hợp lệ')
  const value=(v,len)=>Array.from(String(v??'')).slice(0,len).join('')
  return [item.key,Number(item.key.slice(3)),section,value(item.title,750),value(item.originalTitle,250),
    value(item.author,480),value(item.originalAuthor,160),value(item.status,80),value(item.originalStatus,80),
    value(item.cover,1200),value(item.url,300),value(item.date,10),value(item.fileSize,32),now]
}
export function catalogFilter(input={}){
  const query=typeof input.query==='string'?input.query.trim().normalize('NFC').slice(0,150):''
  const section=Object.hasOwn(sections,input.section)&&input.section!=='all'?input.section:''
  const status=states.includes(input.status)?input.status:''
  const limit=[12,25,50,100].includes(input.limit)?input.limit:50
  const page=Number.isSafeInteger(input.page)&&input.page>0?Math.min(input.page,10000):1
  const where=[],args=[]
  if(input.withoutContent===true)where.push(`NOT EXISTS (
    SELECT 1 FROM txt80_sources t JOIN stories s ON s.id=t.story
    WHERE t.source_id=c.source_id COLLATE utf8mb4_0900_as_cs
  )`)
  if(section){where.push('c.section=?');args.push(section)}
  if(status){where.push('c.status=?');args.push(status)}
  if(query){
    const pattern='%'+query.replace(/[!%_]/gu,c=>'!'+c)+'%'
    where.push(`(c.title LIKE ? ESCAPE '!' OR c.original_title LIKE ? ESCAPE '!' OR c.author LIKE ? ESCAPE '!' OR c.original_author LIKE ? ESCAPE '!' OR c.source_id=?)`)
    args.push(pattern,pattern,pattern,pattern,query)
  }
  return {where:where.length?' WHERE '+where.join(' AND '):'',args,limit,page}
}
// Sizes are estimates from the source, not bytes stored on EC2 (decimal MB).
export const catalogCountsSql=`WITH sizes AS (
    SELECT cover_url,CASE
      WHEN REGEXP_LIKE(size_label,'^[0-9]+([.][0-9]+)?[[:space:]]*(GB|MB|KB|B)$','c')
      THEN CAST(TRIM(LEFT(size_label,CHAR_LENGTH(size_label)-CHAR_LENGTH(unit))) AS DECIMAL(40,8)) *
        CASE unit
          WHEN 'GB' THEN 1000 WHEN 'MB' THEN 1 WHEN 'KB' THEN 0.001 WHEN 'B' THEN 0.000001
        END
    END AS size_mb
    FROM (SELECT cover_url,UPPER(TRIM(file_size)) size_label,
      REGEXP_SUBSTR(UPPER(TRIM(file_size)),'[A-Z]+$') unit FROM studio_source_catalog) source_sizes
  )
  SELECT COUNT(*) n,COUNT(NULLIF(cover_url,'')) covers,COUNT(size_mb) sized,
    SUM(size_mb) AS txt_mb FROM sizes`

export async function readStoredCatalog(db,input){
  if(!db?.mysql)throw Error('Danh mục nhập 2 chỉ đọc MySQL trên EC2.')
  const {where,args,limit,page}=catalogFilter(input)
  const [progress,counts,total,synopses]=await Promise.all([
    db.prepare('SELECT next_page,source_pages,source_total,state,note,updated_at FROM studio_source_sync WHERE id=1').get(),
    db.prepare(catalogCountsSql).get(),
    db.prepare('SELECT COUNT(*) n FROM studio_source_catalog c'+where).get(...args),
    db.prepare(`SELECT sync.state, sync.note, totals.checked, totals.saved
      FROM studio_synopsis_sync sync CROSS JOIN (
        SELECT COUNT(*) checked,COUNT(CASE WHEN state='saved' THEN 1 END) saved FROM studio_source_synopses
      ) totals WHERE sync.id=1`).get().catch(e=>{if(e.code!=='ER_NO_SUCH_TABLE')throw e})
  ])
  const pages=Math.max(1,Math.ceil(total.n/limit))
  const current=Math.min(pages,page)
  const items=await db.prepare(`SELECT c.source_id,c.section,c.title,c.original_title,c.author,c.original_author,
      c.status,c.source_status,c.cover_url,c.source_url,c.source_date,c.file_size,s.id AS story
    FROM studio_source_catalog c
    LEFT JOIN txt80_sources t ON t.source_id=c.source_id COLLATE utf8mb4_0900_as_cs
    LEFT JOIN stories s ON s.id=t.story`+where+' ORDER BY c.source_number DESC,c.source_id DESC LIMIT ? OFFSET ?')
    .all(...args,limit,(current-1)*limit)
  return {progress,counts,synopses,total:total.n,page:current,pages,limit,sections,items}
}
