import {mysqlDb,mysqlPool} from '../backend/mysql.mjs'
import {mysqlEdition} from '../backend/mysql-writes.mjs'
import {readFileSync} from 'node:fs'

const [action,story,seq,label,file]=process.argv.slice(2)
if(!['audio','translation'].includes(action)||!file) throw Error('edition.mjs audio|translation story seq voice|edited|ai file')
if(process.env.DB_DRIVER!=='mysql')throw Error('Yêu cầu DB_DRIVER=mysql trên EC2 hoặc qua đường hầm. Không ghi SQLite.')
const bytes=readFileSync(file)
const db=mysqlDb(mysqlPool())
try { console.log(await mysqlEdition(db,story,seq,action,label,bytes)) }
finally { await db.close() }
