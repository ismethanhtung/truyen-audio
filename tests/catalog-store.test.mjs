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

test('unified library pagination, search and filters stay on the server',async()=>{
  const {libraryFilters,readLocalLibrary,readLocalSourceBook}=await import('../backend/library-preview.mjs')
  const f=libraryFilters(new URLSearchParams('page=2&q=s%25_!&genre=Đô+thị&format=ready&size=short'))
  assert.equal(f.page,2)
  assert.match(f.where,/genre=\? AND total>0 AND total BETWEEN 1 AND 9/)
  assert.deepEqual(f.args,['%s!%!_!!%','%s!%!_!!%','%s!%!_!!%','Đô thị'])
  const db={prepare(sql){return {
    async get(){return sql.includes('COUNT(*)')?{n:40}:null},
    async all(...params){
      if(sql.includes('SELECT DISTINCT'))return [{genre:'Đô thị'}]
      assert.deepEqual(params,[18,18])
      return [{id:null,source_key:'txt42',title:'Tên truyện',remote_cover:'https://example.test/a.png'},
        {id:2,source_key:null,title:'Kiếm Lai',remote_cover:''}]
    }
  }}}
  const library=await readLocalLibrary(db,new URLSearchParams('page=2'))
  assert.equal(library.total,40)
  assert.deepEqual(library.items.map(({id,pending,cover})=>[id,pending,cover]),[['txt42',true,''],[2,false,'']])
  assert.equal(await readLocalSourceBook(db,'bad'),null)
})
