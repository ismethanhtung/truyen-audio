import {DatabaseSync} from 'node:sqlite'
import {mysqlPool,mysqlDb,initSchema} from '../backend/mysql.mjs'
import {tables} from './export-library.mjs'
import {digest} from '../backend/storage.mjs'

export async function migrateMysql(pool,library,accounts) {
  await initSchema(pool)
  return mysqlDb(pool).transaction(async conn=>{
    const [[existing]]=await conn.query('SELECT (SELECT count(*) FROM stories)+(SELECT count(*) FROM users) n')
    if(existing.n)throw Error('MySQL đã có dữ liệu, từ chối ghi đè')
    for(const [db,names] of [[library,tables],[accounts,['users','sessions','shelf','reading_history','book_stats']]]){
      for(const table of names){
        const fields=db.prepare('PRAGMA table_info('+table+')').all().map(f=>f.name)
        if(!fields.length && ['reading_history','book_stats'].includes(table))continue
        if(!fields.length || fields.some(k=>!/^\w+$/.test(k)))throw Error('Sai schema '+table)
        const columns=fields.map(k=>mysqlQuote(table==='book_stats'&&k==='reads'?'read_count':k)).join(',')
        const sql='INSERT INTO '+table+' ('+columns+') VALUES ?'
        let batch=[], n=0
        for(const row of db.prepare('SELECT * FROM '+table).iterate()){
          if(table==='assets'&&digest(row.packed)!==row.hash)throw Error('Lỗi tệp')
          batch.push(fields.map(k=>row[k] instanceof Uint8Array?Buffer.from(row[k]):row[k]))
          n++
          if(batch.length>=40||table==='assets'){await conn.query(sql,[batch]);batch=[]}
        }
        if(batch.length)await conn.query(sql,[batch])
        const [[check]]=await conn.query('SELECT count(*) n FROM '+table)
        if(check.n!==n)throw Error('Sai số lượng '+table)
        console.log(table,n)
      }
    }
    const hashes=new Map()
    const expected=library.prepare('SELECT id,body FROM pages')
    for(const {id,body} of expected.iterate()){
      hashes.set(id,digest(body))
      if(typeof body!=='string')throw Error('Thiếu dữ liệu '+id)
    }
    const [rows]=await conn.query('SELECT id,SHA2(body,256) hash FROM pages')
    if(rows.some(r=>hashes.get(r.id)!==r.hash))throw Error('Nội dung sau chuyển đổi không khớp')
    console.log('Verified chapter hashes',rows.length)
  })
}
const mysqlQuote=s=>'\x60'+s+'\x60'
if(import.meta.main){
  const pool=mysqlPool()
  const source=new DatabaseSync(process.argv[2],{readOnly:true})
  const accounts=new DatabaseSync(process.argv[3],{readOnly:true})
  try{await migrateMysql(pool,source,accounts)}
  catch(e){console.error(e.code||e.message,e.sqlMessage?.slice(0,200));process.exitCode=1}
  finally{source.close();accounts.close();await pool.end()}
}
