import {originArgs,originSql} from './imports/origin.mjs'
import {digest} from './storage.mjs'
import {chapterFields} from './migration.mjs'

export async function mysqlAsset(conn,bytes){
  const key=digest(bytes)
  await conn.execute('INSERT INTO assets(hash,size,packed) VALUES(?,?,?) ON DUPLICATE KEY UPDATE size=VALUES(size)',[key,bytes.length,bytes])
  return key
}

export function importMysql(db,{title,author,source,filename,encoding,list,cover,metadata,origin}){
  return db.transaction(async conn=>{
    const now=Date.now()
    const [result]=await conn.execute('INSERT INTO stories(title,author) VALUES(?,?)',[title,author])
    const id=result.insertId
    const hash=await mysqlAsset(conn,source)
    await conn.execute('INSERT INTO imports(story,filename,encoding,source_hash,imported_at,total) VALUES(?,?,?,?,?,?)',
      [id,filename,encoding,hash,now,list.length])
    await conn.execute('INSERT INTO story_imports(story,cover_hash) VALUES(?,?)',[id,cover?await mysqlAsset(conn,cover):null])
    await conn.execute('INSERT INTO book_metadata VALUES(?,?,?,?,?,?,?,?,?,?)',[id,...metadata,now,now])
    for(const [index,c] of list.entries()){
      await conn.execute(`INSERT INTO pages(id,story,seq,title,body,kind,quality,source_hash,source_number,chars)
        VALUES(?,?,?,?,?,?,?,?,?,?)`,['s'+id+'c'+(index+1),id,index+1,c.title,c.body,'Toàn văn',...chapterFields(c.title,c.body)])
    }
    if(origin)await conn.execute(originSql,originArgs(origin,id,source.length))
    return id
  })
}

export async function mysqlShelf(db,user,{story,saved,page,seconds=0,paragraph=0}){
  if(!Number.isSafeInteger(story)||!await db.prepare('SELECT 1 FROM stories WHERE id=?').get(story))return false
  const now=Date.now()
  if(typeof saved==='boolean'){
    await db.pool.execute(`INSERT INTO shelf(user,story,saved,updated) VALUES(?,?,?,?)
      ON DUPLICATE KEY UPDATE saved=VALUES(saved),updated=VALUES(updated)`,[user,story,+saved,now])
    return true
  }
  if(typeof page!=='string'||!Number.isFinite(seconds)||seconds<0||seconds>86400||
     !Number.isSafeInteger(paragraph)||paragraph<0||paragraph>1000000)return false
  return db.transaction(async conn=>{
    const [[ch]]=await conn.execute("SELECT active_audio FROM pages WHERE id=? AND story=? AND published=1 AND quality='ok'",[page,story])
    if(!ch||(!ch.active_audio && seconds>0))return false
    await conn.execute('SELECT id FROM users WHERE id=? FOR UPDATE',[user])
    const [[earlier]]=await conn.execute('SELECT seconds FROM reading_history WHERE user=? AND page=?',[user,page])
    await conn.execute(`INSERT INTO reading_history(user,page,updated,paragraph,seconds) VALUES(?,?,?,?,?)
      ON DUPLICATE KEY UPDATE updated=VALUES(updated),paragraph=VALUES(paragraph),seconds=VALUES(seconds)`,[user,page,now,paragraph,seconds])
    await conn.execute(`INSERT INTO shelf(user,story,page,seconds,updated,paragraph) VALUES(?,?,?,?,?,?)
      ON DUPLICATE KEY UPDATE page=VALUES(page),seconds=VALUES(seconds),updated=VALUES(updated),paragraph=VALUES(paragraph)`,
      [user,story,page,seconds,now,paragraph])
    await conn.execute(`INSERT INTO book_stats(story,read_count,listens) VALUES(?,?,?)
      ON DUPLICATE KEY UPDATE read_count=read_count+VALUES(read_count),listens=listens+VALUES(listens)`,
      [story,earlier?0:1,seconds>0&&!earlier?.seconds?1:0])
    return true
  })
}

export function mysqlEdition(db,story,seq,action,label,bytes) {
  return db.transaction(async conn=>{
    const [[page]]=await conn.execute("SELECT id,source_hash FROM pages WHERE story=? AND seq=? AND published=1 AND quality='ok' FOR UPDATE",[story,seq])
    if(!page)throw Error('Chương không hợp lệ')
    if(action==='translation'){
      const {title,body}=JSON.parse(bytes.toString())
      if(!['ai','edited'].includes(label)||!title.trim()||!body.trim())throw Error('Bản dịch không hợp lệ')
      const version=digest(JSON.stringify([title,body]))
      await conn.execute('INSERT IGNORE INTO translations VALUES(?,?,?,?,?,?,?)',[page.id,page.source_hash,label,version,title,body,Date.now()])
      return version
    }
    const wav=bytes.toString('ascii',0,4)==='RIFF' && bytes.toString('ascii',8,12)==='WAVE'
    const mp3=bytes.toString('ascii',0,3)==='ID3'||(bytes[0]===255 && (bytes[1]&224)===224)
    if(!label.trim()||(!wav&&!mp3))throw Error('Cần tên giọng và WAV hoặc MP3')
    const asset=await mysqlAsset(conn,bytes)
    const [result]=await conn.execute(`INSERT INTO chapter_audio(page,voice,asset,mime,source_hash,created_at)
      VALUES(?,?,?,?,?,?) ON DUPLICATE KEY UPDATE id=LAST_INSERT_ID(id),asset=VALUES(asset),mime=VALUES(mime),created_at=VALUES(created_at)`,
      [page.id,label,asset,wav?'audio/wav':'audio/mpeg',page.source_hash,Date.now()])
    await conn.execute('UPDATE pages SET active_audio=? WHERE id=?',[result.insertId,page.id])
    return result.insertId
  })
}
