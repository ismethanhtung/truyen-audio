import test from 'node:test'
import assert from 'node:assert/strict'
import {catalogFilter,serializeCatalogRow,cols} from '../backend/imports/catalog-store.mjs'

test('metadata catalog excludes TXT and keeps search wildcards literal',()=>{
  const f=catalogFilter({section:'wuxia',status:'Đang ra',page:3,limit:100,query:'x%_!'})
  assert.match(f.where,/c\.section=\? AND c\.status=\?/)
  assert.deepEqual(f.args,['wuxia','Đang ra','%x!%!_!!%','%x!%!_!!%','%x!%!_!!%','%x!%!_!!%','x%_!'])
  assert.equal(f.page,3)
  assert.equal(f.limit,100)
  assert.equal(catalogFilter({limit:50000}).limit,50)
  const row=serializeCatalogRow({key:'txt123',title:'Sách mẫu',url:'https://www.txt80.cc/wuxia/txt123.html',body:'never written',source:'not saved'},100)
  assert.equal(row.length,cols.length)
  assert.ok(row.includes('Sách mẫu'))
  assert.ok(!row.includes('never written'))
  assert.ok(!row.includes('not saved'))
})
