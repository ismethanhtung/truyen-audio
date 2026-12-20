import {createHash,randomUUID} from 'node:crypto'
import {dirname,join} from 'node:path'
import {mkdirSync,readFileSync,writeFileSync,renameSync,existsSync,rmSync} from 'node:fs'
import {DatabaseSync} from 'node:sqlite'

export const digest = bytes => createHash('sha256').update(bytes).digest('hex')
export function assetPath(db,key) {
  if (!/^[a-f0-9]{64}$/.test(key)) throw Error('Mã tệp không hợp lệ')
  const file=db.prepare('PRAGMA database_list').get().file
  if (!file) throw Error('Cần database trên đĩa để lưu tệp')
  return join(dirname(file),'storage',key.slice(0,2),key)
}
function persist(file,key,bytes) {
  if (digest(bytes)!==key) throw Error('Sai mã kiểm tra tệp '+key)
  if (existsSync(file) && digest(readFileSync(file))===key) return
  mkdirSync(dirname(file),{recursive:true,mode:0o700})
  const tmp=file+'.'+randomUUID()
  try {
    writeFileSync(tmp,bytes,{mode:0o600,flag:'wx'})
    renameSync(tmp,file)
  } finally { rmSync(tmp,{force:true}) }
}
export function putAsset(db,bytes) {
  const key=digest(bytes)
  if (db.prepare('PRAGMA database_list').get().file) persist(assetPath(db,key),key,bytes)
  db.prepare('INSERT OR IGNORE INTO assets(hash,size,packed) VALUES(?,?,?)')
    .run(key,bytes.length,db.prepare('PRAGMA database_list').get().file?null:bytes)
  return key
}
export function readAsset(db,key) {
  const item=db.prepare('SELECT packed FROM assets WHERE hash=?').get(key)
  return item?.packed ? Buffer.from(item.packed) : readFileSync(assetPath(db,key))
}
// Automatic snapshots share immutable files in backups/storage. Manual exports
// pack their own bytes so a single SQLite file can still travel to another host.
export function copyAssets(source,target,pack=false) {
  const dest=new DatabaseSync(target)
  try {
    if (dest.prepare('PRAGMA user_version').get().user_version<2) return
    const update=dest.prepare('UPDATE assets SET packed=? WHERE hash=?')
    dest.exec('BEGIN')
    for(const {hash} of dest.prepare('SELECT hash FROM assets').all()) {
      const bytes=readAsset(source,hash)
      if (digest(bytes)!==hash) throw Error('Tệp bị hỏng '+hash)
      if (!pack) persist(assetPath(dest,hash),hash,bytes)
      update.run(pack?bytes:null,hash)
    }
    dest.exec('COMMIT')
  } finally { dest.close() }
}
export function getCover(db,id) {
  if(db.mysql)return db.prepare('SELECT COALESCE(a.packed,i.cover) cover FROM story_imports i LEFT JOIN assets a ON i.cover_hash=a.hash WHERE i.story=?').get(id).then(r=>r?.cover)
  const row=db.prepare('SELECT cover,cover_hash FROM story_imports WHERE story=?').get(id)
  return row?.cover_hash ? readAsset(db,row.cover_hash) : row?.cover
}
