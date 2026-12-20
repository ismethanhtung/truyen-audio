import {readFileSync} from 'node:fs'
import {createHash} from 'node:crypto'
import {books,catalog} from './models.mjs'
import {getCover} from './storage.mjs'
import {loadConverter,convertChapterTitles} from './vietphrase.mjs'

let converter
export function getConverter() {
  if (!converter) {
    const hash=createHash('sha256').update(readFileSync(new URL('./vietphrase.mjs',import.meta.url)))
    for (const name of ['ChinesePhienAmWords','VietPhrase','Names'])
      hash.update(readFileSync('dict/'+name+'.txt'))
    converter={...loadConverter('dict'),version:hash.digest('hex')}
  }
  return converter
}

export async function translated(db,chapter) {
  const curated=await db.prepare(`SELECT title,body,engine,version FROM translations
    WHERE page=? AND source_hash=? AND engine IN ('edited','ai')
    ORDER BY engine='edited' DESC, created_at DESC,${db.mysql?'version':'rowid'} DESC LIMIT 1`).get(chapter.page,chapter.source_hash)
  if (curated) return {...chapter,...curated}
  const c=getConverter()
  const key=[chapter.page,chapter.source_hash,'vietphrase',c.version]
  let text=await db.prepare('SELECT title,body FROM translations WHERE page=? AND source_hash=? AND engine=? AND version=?').get(...key)
  if (!text) {
    text={title:c.convertTitle(chapter.title),body:c.convert(chapter.body)}
    await db.prepare(db.mysql?'INSERT IGNORE INTO translations VALUES(?,?,?,?,?,?,?)':'INSERT OR IGNORE INTO translations VALUES(?,?,?,?,?,?,?)')
      .run(...key,text.title,text.body,Date.now())
  }
  return {...chapter,...text,dictSize:c.size,version:c.version}
}

export async function serveBooks({db,path,req,json,send,res}) {
  if(path==='/api/stories')return json(200,await catalog(db))
  if(path==='/api/books')return json(200,await books(db))
  const page=path.match(/^\/api\/pages\/([a-z0-9]+)$/)?.[1]
  if(page){
    const row=await db.prepare('SELECT * FROM pages WHERE id=?').get(page)
    return row?json(200,row):json(404)
  }
  const params=new URL(req.url,'http://localhost').searchParams
  const convert=path==='/api/convert'
  if(path==='/test/chapters/index.json'){
    const chapters=await db.prepare('SELECT seq id,title FROM pages WHERE story=2 AND published=1 ORDER BY seq').all()
    return json(200,{...(await books(db,2))[0],chapters})
  }
  const old=path.match(/^\/test\/chapters\/(\d+)\.json$/)
  const route=path.match(/^\/api\/books\/(\d+)(?:\/(cover|\d+))?$/)
  if (!route && !old && !convert) return send(404)
  const id=route ? Number(route[1]) : 2
  const part=convert ? params.get('chapter') : old?.[1]||route?.[2]
  if (convert && (!Number.isSafeInteger(Number(part)) || Number(part)<1)) return json(400,{error:'Chương không hợp lệ'})
  if(part==='cover'){
    const cover=await getCover(db,id)
    if(!cover)return send(404)
    res.setHeader('X-Content-Type-Options','nosniff')
    return send(200,cover,cover[0]===255?'image/jpeg':'image/png')
  }
  if(!part){
    const book=(await books(db,id))[0]
    if(!book)return send(404)
    const chapters=await db.prepare('SELECT seq AS id,title,active_audio AS audio,quality,source_number FROM pages WHERE story=? AND published=1 ORDER BY seq').all(id)
    return json(200,{...book,chapters:chapters.some(c=>/\p{Script=Han}/u.test(c.title))?convertChapterTitles(chapters,getConverter()):chapters})
  }
  const chapter=await db.prepare('SELECT id AS page,seq AS id,title,body,active_audio AS audio,quality,source_hash FROM pages WHERE story=? AND seq=? AND published=1').get(id,Number(part))
  if(!chapter)return send(404)
  if(chapter.quality!=='ok')return json(200,{...chapter,body:''})
  const vi=convert||params.get('lang')==='vi'
  return json(200,vi && /\p{Script=Han}/u.test(chapter.title+chapter.body)?await translated(db,chapter):chapter)
}
