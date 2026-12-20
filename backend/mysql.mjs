import mysql from 'mysql2/promise'
import {readFileSync} from 'node:fs'

export function mysqlPool(env=process.env) {
  for(const key of ['DB_HOST','DB_USER','DB_PASSWORD','DB_NAME'])
    if(!env[key])throw Error('Chưa cấu hình '+key)
  return mysql.createPool({
    host:env.DB_HOST,port:Number(env.DB_PORT||3306),user:env.DB_USER,password:env.DB_PASSWORD,
    serverPublicKey:env.DB_SERVER_PUBLIC_KEY?readFileSync(env.DB_SERVER_PUBLIC_KEY):undefined,
    database:env.DB_NAME,charset:'utf8mb4',connectionLimit:6,queueLimit:100,
    decimalNumbers:true,maxPreparedStatements:80,enableKeepAlive:true
  })
}
export async function initSchema(pool) {
  const ddl=readFileSync(new URL('./mysql.sql',import.meta.url),'utf8')
  for(const sql of ddl.split(';'))if(sql.trim())await pool.query(sql)
}
export function mysqlDb(pool){
  return {
    mysql:true,pool,close:()=>pool.end(),
    prepare(sql){
      const execute=async args=>(await pool.execute(sql,args))[0]
      return {
        all:(...args)=>execute(args),
        get:async(...args)=>(await execute(args))[0],
        run:async(...args)=>{
          const r=await execute(args)
          return {changes:r.affectedRows,lastInsertRowid:r.insertId}
        }
      }
    },
    async transaction(fn){
      const conn=await pool.getConnection()
      try{
        await conn.beginTransaction()
        const result=await fn(conn)
        await conn.commit()
        return result
      } catch(e){await conn.rollback();throw e}
      finally{conn.release()}
    }
  }
}
