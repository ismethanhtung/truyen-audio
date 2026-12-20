import test from 'node:test'
import assert from 'node:assert/strict'
import {request,synopsis} from '../backend/imports/txt80.mjs'
import {readLocalSourceBook} from '../backend/library-preview.mjs'

test('catalog synopsis excludes chapter excerpt, navigation and copyright notice',()=>{
  const wrap=text=>`<h2>测试</h2><dd>小说作者：作者</dd><div class="softsayxq"><div class="cont">${text}</div></div><a href="/down/txt9.html">Download</a>`
  assert.deepEqual(synopsis(wrap('开头<br>第二行<br>第1章 第一章<br>不要保留')),{title:'测试',author:'作者',description:'开头\n第二行'})
  assert.equal(synopsis(wrap('介绍<br>声明：版权')).description,'介绍')
  assert.equal(synopsis(wrap('')).description,'')
  assert.throws(()=>synopsis('<h2>Access Denied</h2>'))
})

test('a metadata redirect is checked before requesting a download page',async()=>{
  let fetched=0
  const check=url=>assert.equal(url.pathname,'/wuxia/txt42.html')
  await assert.rejects(request('https://www.txt80.cc/wuxia/txt42.html','html',undefined,async()=>{
    fetched++
    return new Response(null,{status:302,headers:{Location:'/down/txt42.html'}})
  },check))
  assert.equal(fetched,1)
})

test('metadata-only detail shows synopsis without any readable chapters',async()=>{
  const db={prepare(sql){return {async get(key){
    assert.equal(key,'txt42')
    if(sql.includes('txt80_sources'))return undefined
    if(sql.includes('studio_source_synopses'))return {state:'saved',description:'Giới thiệu bản mẫu'}
    return {title:'Truyện mẫu',author:'Tác giả',section:'wuxia'}
  }}}}
  const book=await readLocalSourceBook(db,'txt42')
  assert.equal(book.description,'Giới thiệu bản mẫu')
  assert.deepEqual(book.chapters,[])
})

test('public catalog is paginated and returns only a brief source excerpt',async t=>{
  const {serve}=await import('../backend/main.mjs')
  const db={mysql:true,prepare(sql){return {
    async get(){
      if(sql.includes('studio_source_synopses'))return {state:'saved',description:'Một '.repeat(25)+'không xuất hiện'}
      if(sql.includes('COUNT(*) n FROM library'))return {n:32000}
      if(sql.includes('FROM txt80_sources'))return undefined
      if(sql.includes('FROM studio_source_catalog'))return {title:'Tên truyện',author:'Tác giả',section:'wuxia',status:'Hoàn thành',source_url:'https://www.txt80.cc/wuxia/txt42.html'}
      throw Error('unhandled query')
    },
    async all(...args){
      if(sql.includes('SELECT DISTINCT genre'))return [{genre:'Võ hiệp, tiên hiệp'}]
      assert.deepEqual(args.slice(-2),[18,18])
      return [{id:null,source_key:'txt42',title:'Tên truyện',remote_cover:''}]
    }
  }}}
  const server=serve(db)
  await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve))
  t.after(()=>server.close())
  const url='http://127.0.0.1:'+server.address().port
  const result=await (await fetch(url+'/api/library?page=2')).json()
  assert.equal(result.total,32000)
  assert.equal(result.items[0].id,'txt42')
  assert.equal(result.page,2)
  const detail=await (await fetch(url+'/api/library/txt42')).json()
  assert.equal(detail.title,'Tên truyện')
  assert.deepEqual(detail.chapters,[])
  assert.equal(detail.descriptionState,'saved')
  assert.equal(detail.description,'Một '.repeat(25).trim()+'…')
  assert.equal(detail.sourceUrl,'https://www.txt80.cc/wuxia/txt42.html')
  assert.equal((await fetch(url+'/api/library',{method:'POST'})).status,405)
  assert.equal((await fetch(url+'/_local/library-preview')).status,404)
})
