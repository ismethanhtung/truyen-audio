import {upgrade} from './migration.mjs'
import {readFileSync} from 'node:fs'
const index=JSON.parse(readFileSync(new URL('../seed/kiem.json',import.meta.url)))
const river=[
 'Đêm ấy, khi chuyến đò cuối cùng vừa rời bến, An nghe thấy tiếng chuông từ dưới đáy sông. Ba tiếng, chậm rãi. Đó là cách cha vẫn gọi cô về ăn cơm, trước ngày ông mất tích.',
 'Sáng hôm sau, An tìm thấy một chiếc chìa khóa trong lưới cá. Trên thân đồng đã xanh rỉ, ai đó khắc số nhà cũ của cô. Ngôi nhà ấy đã chìm dưới lòng hồ từ mười năm trước.'
]
export function migrate(db){
 if(db.prepare('PRAGMA user_version').get().user_version===2)return
 db.exec('BEGIN IMMEDIATE')
 try {
 db.exec(`
 CREATE TABLE IF NOT EXISTS story_imports(story INTEGER PRIMARY KEY REFERENCES stories(id),cover BLOB);
 CREATE TABLE IF NOT EXISTS users(id INTEGER PRIMARY KEY,email TEXT UNIQUE NOT NULL,hash TEXT,google TEXT UNIQUE);
 CREATE TABLE IF NOT EXISTS sessions(token TEXT PRIMARY KEY,user INTEGER REFERENCES users,expires INTEGER);
 CREATE TABLE IF NOT EXISTS pages(id TEXT PRIMARY KEY,story INTEGER REFERENCES stories,seq INTEGER,title TEXT,body TEXT,source TEXT,audio INTEGER REFERENCES chapters,kind TEXT);
 CREATE INDEX IF NOT EXISTS page_order ON pages(story,seq);
 CREATE TABLE IF NOT EXISTS shelf(user INTEGER REFERENCES users,story INTEGER REFERENCES stories,saved INTEGER DEFAULT 0,page TEXT REFERENCES pages,seconds REAL DEFAULT 0,updated INTEGER,PRIMARY KEY(user,story));
 INSERT OR IGNORE INTO stories VALUES(2,'Kiếm Lai','Phong Hỏa Hí Chư Hầu'),(3,'Thư gửi mùa hạ','Bến Kể'),(4,'Trạm cuối đêm nay','Bến Kể');`)
 const add=db.prepare('INSERT OR IGNORE INTO pages VALUES(?,?,?,?,?,?,?,?)')
 for(const c of db.prepare('SELECT id,title FROM chapters WHERE story_id=1 ORDER BY id').all())
   add.run('a'+c.id,1,c.id,c.title,river[c.id-1]||'',null,c.id,'Truyện ngắn')
 index.forEach(([id,title],i)=>add.run('z'+id,2,i+1,
   ['Kinh Trập','Mở cửa','Mặt trời mọc','Chim hoàng điểu','Quẻ hạ'][i]||title,
   i===0?'Ở ngõ Nê Bình, Trần Bình An vẫn làm lễ đuổi côn trùng đầu xuân như thuở cha mẹ còn sống. Nhưng trong thị trấn chuyên nung đồ sứ, những lò quan đã tắt lửa theo lệnh triều đình. Cậu bé mồ côi vừa học được chút nghề đã mất kế sinh nhai. Người thầy khó tính từng chỉ bảo cậu cũng đã qua đời, mặt hướng về phía lò nung.':'',
   'https://read.zongheng.com/chapter/672340/'+id+'.html',null,i===0?'Tóm tắt tiếng Việt':'Nguyên tác tiếng Trung'))
 add.run('summer',3,1,'Con tem ngược',`Hồi tôi mười tuổi, bà ngoại đi học chữ. Bài tập đầu tiên của bà là viết địa chỉ nhà tôi. Mỗi tối, sau khi rửa sạch cái nồi kho cá, bà lấy đũa chấm nước, viết lên mặt bàn. Chữ cuối cùng vừa xong thì số nhà ở đầu dòng đã khô mất.\n\nMùa hè ấy tôi nhận được một phong bì rỗng, con tem dán ngược. Mẹ tôi định gọi điện về quê. Tôi ngăn mẹ lại. Tôi biết bức thư nằm ở đâu.\n\nTôi cắt mặt trước phong bì, kẹp nó vào cuốn tập đọc. Lần đầu tiên trong đời, tôi thấy tên mình được viết bằng nét chữ của một người đã phải học suốt cả mùa hè mới gửi được nó đi.`,null,null,'Truyện ngắn')
 add.run('night',4,1,'Người khách ngủ quên',`Chuyến xe cuối có một ông khách cứ đến cầu vượt là ngủ. Tôi làm phụ xe, thuộc cả cái cách ông gấp tờ báo làm tư kê lên vai. Đến trạm bệnh viện, tôi vỗ nhẹ vào thành ghế hai cái.\n\nMột tối, ông đưa tôi mẩu giấy ghi tên một trạm xa hơn. “Hôm nay cho bác ngủ thêm ba bến nhé.”\n\nTôi nhìn túi đồ dưới chân ông. Lần đầu tiên trong sáu tháng, hai cái cà mèn đều sạch bong. Thò ra khỏi miệng túi là đôi dép nhựa màu hồng rất nhỏ.\n\n“Cháu nó được về rồi à bác?”\n\nÔng gật đầu. Đêm ấy xe chạy qua cầu vượt, qua bệnh viện, qua ba hàng me già. Ông cứ ngồi thẳng lưng, hai tay ôm lấy túi đồ, cười một mình suốt dọc đường.`,null,null,'Truyện ngắn')
 upgrade(db)
 db.exec('COMMIT')
 } catch(error){db.exec('ROLLBACK');throw error}
}

