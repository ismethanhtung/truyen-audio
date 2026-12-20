import {chapters} from './imports/split.mjs'
export {chapters}
import {saveBook} from './imports/save.mjs'
import {queueFor} from './imports/queue.mjs'
import {browseCatalog} from './imports/catalog.mjs'
import {readStoredCatalog} from './imports/catalog-store.mjs'
import {decodeBook} from '../src/lib/decode.mjs'
import {books} from './models.mjs'
import {quality} from './migration.mjs'
import {getCover} from './storage.mjs'
import {randomBytes, createHash, timingSafeEqual} from 'node:crypto'
import {readFileSync} from 'node:fs'

const sessions = new Map()
const attempts = new Map()
const ttl = 8 * 3600000
const hash = value => createHash('sha256').update(value).digest()
const page = name => readFileSync(new URL('../src/components/AdminPanel/'+name, import.meta.url), 'utf8')
export const studio=()=>page('studio.html')
  .replace('<!--import-->',()=>page('import.html'))
  .replace('/*studio*/',()=>page('studio.css'))
  .replace('/*importer*/',()=>page('importer.js'))
  .replace('/*catalog2*/',()=>page('catalog2.js'))
  .replace('<!--catalog2-->',()=>page('catalog2.html'))
export const adminLogin=()=>page('login.html')
const clean = (value, max) => typeof value === 'string' && value.trim().length <= max ? value.trim().normalize('NFC') : ''

async function payload(req) {
  const chunks = []
  let size = 0
  for await (const chunk of req) {
    size += chunk.length
    if (size > 100 * 1024 ** 2) throw Error('Dữ liệu vượt 100 MB.')
    chunks.push(chunk)
  }
  return JSON.parse(Buffer.concat(chunks).toString())
}

