import {copyAssets} from './storage.mjs'
import {migrate} from "./models.mjs"
import { DatabaseSync } from 'node:sqlite'
import { existsSync, mkdirSync, readFileSync, readdirSync, renameSync, rmSync, statSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

const data = process.env.DATA_DIR || 'data'
const backups = process.env.BACKUP_DIR || 'backups'
const file = join(data, 'library.sqlite')
function ensureDirs(){
  mkdirSync(data,{recursive:true})
  mkdirSync(backups,{recursive:true})
}

function validate(path) {
  const db = new DatabaseSync(path, {readOnly:true})
  try {
    if (db.prepare('PRAGMA integrity_check').get().integrity_check !== 'ok' ||
        ![1,2].includes(db.prepare('PRAGMA user_version').get().user_version) ||
        db.prepare('PRAGMA foreign_key_check').get() ||
        !db.prepare('SELECT s.id,s.title,s.author,c.id,c.title,length(c.audio) FROM stories s JOIN chapters c ON s.id=c.story_id LIMIT 1').get())
      throw Error('DB không hợp lệ')
  } finally { db.close() }
}

export function openLibrary() {
  ensureDirs()
  const existing=existsSync(file)
  if (!existing) {
    const restore = join(backups,'restore.sqlite')
    if (existsSync(restore)) install(restore)
    else {
      const tmp = file+'.seed'
      rmSync(tmp,{force:true})
      const db = new DatabaseSync(tmp)
      try {
        db.exec(`BEGIN;
          CREATE TABLE stories(id INTEGER PRIMARY KEY,title TEXT NOT NULL,author TEXT NOT NULL);
          CREATE TABLE chapters(id INTEGER PRIMARY KEY,story_id INTEGER NOT NULL REFERENCES stories(id),
            title TEXT NOT NULL,audio BLOB NOT NULL CHECK(length(audio)>0));
          INSERT INTO stories VALUES(1,'Tiếng chuông dưới lòng sông','Bản đọc thử');
          PRAGMA user_version=1;`)
        const insert = db.prepare('INSERT INTO chapters VALUES(?,1,?,?)')
        for (const [id,title] of [[1,'Chuyến đò cuối'],[2,'Chiếc chìa khóa']])
          insert.run(id,title,readFileSync(new URL('../seed/'+id+'.wav',import.meta.url)))
        db.exec('COMMIT')
      } finally { db.close() }
      renameSync(tmp,file)
    }
  }
  validate(file)
  const db = new DatabaseSync(file)
  try {
    db.exec('PRAGMA busy_timeout=5000')
    if(existing && db.prepare('PRAGMA user_version').get().user_version===1) snapshot()
    migrate(db)
  } catch(error) { db.close(); throw error }
  return db
}

function copyDatabase(source,target,pack=false) {
  validate(source)
  const db = new DatabaseSync(source)
  const tmp = target+'.'+process.pid+'.tmp'
  try {
    db.prepare('VACUUM INTO ?').run(tmp)
    copyAssets(db,tmp,pack)
    validate(tmp)
    renameSync(tmp,target)
  } finally { db.close(); rmSync(tmp,{force:true}) }
}

function install(source) {
  ensureDirs()
  validate(source)
  if (existsSync(file)) snapshot()
  copyDatabase(source,file)
}

const rotation = () => readdirSync(backups).filter(n=>/^auto-\d+\.sqlite$/.test(n)).sort()
export function snapshot(auto=false) {
  ensureDirs()
  const target = join(backups,(auto?'auto-':'manual-')+Date.now()+'.sqlite')
  copyDatabase(file,target,!auto)
  if (auto) for (const old of rotation().slice(0,-16)) rmSync(join(backups,old))
  return target
}

export function tick() {
  const last = rotation().at(-1)
  if (!last || Date.now()-statSync(join(backups,last)).mtimeMs >= 3*3600000)
    console.log('Backup',snapshot(true))
}

if (import.meta.main) {
  if (process.argv[2]==='restore') install(process.argv[3] || join(backups,'restore.sqlite'))
  else if (process.argv[2]==='backup') {
    const path = snapshot()
    if (process.argv.includes('--stdout')) writeFileSync(1,readFileSync(path))
    else console.log(path)
  }
}