export function books(db,id) {
  return db.prepare(`SELECT s.id,s.title,s.author,m.genre,m.description,m.language,m.status,m.tags,
    m.original_title,m.original_author,m.created_at,m.updated_at,
    (i.cover_hash IS NOT NULL OR i.cover IS NOT NULL) hasCover,
    count(p.id) total,count(p.active_audio) audioCount,coalesce(sum(p.chars),0) chars,
    sum(CASE WHEN p.quality!='ok' THEN 1 ELSE 0 END) issues,
    coalesce(stats.${db.mysql?'read_count':'reads'},0) AS \`reads\`,coalesce(stats.listens,0) listens,
    (SELECT title FROM pages WHERE story=s.id AND published=1 ORDER BY seq DESC LIMIT 1) latest
    FROM stories s LEFT JOIN book_metadata m ON m.story=s.id
    LEFT JOIN story_imports i ON i.story=s.id LEFT JOIN book_stats stats ON stats.story=s.id
    LEFT JOIN pages p ON p.story=s.id AND p.published=1
    ${id===undefined?'':'WHERE s.id=?'} GROUP BY s.id ORDER BY s.id=2 DESC,s.id DESC`)
    .all(...(id===undefined?[]:[id]))
}

export function catalog(db) {
  if(db.mysql)return mysqlCatalog(db)
  const all=db.prepare('SELECT id,title,author FROM stories ORDER BY id').all()
  const byId=new Map(all.map(b=>[b.id,{...b,chapters:[]}]))
  for (const {story,...chapter} of db.prepare('SELECT story,id,title,seq,active_audio AS audio,kind FROM pages WHERE published=1 ORDER BY story,seq').iterate())
    byId.get(story).chapters.push(chapter)
  return [...byId.values()]
}

async function mysqlCatalog(db){
  const all=await db.prepare('SELECT id,title,author FROM stories ORDER BY id').all()
  const byId=new Map(all.map(b=>[b.id,{...b,chapters:[]}]))
  const rows=await db.prepare('SELECT story,id,title,seq,active_audio AS audio,kind FROM pages WHERE published=1 ORDER BY story,seq').all()
  for(const {story,...chapter} of rows)byId.get(story).chapters.push(chapter)
  return [...byId.values()]
}
