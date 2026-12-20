// Studio metadata previews may read the remote MySQL through the existing SSH tunnel.
// This is not used for login, content writes or any bulk synchronization.
import {readFileSync} from 'node:fs'
import {parseEnv} from 'node:util'
import {mysqlDb,mysqlPool} from './mysql.mjs'
import {readStoredCatalog} from './imports/catalog-store.mjs'
import {readLocalLibrary,readLocalSourceBook} from './library-preview.mjs'

let db
function localDb(){
  if(!db){
    let config
    try{config=parseEnv(readFileSync('.env.dataflare','utf8'))}
    catch{throw Error('Chưa có cấu hình MySQL EC2 cho Studio trên Mac.')}
    if(config.DB_DRIVER!=='mysql'||config.DB_HOST!=='127.0.0.1'||config.DB_PORT!=='3307'||config.DB_NAME!=='thongtha')
      throw Error('Studio chỉ đọc danh mục qua đường hầm MySQL của Thong Thả trên EC2.')
    db=mysqlDb(mysqlPool(config))
  }
  return db
}
export async function localStoredCatalog(input){
  try{return await readStoredCatalog(localDb(),input)}
  catch(e){
    if(e.code==='ER_NO_SUCH_TABLE')throw Error('Danh mục trên EC2 chưa được đồng bộ.')
    if(e.code)throw Error('Không đọc được MySQL EC2. Kiểm tra đường hầm SSH cổng 3307.')
    throw e
  }
}

export const localLibrary=params=>readLocalLibrary(localDb(),params)
export const localSourceBook=key=>readLocalSourceBook(localDb(),key)
