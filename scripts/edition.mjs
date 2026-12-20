import {mysqlDb,mysqlPool} from '../backend/mysql.mjs'
import {mysqlEdition} from '../backend/mysql-writes.mjs'
import {readFileSync} from 'node:fs'
import {openLibrary,snapshot} from '../backend/db.mjs'
import {addTranslation,attachAudio} from '../backend/editions.mjs'

const [action,story,seq,label,file]=process.argv.slice(2)
if(!['audio','translation'].includes(action)||!file) throw Error('edition.mjs audio|translation story seq voice|edited|ai file')
const bytes=readFileSync(file)
if(process.env.DB_DRIVER==='mysql'){
  const db=mysqlDb(mysqlPool())
  try { console.log(await mysqlEdition(db,story,seq,action,label,bytes)) }
  finally { await db.close() }
}else{
const db=openLibrary()
try {
  console.log('Backup',snapshot())
  if(action==='audio') console.log('Audio',attachAudio(db,story,seq,label,bytes))
  else {
    const {title,body}=JSON.parse(bytes.toString())
    console.log('Version',addTranslation(db,story,seq,label,title,body))
  }
}finally{db.close()}
}
