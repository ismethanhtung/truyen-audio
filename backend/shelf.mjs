export function shelfItems(db,user) {
  return db.prepare(`SELECT s.*,p.seq FROM shelf s LEFT JOIN pages p ON p.id=s.page AND p.published=1
    WHERE s.user=? ORDER BY s.updated DESC`).all(user)
}

export function updateShelf(db,user,{story,saved,page,seconds=0,paragraph=0}) {
  if(!Number.isSafeInteger(story)||!db.prepare('SELECT 1 FROM stories WHERE id=?').get(story))return false
  const now=Date.now()
  if(typeof saved==='boolean'){
    db.prepare(`INSERT INTO shelf(user,story,saved,updated) VALUES(?,?,?,?)
      ON CONFLICT(user,story) DO UPDATE SET saved=excluded.saved,updated=excluded.updated`)
      .run(user,story,+saved,now)
    return true
  }
  if(typeof page!=='string'||!Number.isFinite(seconds)||seconds<0||seconds>86400||
     !Number.isSafeInteger(paragraph)||paragraph<0||paragraph>1000000)return false
  const chapter=db.prepare("SELECT active_audio AS audio FROM pages WHERE id=? AND story=? AND published=1 AND quality='ok'").get(page,story)
  if(!chapter||(!chapter.audio && seconds>0))return false
  db.exec('BEGIN IMMEDIATE')
  try{
    const earlier=db.prepare('SELECT seconds FROM reading_history WHERE user=? AND page=?').get(user,page)
    db.prepare(`INSERT INTO reading_history(user,page,updated,paragraph,seconds) VALUES(?,?,?,?,?)
      ON CONFLICT(user,page) DO UPDATE SET updated=excluded.updated,paragraph=excluded.paragraph,seconds=excluded.seconds`)
      .run(user,page,now,paragraph,seconds)
    db.prepare(`INSERT INTO shelf(user,story,page,seconds,updated,paragraph) VALUES(?,?,?,?,?,?)
      ON CONFLICT(user,story) DO UPDATE SET page=excluded.page,seconds=excluded.seconds,
      updated=excluded.updated,paragraph=excluded.paragraph`).run(user,story,page,seconds,now,paragraph)
    db.prepare(`INSERT INTO book_stats(story,reads,listens) VALUES(?,?,?)
      ON CONFLICT(story) DO UPDATE SET reads=reads+excluded.reads,listens=listens+excluded.listens`)
      .run(story,earlier?0:1,seconds>0&&!earlier?.seconds?1:0)
    db.exec('COMMIT')
    return true
  }catch(error){db.exec('ROLLBACK');throw error}
}
