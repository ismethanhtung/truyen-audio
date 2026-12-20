import assert from 'node:assert/strict'
import {mysqlPool,mysqlDb} from '../backend/mysql.mjs'
import {books} from '../backend/models.mjs'

const pool=mysqlPool()
try {
  const db=mysqlDb(pool)
  const identity=await db.prepare('SELECT DATABASE() AS db,CURRENT_USER() AS account,VERSION() AS version').get()
  assert.equal(identity.db,process.env.DB_NAME)
  const list=await books(db)
  const {total}=await db.prepare('SELECT COUNT(*) AS total FROM pages WHERE published=1').get()
  assert.ok(list.length>0)
  assert.equal(total,list.reduce((n,b)=>n+b.total,0))
  const invalid=await db.prepare('SELECT COUNT(*) AS n FROM pages p LEFT JOIN stories s ON s.id=p.story WHERE s.id IS NULL').get()
  assert.equal(invalid.n,0)
  console.log({...identity,books:list.length,chapters:total})
}finally{await pool.end()}
