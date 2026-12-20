import test from 'node:test'
import assert from 'node:assert/strict'
import {mysqlDb,mysqlPool} from '../backend/mysql.mjs'
import {tables} from '../scripts/export-library.mjs'

test('migration only exports the library, never local identities or reader history',()=>{
  assert.deepEqual(tables,['stories','assets','chapters','book_metadata','story_imports','imports','pages','chapter_audio','translations'])
  assert.throws(()=>mysqlPool({}),/DB_HOST/)
})
test('failed MySQL transaction rolls back on the same connection and releases it',async()=>{
  const calls=[]
  const conn=Object.fromEntries(['beginTransaction','commit','rollback','release'].map(name=>[name,()=>calls.push(name)]))
  const db=mysqlDb({getConnection:async()=>conn})
  await assert.rejects(db.transaction(connection=>{assert.equal(connection,conn);throw Error('invalid')}),/invalid/)
  assert.deepEqual(calls,['beginTransaction','rollback','release'])
  calls.length=0
  assert.equal(await db.transaction(()=>42),42)
  assert.deepEqual(calls,['beginTransaction','commit','release'])
})
