import test from 'node:test'
import assert from 'node:assert/strict'
import {setTimeout as sleep} from 'node:timers/promises'
import {mkdtempSync,rmSync} from 'node:fs'
import {tmpdir} from 'node:os'
import {createQueue} from '../backend/imports/queue.mjs'
import {listing,detail,bookLink,request} from '../backend/imports/txt80.mjs'
import {inspect} from '../backend/imports/quality.mjs'

const links='https://www.txt80.cc/qita/txt11.html'
const html='<h2>书</h2><dd>小说作者：作者</dd><div class="softsayxq"><div class="cont">介绍<br>书籍声明：广告</div></div><a href="/down/txt11.html">TXT</a>'
const page='<div class="slist"><h4><a href="'+links+'">书</a></h4></div><a href="/qita/txt99.html">推荐</a>'
process.env.LEGACY_CHAPTER_DIR='tests/fixtures/kiem-lai'

test('TXT80 restricts redirects, ignores recommendations and removes disclaimer',async()=>{
  assert.deepEqual(listing(page,'all').items,[bookLink(links)])
  assert.equal(detail(html).description,'介绍\n书籍')
  assert.throws(()=>bookLink('https://www.txt80.cc.example.org/qita/txt11.html'))
  await assert.rejects(request(links,'html',undefined,async()=>Response.redirect('http://127.0.0.1/')),/ngoài nguồn/)
  await assert.rejects(request(links,'html',undefined,async()=>new Response('no',{status:429})),e=>e.status===429)
  assert.match(inspect(['第一章','第三章'].map(title=>({title,body:'a'.repeat(100)})),200,200)[0],/thiếu 2/)
  assert.throws(()=>inspect([{title:'A',body:'编辑正在处理中'}],20,20))
})
async function wait(queue,state){
  for(let i=0;i<200;i++){
    const job=await queue.command('status')
    if(job.state===state&&!job.busy)return job
    await sleep(10)
  }
  assert.fail(JSON.stringify(await queue.command('status')))
}
test('durable category pause, resume, URL and content dedup, retry and disk guard',async t=>{
  const dir=mkdtempSync(tmpdir()+'/tt-import-')
  process.env.DATA_DIR=dir
  process.env.BACKUP_DIR=dir+'/backups'
  const {openLibrary}=await import('../backend/db.mjs?import')
  const db=openLibrary()
  t.after(()=>{db.close();rmSync(dir,{recursive:true,force:true})})
  let hits=0,fail=false
  const fake=async(url,kind)=>{
    hits++
    if(fail)throw Error('test')
    if(url.endsWith('/all/'))return page
    if(kind==='txt')return Buffer.from('第一章\n'+'内容'.repeat(100))
    if(url.includes('/down/'))return '<a href="https://d.txt80.la/book.txt">TXT</a>'
    return html
  }
  const converter=()=>({convert:s=>s})
  let q=await createQueue(db,converter,fake,()=>0)
  await q.command('start',{section:'all',page:1,pages:1,limit:1})
  assert.match((await wait(q,'paused')).stage,/Dung lượng/)
  q=await createQueue(db,converter,fake)
  await q.command('resume')
  await q.command('stop')
  assert.equal((await wait(q,'paused')).state,'paused')
  assert.equal(hits,0)
  await q.command('resume')
  assert.equal((await wait(q,'finished')).imported,1)
  assert.equal(hits,4)
  await q.command('start',{links})
  assert.equal((await wait(q,'finished')).skipped,1)
  assert.equal(hits,4)
  fail=true
  await q.command('start',{links:links.replace('11','12')})
  assert.equal((await wait(q,'finished')).failed,1)
  fail=false
  await q.command('retry')
  assert.equal((await wait(q,'finished')).skipped,1)
  assert.equal(db.prepare('SELECT COUNT(*) n FROM stories').get().n,5)
  assert.equal(db.prepare('SELECT original_description d FROM txt80_sources').get().d,'介绍\n书籍')
})

test('catalog translates public metadata, preserves source labels and marks saved IDs without loading books',async()=>{
  const {browseCatalog,sourceStatus}=await import('../backend/imports/catalog.mjs')
  const cards=page.replace('>书</a></h4>', '>《书》全本TXT小说下载</a></h4>'+
    '<div class="pic"><img src="https://img.txt80.cc/d/file/cover.jpg"></div>'+
    '<p class="xm">小说类别：其他 小说作者：作者</p>'+
    '<p class="l">发布时间：2026-12-20 | 小说状态：全集TXT电子书 | 小说大小：6 MB</p>')
  const db={prepare:sql=>({
    all:(...keys)=>{
      assert.match(sql,/^SELECT/)
      assert.deepEqual(keys,['txt11'])
      return [{source_id:'txt11',story:8,note:'Cần kiểm tra chương'}]
    }
  })}
  const converter=()=>({convert:s=>({'书':'quyển sách','作者':'Tác giả mẫu'}[s]||s)})
  const data=await browseCatalog(db,converter,{section:'all',page:1},async(section,p)=>{
    assert.equal(p,1)
    return listing(cards+'<div id="splitpage">总数60 / 共6页</div>',section,{metadata:true})
  })
  assert.equal(data.pages,6)
  assert.equal(data.total,60)
  assert.deepEqual(data.items[0],{
    key:'txt11',url:links,title:'Quyển Sách',originalTitle:'书',originalAuthor:'作者',author:'Tác giả mẫu',genre:'Khác',
    status:'Nguồn ghi: trọn bộ',originalStatus:'全集TXT电子书',
    fileSize:'6 MB',date:'2026-12-20',cover:'https://img.txt80.cc/d/file/cover.jpg',
    savedStory:8,needsReview:true
  })
  assert.equal(sourceStatus('连载中'),'Đang ra')
  assert.equal(sourceStatus('已完结'),'Hoàn thành')
  assert.throws(()=>listing('<p>not a catalog</p>','all',{metadata:true}),/Không thấy danh sách/)
  const invalidCover=listing(cards.replace('https://img.txt80.cc/d/file/cover.jpg','https://example.org/cover.jpg'),'all',{metadata:true})
  assert.equal(invalidCover.items[0].cover,'')
})
