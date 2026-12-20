import {digest,putAsset} from './storage.mjs'
import {quality} from './migration.mjs'

function findPage(db,story,seq) {
  const page=db.prepare("SELECT id,source_hash FROM pages WHERE story=? AND seq=? AND published=1 AND quality='ok'").get(story,seq)
  if (!page) throw Error('Không có chương hợp lệ')
  return page
}

export function addTranslation(db,story,seq,engine,title,body) {
  if (!['edited','ai'].includes(engine)||!title.trim()||quality(body)!=='ok') throw Error('Bản dịch không hợp lệ')
  const page=findPage(db,story,seq)
  const version=digest(JSON.stringify([title,body]))
  db.prepare('INSERT OR IGNORE INTO translations VALUES(?,?,?,?,?,?,?)')
    .run(page.id,page.source_hash,engine,version,title,body,Date.now())
  return version
}

export function attachAudio(db,story,seq,voice,bytes) {
  const wav=bytes.toString('ascii',0,4)==='RIFF' && bytes.toString('ascii',8,12)==='WAVE'
  const mp3=bytes.toString('ascii',0,3)==='ID3'||(bytes[0]===255 && (bytes[1]&224)===224)
  if(!voice.trim()||(!wav&&!mp3))throw Error('Cần tên giọng và WAV hoặc MP3')
  const page=findPage(db,story,seq)
  db.exec('BEGIN IMMEDIATE')
  try {
    const asset=putAsset(db,bytes)
    const {id}=db.prepare(`INSERT INTO chapter_audio(page,voice,asset,mime,source_hash,created_at)
      VALUES(?,?,?,?,?,?) ON CONFLICT(page,voice,source_hash) DO UPDATE SET
      asset=excluded.asset,mime=excluded.mime,created_at=excluded.created_at RETURNING id`)
      .get(page.id,voice,asset,wav?'audio/wav':'audio/mpeg',page.source_hash,Date.now())
    db.prepare('UPDATE pages SET active_audio=? WHERE id=?').run(id,page.id)
    db.exec('COMMIT')
    return id
  }catch(error){db.exec('ROLLBACK');throw error}
}
