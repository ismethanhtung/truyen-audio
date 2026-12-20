import {execFileSync} from 'node:child_process'
import test from 'node:test'
import assert from 'node:assert/strict'
import {mkdirSync,mkdtempSync,rmSync,readFileSync,copyFileSync} from 'node:fs'
import {tmpdir} from 'node:os'
import {DatabaseSync} from 'node:sqlite'
import {books,migrate,catalog} from '../backend/models.mjs'
import {translated} from '../backend/books.mjs'
import {putAsset,readAsset,assetPath} from '../backend/storage.mjs'
import {addTranslation,attachAudio} from '../backend/editions.mjs'
import {updateShelf,shelfItems} from '../backend/shelf.mjs'
import {mounts,sourcePath} from '../src/App.mjs'
import {quality} from '../backend/migration.mjs'

process.env.LEGACY_CHAPTER_DIR='tests/fixtures/kiem-lai'

test('shared routes never export admin or private sources',()=>{
  for(const [source,path] of mounts){
    if(path)assert.equal(sourcePath(path),source)
    assert.doesNotMatch(source,/AdminPanel|seed|storage|backend/)
  }
  assert.equal(quality('------------'),'placeholder')
  assert.equal(quality('编辑正在处理中，请稍等片刻'),'placeholder')
  assert.equal(quality('Một'),'ok')
})

test('v1 upgrade is atomic, repeatable, keeps archived ids, translations and portable backups',async t=>{
  const dir=mkdtempSync(tmpdir()+'/tt-migrate-')
  process.env.DATA_DIR=dir+'/data'
  process.env.BACKUP_DIR=dir+'/backups'
  const {openLibrary,snapshot}=await import('../backend/db.mjs?v2')
  t.after(()=>rmSync(dir,{recursive:true,force:true}))
  const file=dir+'/data/library.sqlite'
  mkdirSync(dir+'/data',{recursive:true})
  let db=new DatabaseSync(file)
  db.exec(`CREATE TABLE stories(id INTEGER PRIMARY KEY,title TEXT,author TEXT);
    CREATE TABLE chapters(id INTEGER PRIMARY KEY,story_id INTEGER,title TEXT,audio BLOB);
    CREATE TABLE pages(id TEXT PRIMARY KEY,story INTEGER,seq INTEGER,title TEXT,body TEXT,source TEXT,audio INTEGER,kind TEXT);
    INSERT INTO stories VALUES(1,'Demo','A'),(5,'Bản cũ','Tác giả');
    INSERT INTO chapters VALUES(1,1,'Audio',X'1234');
    INSERT INTO pages VALUES('s5c1',5,1,'A','Có chữ',NULL,NULL,NULL),('s5c2',5,1,'B','------------',NULL,NULL,NULL);
    PRAGMA user_version=1;`)
  assert.throws(()=>migrate(db),/UNIQUE/)
  assert.equal(db.prepare('PRAGMA user_version').get().user_version,1)
  db.exec("UPDATE pages SET seq=2 WHERE id='s5c2'")
  db.close()
  db=openLibrary()
  migrate(db)
  assert.equal(books(db,5)[0].issues,1)
  assert.equal(books(db,2)[0].total,2)
  assert.equal(catalog(db).find(b=>b.id===2).chapters.length,2)
  assert.equal(db.prepare('SELECT count(*) n FROM pages WHERE published=0').get().n,1317)
  assert.equal(db.prepare('PRAGMA foreign_key_check').get(),undefined)
  db.exec("INSERT INTO users(id,email) VALUES(1,'test@example.test')")
  assert.ok(updateShelf(db,1,{story:2,page:'k1',paragraph:9}))
  assert.ok(updateShelf(db,1,{story:2,page:'k1',paragraph:10}))
  assert.equal(shelfItems(db,1)[0].paragraph,10)
  assert.equal(books(db,2)[0].reads,1)
  assert.equal(updateShelf(db,1,{story:2,page:'k1',paragraph:-1}),false)
  const ch=db.prepare("SELECT *,id page FROM pages WHERE id='k1'").get()
  const original=ch.body
  assert.equal((await translated(db,ch)).body,(await translated(db,ch)).body)
  assert.equal(db.prepare('SELECT count(*) n FROM translations').get().n,1)
  addTranslation(db,2,1,'edited','Kinh Trập','Văn bản biên tập')
  assert.equal((await translated(db,ch)).body,'Văn bản biên tập')
  assert.equal(db.prepare("SELECT body FROM pages WHERE id='k1'").get().body,original)
  assert.throws(()=>attachAudio(db,2,1,'test',Buffer.from('bad')))
  attachAudio(db,2,1,'test',readFileSync('seed/1.wav'))
  assert.equal(books(db,2)[0].audioCount,1)
  const data=Buffer.from('Bản gốc')
  const hash=putAsset(db,data)
  db.prepare('INSERT INTO imports(story,source_hash,imported_at,total) VALUES(5,?,?,2)').run(hash,Date.now())
  const exportSource=()=>execFileSync(process.execPath,['scripts/export-source.mjs','5',dir+'/raw.txt'],{stdio:'pipe'})
  exportSource()
  assert.deepEqual(readFileSync(dir+'/raw.txt'),data)
  assert.throws(exportSource)
  const {translateChapters}=await import('../scripts/translate.mjs')
  await translateChapters(db,2,1,2)
  assert.equal(db.prepare("SELECT count(*) n FROM translations WHERE page='k2'").get().n,1)
  const backup=snapshot()
  const auto=snapshot(true)
  const copy=new DatabaseSync(auto,{readOnly:true})
  assert.deepEqual(readAsset(copy,hash),data)
  copy.close()
  const path=assetPath(db,hash)
  db.close()
  rmSync(path)
  rmSync(file)
  copyFileSync(backup,dir+'/backups/restore.sqlite')
  db=openLibrary()
  assert.deepEqual(readFileSync(path),data)
  assert.equal(db.prepare('PRAGMA integrity_check').get().integrity_check,'ok')
  db.close()
})
