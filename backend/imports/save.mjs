import {originSql,originArgs} from './origin.mjs'
import {importMysql} from '../mysql-writes.mjs'
import {putAsset} from '../storage.mjs'
import {chapterFields} from '../migration.mjs'

export function saveBook(db,data){
    if(db.mysql)return importMysql(db,data)
    const {title,author,source,filename,encoding,list,cover,metadata,origin}=data
    db.exec('BEGIN IMMEDIATE')
    try {
      if (db.prepare('SELECT id FROM stories WHERE title=? COLLATE NOCASE AND author=? COLLATE NOCASE').get(title,author)) throw Error('Truyện của tác giả này đã tồn tại.')
      const id = Number(db.prepare('INSERT INTO stories(title,author) VALUES(?,?)').run(title,author).lastInsertRowid)
      const now=Date.now()
      db.prepare('INSERT INTO story_imports(story,cover_hash) VALUES(?,?)').run(id,cover?putAsset(db,cover):null)
      db.prepare('INSERT INTO imports(story,filename,encoding,source_hash,imported_at,total) VALUES(?,?,?,?,?,?)')
        .run(id,filename,encoding,putAsset(db,source),now,list.length)
      db.prepare('INSERT INTO book_metadata VALUES(?,?,?,?,?,?,?,?,?,?)').run(id,...metadata,now,now)
      const insert=db.prepare(`INSERT INTO pages(id,story,seq,title,body,kind,quality,source_hash,source_number,chars)
        VALUES(?,?,?,?,?,?,?,?,?,?)`)
      list.forEach((c,i)=>insert.run('s'+id+'c'+(i+1),id,i+1,c.title,c.body,'Toàn văn',...chapterFields(c.title,c.body)))
      if(origin)db.prepare(originSql).run(...originArgs(origin,id,source.length))
      db.exec('COMMIT')
      return id
    } catch(error) { db.exec('ROLLBACK'); throw error }
}
