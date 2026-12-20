import {mysqlDb,mysqlPool} from '../backend/mysql.mjs'
import {DatabaseSync} from 'node:sqlite'
import {writeFileSync} from 'node:fs'
import {join} from 'node:path'
import {digest,readAsset} from '../backend/storage.mjs'

const [story,target]=process.argv.slice(2)
if(!target)throw Error('Cần mã truyện và đường dẫn tệp đích')
const db=process.env.DB_DRIVER==='mysql'?mysqlDb(mysqlPool()):new DatabaseSync(join(process.env.DATA_DIR||'data','library.sqlite'),{readOnly:true})
try {
  const source=await db.prepare('SELECT source_hash,encoding FROM imports WHERE story=? ORDER BY id DESC LIMIT 1').get(story)
  if(!source)throw Error('Chưa lưu tệp gốc cho truyện này')
  const bytes=db.mysql?(await db.prepare('SELECT packed FROM assets WHERE hash=?').get(source.source_hash)).packed:readAsset(db,source.source_hash)
  if(digest(bytes)!==source.source_hash)throw Error('Bản gốc không khớp mã kiểm tra')
  writeFileSync(target,bytes,{flag:'wx',mode:0o600})
  console.log(target,source.encoding,bytes.length,'bytes')
}finally{await db.close()}
