// Copy only library data into a new file. Never upload the local DB or account tables.
import {DatabaseSync} from 'node:sqlite'
import {existsSync} from 'node:fs'
import {readAsset,digest} from '../backend/storage.mjs'

export const tables=['stories','assets','chapters','book_metadata','story_imports','imports','pages','chapter_audio','translations']
export function exportLibrary(file,target) {
  if(!target || existsSync(target))throw Error('Cần đường dẫn mới để xuất truyện')
  const source=new DatabaseSync(file,{readOnly:true})
  const out=new DatabaseSync(target)
  try {
    source.exec('BEGIN')
    out.exec('BEGIN')
    for(const table of tables){
      const fields=source.prepare('PRAGMA table_info('+table+')').all().map(f=>f.name)
      out.exec('CREATE TABLE '+table+'('+fields.join(',')+')')
      const add=out.prepare('INSERT INTO '+table+' VALUES('+fields.map(()=>'?').join(',')+')')
      for(const row of source.prepare('SELECT * FROM '+table).iterate()){
        if(table==='assets'){
          row.packed=readAsset(source,row.hash)
          if(digest(row.packed)!==row.hash)throw Error('Sai mã tệp')
        }
        add.run(...fields.map(k=>row[k]))
      }
    }
    out.exec('COMMIT')
  } finally {out.close();source.close()}
}
if(import.meta.main)exportLibrary('data/library.sqlite',process.argv[2])
