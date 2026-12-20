// One-way transfer over the EC2 tunnel. Only content tables are eligible.
import {DatabaseSync} from 'node:sqlite'
import assert from 'node:assert/strict'
import {mysqlDb,mysqlPool} from '../backend/mysql.mjs'
import {readAsset,digest} from '../backend/storage.mjs'

export async function move(db,source){
  const links=source.prepare('SELECT * FROM txt80_sources ORDER BY story').all()
  return db.transaction(async conn=>{
    const query=async(sql,args=[])=> (await conn.query(sql,args))[0]
    const [identity]=await query('SELECT DATABASE() db')
    assert.equal(identity.db,'thongtha')
    let added=0,verified=0
    for(const link of links){
      const id=link.story
      const local=sql=>source.prepare(sql).get(id)
      const story=local('SELECT id,title,author FROM stories WHERE id=?')
      const meta=local('SELECT * FROM book_metadata WHERE story=?')
      const file=local('SELECT story,filename,encoding,source_hash,imported_at,total FROM imports WHERE story=?')
      const cover=local('SELECT story,cover_hash FROM story_imports WHERE story=?')
      const pages=source.prepare('SELECT id,story,seq,title,body,kind,published,quality,source_hash,source_number,chars FROM pages WHERE story=? ORDER BY seq').all(id)
      assert.equal(file.total,pages.length)
      assert.equal(file.source_hash,link.content_hash)
      const [known]=await query('SELECT story,content_hash FROM txt80_sources WHERE source_id=?',[link.source_id])
      if(known){
        assert.equal(known.story,id)
        assert.equal(known.content_hash,file.source_hash)
      }else{
        assert.equal((await query('SELECT story FROM imports WHERE source_hash=?',[file.source_hash])).length,0)
        for(const hash of [file.source_hash,cover.cover_hash].filter(Boolean)){
          const bytes=readAsset(source,hash)
          assert.equal(digest(bytes),hash)
          await conn.execute('INSERT INTO assets(hash,size,packed) VALUES(?,?,?) ON DUPLICATE KEY UPDATE hash=VALUES(hash)',[hash,bytes.length,bytes])
        }
        await query('INSERT INTO stories SET ?',[story])
        await query('INSERT INTO book_metadata SET ?',[meta])
        await query('INSERT INTO imports SET ?',[file])
        await query('INSERT INTO story_imports SET ?',[cover])
        for(let i=0;i<pages.length;i+=50){
          await query('INSERT INTO pages(id,story,seq,title,body,kind,published,quality,source_hash,source_number,chars) VALUES ?',[pages.slice(i,i+50).map(Object.values)])
        }
        await query('INSERT INTO txt80_sources SET ?',[link])
        added++
      }
      const [check]=await query(`SELECT m.description,i.total,SHA2(a.packed,256) txt,SHA2(c.packed,256) cover
        FROM imports i JOIN book_metadata m ON m.story=i.story JOIN story_imports b ON b.story=i.story
        JOIN assets a ON a.hash=i.source_hash LEFT JOIN assets c ON c.hash=b.cover_hash WHERE i.story=?`,[id])
      assert.ok(check.description===meta.description&&check.total===pages.length&&check.txt===file.source_hash&&check.cover===cover.cover_hash)
      const rows=await query('SELECT id,title,SHA2(body,256) hash FROM pages WHERE story=? ORDER BY seq',[id])
      assert.equal(rows.length,pages.length)
      assert.ok(rows.every((r,i)=>r.id===pages[i].id&&r.title===pages[i].title&&r.hash===digest(pages[i].body)))
      verified+=rows.length
      console.log('Verified',link.source_id,rows.length)
    }
    return {added,verified}
  })
}
if(import.meta.main){
  assert.equal(process.env.DB_HOST,'127.0.0.1')
  assert.equal(process.env.DB_PORT,'3307')
  const source=new DatabaseSync('data/library.sqlite',{readOnly:true})
  const db=mysqlDb(mysqlPool())
  try{source.exec('BEGIN');console.log(await move(db,source))}
  finally{source.close();await db.close()}
}
