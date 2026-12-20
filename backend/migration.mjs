import {readFileSync} from 'node:fs'
import {join} from 'node:path'
import {digest,putAsset} from './storage.mjs'

export function quality(body) {
  if (!body?.trim()) return 'empty'
  if (/编辑正在处理中|^[-_—*\s]+$/u.test(body)) return 'placeholder'
  return 'ok'
}

export function upgrade(db) {
  db.exec(`
    CREATE TABLE assets(hash TEXT PRIMARY KEY, size INTEGER NOT NULL, packed BLOB);
    ALTER TABLE story_imports ADD COLUMN cover_hash TEXT REFERENCES assets(hash);
    CREATE TABLE book_metadata(
      story INTEGER PRIMARY KEY REFERENCES stories, original_title TEXT, original_author TEXT,
      genre TEXT, description TEXT, language TEXT, status TEXT, tags TEXT,
      created_at INTEGER, updated_at INTEGER);
    CREATE TABLE imports(
      id INTEGER PRIMARY KEY, story INTEGER NOT NULL REFERENCES stories,
      filename TEXT, encoding TEXT, source_hash TEXT NOT NULL REFERENCES assets(hash),
      imported_at INTEGER NOT NULL, total INTEGER NOT NULL);
    ALTER TABLE pages ADD COLUMN published INTEGER NOT NULL DEFAULT 1;
    ALTER TABLE pages ADD COLUMN quality TEXT NOT NULL DEFAULT 'ok';
    ALTER TABLE pages ADD COLUMN source_hash TEXT;
    ALTER TABLE pages ADD COLUMN source_number TEXT;
    ALTER TABLE pages ADD COLUMN chars INTEGER;
    ALTER TABLE shelf ADD COLUMN paragraph INTEGER NOT NULL DEFAULT 0;
    CREATE TABLE translations(
      page TEXT NOT NULL REFERENCES pages, source_hash TEXT NOT NULL, engine TEXT NOT NULL,
      version TEXT NOT NULL, title TEXT NOT NULL, body TEXT NOT NULL, created_at INTEGER NOT NULL,
      PRIMARY KEY(page,source_hash,engine,version));
    CREATE TABLE chapter_audio(
      id INTEGER PRIMARY KEY, page TEXT NOT NULL REFERENCES pages, voice TEXT NOT NULL,
      asset TEXT NOT NULL REFERENCES assets(hash), mime TEXT NOT NULL, source_hash TEXT NOT NULL,
      created_at INTEGER NOT NULL, UNIQUE(page,voice,source_hash));
    ALTER TABLE pages ADD COLUMN active_audio INTEGER REFERENCES chapter_audio;
    CREATE TABLE reading_history(
      user INTEGER REFERENCES users, page TEXT REFERENCES pages, updated INTEGER NOT NULL,
      paragraph INTEGER DEFAULT 0, seconds REAL DEFAULT 0, PRIMARY KEY(user,page));
    CREATE TABLE book_stats(story INTEGER PRIMARY KEY REFERENCES stories, reads INTEGER DEFAULT 0, listens INTEGER DEFAULT 0);
    UPDATE pages SET published=0 WHERE story=2 AND id GLOB 'z[0-9]*';
    CREATE UNIQUE INDEX published_order ON pages(story,seq) WHERE published=1;
    INSERT INTO book_metadata(story,genre,language)
      SELECT id, CASE WHEN id=2 THEN 'Tiên hiệp' WHEN id IN (1,3,4) THEN 'Truyện ngắn' END,
      CASE WHEN id=2 THEN 'zh' WHEN id IN (1,3,4) THEN 'vi' END FROM stories;
  `)
  const folder=process.env.LEGACY_CHAPTER_DIR
  const load=name=>JSON.parse(readFileSync(join(folder,name+'.json'),'utf8'))
  if(!folder)throw Error('Nâng cấp SQLite cũ cần LEGACY_CHAPTER_DIR trỏ vào kho lưu trữ; ứng dụng EC2 không dùng bước này.')
  const index=load('index')
  if (!index.total || index.total!==index.chapters.length) throw Error('Mục lục Kiếm Lai không đầy đủ')
  const add=db.prepare('INSERT INTO pages(id,story,seq,title,body,kind) VALUES(?,2,?,?,?,?)')
  index.chapters.forEach(({id,title},i)=>{
    const ch=load(id)
    if (id!==i+1 || ch.id!==id || !ch.body?.trim()) throw Error('Chương Kiếm Lai lỗi '+id)
    add.run('k'+id,id,title,ch.body,'Toàn văn tiếng Trung')
  })
  const set=db.prepare('UPDATE pages SET quality=?,source_hash=?,source_number=?,chars=? WHERE id=?')
  const content=db.prepare('SELECT title,body FROM pages WHERE id=?')
  for (const {id} of db.prepare('SELECT id FROM pages').all()) {
    const {title,body}=content.get(id)
    set.run(...chapterFields(title,body),id)
  }
  const audio=db.prepare('INSERT INTO chapter_audio(id,page,voice,asset,mime,source_hash,created_at) VALUES(?,?,?,?,?,?,?)')
  if(db.prepare("SELECT 1 FROM pragma_table_info('chapters') WHERE name='audio'").get()){
    for (const c of db.prepare('SELECT c.id,c.audio,p.id page,p.source_hash FROM chapters c JOIN pages p ON p.audio=c.id').all())
      audio.run(c.id,c.page,'legacy',putAsset(db,c.audio),'audio/wav',c.source_hash,Date.now())
  }
  for(const row of db.prepare('SELECT story,cover FROM story_imports WHERE cover IS NOT NULL').all())
    db.prepare('UPDATE story_imports SET cover_hash=? WHERE story=?').run(putAsset(db,row.cover),row.story)
  db.exec('UPDATE pages SET active_audio=audio WHERE audio IN (SELECT id FROM chapter_audio); PRAGMA user_version=2')
}
export function chapterFields(title,body) {
  const number=/^(?:chương\s+|chapter\s+|第)([0-9ivxlcdm零〇一二三四五六七八九十百千万两]+)/iu.exec(title)?.[1]
  return [quality(body),digest(JSON.stringify([title,body])),number??null,Array.from(body||'').length]
}
