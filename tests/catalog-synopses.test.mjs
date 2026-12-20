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
    if(sql.includes('studio_source_synopses'))return {description:'Giới thiệu bản mẫu'}
    return {title:'Truyện mẫu',author:'Tác giả',section:'wuxia'}
  }}}}
  const book=await readLocalSourceBook(db,'txt42')
  assert.equal(book.description,'Giới thiệu bản mẫu')
  assert.deepEqual(book.chapters,[])
})
