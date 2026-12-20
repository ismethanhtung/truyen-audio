import {mysqlShelf} from './mysql-writes.mjs'
import {shelfItems,updateShelf} from './shelf.mjs'
import {createHash,randomBytes,scrypt,timingSafeEqual} from 'node:crypto'
import {promisify} from 'node:util'
import {createRemoteJWKSet,jwtVerify} from 'jose'
const jwks=createRemoteJWKSet(new URL('https://www.googleapis.com/oauth2/v3/certs'))
const derive=(p,s)=>promisify(scrypt)(p,s,64,{N:32768,r:8,p:3,maxmem:64*1024*1024})
const digest=t=>createHash('sha256').update(t).digest('hex')
const attempts=new Map()
export async function googleIdentity(token,audience,keys=jwks){
 if(!audience) throw Error()
 const {payload:p}=await jwtVerify(token,keys,{issuer:['accounts.google.com','https://accounts.google.com'],audience,algorithms:['RS256'],requiredClaims:['exp','sub','iat']})
 if(!p.email_verified || p.email_verified!==true || !p.email) throw Error()
 return p
}
export async function account(db,req,path,reply){
 const clientId=process.env.GOOGLE_CLIENT_ID||''
 const auth=req.headers.authorization||''
 const token=digest(auth.startsWith('Bearer ')?auth.slice(7):'')
 const me=await db.prepare('SELECT users.id,email FROM sessions JOIN users ON users.id=sessions.user WHERE token=? AND expires>?').get(token,Date.now())
 const state=async user=>({clientId,email:user?.email,items:user?await shelfItems(db,user.id):[]})
 if(req.method==='GET' && path==='/api/me') return reply(200,await state(me))
 if(req.method!=='POST') return reply(405)
 let raw='',data
 try{
   for await(const chunk of req){raw+=chunk;if(raw.length>12000)return reply(413)}
   data=JSON.parse(raw)
   if(!data||typeof data!=='object') throw Error()
 }catch{return reply(400)}
 if(path==='/api/logout'){
   await db.prepare('DELETE FROM sessions WHERE token=?').run(token)
   return reply(200,await state())
 }
 if(path==='/api/shelf'){
   if(!me)return reply(401)
   if(!await (db.mysql?mysqlShelf:updateShelf)(db,me.id,data))return reply(400)
   return reply(200,await state(me))
 }
 if(!['/api/login','/api/register','/api/google'].includes(path))return reply(404)
 const key=req.socket.remoteAddress
 const now=Date.now()
 const recent=(attempts.get(key)||[]).filter(t=>now-t<60000)
 if(recent.length>=20)return reply(429,{error:'Vui lòng thử lại sau một phút.'})
 attempts.set(key,[...recent,now])
 let user
 const conflict=()=>reply(409,{error:'Email đã có tài khoản. Hãy dùng cách đăng nhập ban đầu.'})
 if(path==='/api/google'){
   if(!clientId)return reply(503)
   let p
   try{p=await googleIdentity(data.credential,clientId)}catch{return reply(401)}
   await db.prepare(db.mysql?'INSERT IGNORE INTO users(email,google) VALUES(?,?)':'INSERT OR IGNORE INTO users(email,google) VALUES(?,?)').run(p.email.toLowerCase(),p.sub)
   user=await db.prepare('SELECT * FROM users WHERE google=?').get(p.sub)
   if(!user)return conflict()
 }else{
   const email=String(data.email||'').trim().toLowerCase()
   const pass=data.password
   if(email.length>254||!/^\S+@[^@\s]+\.\S+$/.test(email)||typeof pass!=='string'||pass.length<10||pass.length>128)return reply(400,{error:'Kiểm tra email và mật khẩu (10–128 ký tự).'})
   user=await db.prepare('SELECT * FROM users WHERE email=?').get(email)
   const salt=user?.hash?.split(':')[0]||randomBytes(16).toString('hex')
   const hash=await derive(pass,salt)
   if(path==='/api/register'){
     if(!(await db.prepare(db.mysql?'INSERT IGNORE INTO users(email,hash) VALUES(?,?)':'INSERT OR IGNORE INTO users(email,hash) VALUES(?,?)').run(email,salt+':'+hash.toString('hex'))).changes)return conflict()
     user=await db.prepare('SELECT * FROM users WHERE email=?').get(email)
   }else if(!user?.hash||!timingSafeEqual(hash,Buffer.from(user.hash.split(':')[1],'hex')))return reply(401,{error:'Email hoặc mật khẩu không đúng.'})
 }
 const secret=randomBytes(32).toString('hex')
 await db.prepare('DELETE FROM sessions WHERE expires<=?').run(now)
 await db.prepare('INSERT INTO sessions VALUES(?,?,?)').run(digest(secret),user.id,now+7*86400000)
 return reply(200,{...await state(user),token:secret})
}