export async function admin(db, req, res, path, getConverter) {
  res.setHeader('Cache-Control','no-store')
  res.setHeader('X-Robots-Tag','noindex, nofollow')
  res.setHeader('X-Frame-Options','DENY')
  const send = (status, body, type='text/plain') => {
    res.writeHead(status, {'Content-Type':type+'; charset=utf-8'})
    res.end(body)
  }
  const token = req.headers.cookie?.match(/(?:^|; )story_admin=([a-f0-9]{64})(?:;|$)/)?.[1]
  const now = Date.now()
  for (const [key, expiry] of sessions) if (expiry <= now) sessions.delete(key)
  for (const [key, entry] of attempts) if (entry.until <= now) attempts.delete(key)
  const logged = sessions.has(token)
  if (logged && path === '/thanhtung/decode.js' && req.method === 'GET') {
    return send(200,readFileSync(new URL('../src/lib/decode.mjs',import.meta.url)),'text/javascript')
  }
  if (path === '/thanhtung' && req.method === 'GET') return send(200,logged?studio():adminLogin(),'text/html')
  if (logged && req.method === 'GET' && /^\/thanhtung\/cover\/\d+$/.test(path)) {
    const cover = await getCover(db,Number(path.split('/').at(-1)))
    if (!cover) return send(404,'')
    res.setHeader('X-Content-Type-Options','nosniff')
    return send(200,cover,cover[0] === 255 ? 'image/jpeg' : 'image/png')
  }
  if (req.method !== 'POST') return send(404,'Không tìm thấy.')
  if (req.headers.origin && req.headers.origin !== 'http://'+req.headers.host && req.headers.origin !== 'https://'+req.headers.host) return send(403,'Nguồn yêu cầu không hợp lệ.')
  if (req.headers['content-type']?.split(';')[0] !== 'application/json') return send(415,'Cần JSON.')
  try {
    if (path === '/thanhtung/login') {
      if(db.mysql && !process.env.ADMIN_PASSWORD)return send(403,'Chưa cấu hình đăng nhập quản trị.')
      const ip = req.socket.remoteAddress
      const attempt = attempts.get(ip) || {count:0, until:now+600000}
      if (attempt.count >= 10) return send(429,'Thử lại sau 10 phút.')
      const {password} = await payload(req)
      if (typeof password !== 'string' || !timingSafeEqual(hash(password),hash(process.env.ADMIN_PASSWORD || 'thanhtung'))) {
        attempt.count++
        attempts.set(ip,attempt)
        return send(401,'Sai mật khẩu.')
      }
      attempts.delete(ip)
      const key = randomBytes(32).toString('hex')
      sessions.set(key,now+ttl)
      res.setHeader('Set-Cookie','story_admin='+key+'; Path=/thanhtung; HttpOnly; SameSite=Strict; Max-Age=28800'+(req.socket.encrypted || req.headers['x-forwarded-proto']==='https'?'; Secure':''))
      return send(200,'OK')
    }
    if (!logged) return send(401,'Phiên đăng nhập đã hết.')
    if(path==='/thanhtung/catalog2/list'){
      try{return send(200,JSON.stringify(await readStoredCatalog(db,await payload(req))),'application/json')}
      catch(e){if(e.code==='ER_NO_SUCH_TABLE')return send(400,'Danh mục trên EC2 chưa được đồng bộ.');throw e}
    }
    if(path.startsWith('/thanhtung/import/')){
      const queue=await queueFor(db,getConverter)
      const action=path.split('/').at(-1), data=await payload(req)
      if(action==='catalog')return send(200,JSON.stringify(await browseCatalog(db,getConverter,data)),'application/json')
      if(action==='start'&&(data.rights!==true||typeof data.links!=='string'||!data.links.trim()))
        return send(400,'Chọn truyện hoặc nhập liên kết và xác nhận quyền sử dụng trước khi nhập.')
      const result=await queue.command(action,data)
      return send(200,JSON.stringify(result),'application/json')
    }
    if(path==='/thanhtung/description'){
      const {id,description}=await payload(req)
      const value=clean(description,15000)
      if(!Number.isSafeInteger(id)||!value)return send(400,'Mô tả cần có 1–15.000 ký tự.')
      const result=await db.prepare('UPDATE book_metadata SET description=?, updated_at=? WHERE story=?').run(value,Date.now(),id)
      return send(result.changes?200:404,result.changes?'Đã lưu mô tả.':'Không có truyện này.')
    }
    if (path === '/thanhtung/books') {
      const list=(await books(db)).map(book=>({...book,chapters:book.total})).sort((a,b)=>b.id-a.id)
      return send(200,JSON.stringify(list),'application/json')
    }
    if (path === '/thanhtung/title') {
      const {filename} = await payload(req)
      const stem = clean(filename,512).replace(/\.txt$/i,'').trim()
      const name = stem.match(/《([^》]+)》/u)?.[1] || stem
      const translated = /\p{Script=Han}/u.test(name) ? getConverter().convert(name) : name
      const title = translated.replace(/(?<![\p{L}\p{M}\p{N}])\p{Ll}/gu, letter => letter.toLocaleUpperCase('vi'))
      return send(200,JSON.stringify({title}),'application/json')
    }
    if (path === '/thanhtung/logout') { sessions.delete(token); return send(200,'OK') }
    if (!['/thanhtung/preview','/thanhtung/save'].includes(path)) return send(404,'Không tìm thấy.')
    const data = await payload(req)
    const title = clean(data.title,200), author = clean(data.author,160)
    if (!title || !author) return send(400,'Kiểm tra tên truyện và tác giả.')
    const source=data.source ? Buffer.from(data.source,'base64') : Buffer.from(data.text||'','utf8')
    if (source.length>56*1024**2) throw Error('Tệp TXT tối đa 56 MB.')
    const {text,encoding}=decodeBook(source,data.source?(data.encoding||'auto'):'utf-8')
    const list = chapters(text)
    const issues=list.flatMap((c,i)=>quality(c.body)==='ok'?[]:[i+1])
    if (issues.length && path.endsWith('/save')) throw Error('Thiếu nội dung ở mục '+issues.slice(0,20).join(', '))
    if (path.endsWith('/preview')) return send(200,JSON.stringify({issues,count:list.length, first:list.slice(0,5).map(c=>c.title), last:list.at(-1).title}),'application/json')
    const cover = data.cover ? Buffer.from(data.cover,'base64') : null
    if (cover && (cover.length > 3*1024**2 || !(cover.subarray(0,8).equals(Buffer.from('89504e470d0a1a0a','hex')) || cover.subarray(0,3).equals(Buffer.from('ffd8ff','hex'))))) return send(400,'Bìa phải là JPG/PNG tối đa 3 MB.')
    const metadata=[clean(data.originalTitle,300),clean(data.originalAuthor,200),clean(data.genre,100),
      clean(data.description,5000),clean(data.language,24),clean(data.status,40),clean(data.tags,500)]
    try {
      const id=await saveBook(db,{title,author,source,filename:clean(data.filename,512)||null,encoding,list,cover,metadata})
      return send(201,'Đã lưu '+title+' · '+list.length+' chương · #'+id)
    } catch(e) {
      if(e.code==='ER_DUP_ENTRY')return send(400,'Truyện của tác giả này đã tồn tại.')
      if(!db.mysql)throw e
      console.error(e.code)
      return send(500,'Không lưu được truyện.')
    }
  } catch(error) { return send(400,error.message) }
}
