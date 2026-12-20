import {json,saveShelf,getSession,sessionToken} from '/shared/api.js'
const get=id=>document.getElementById(id)
const api=document.documentElement.dataset.api
const publicBuild=document.documentElement.dataset.public==='true'
const base=api==='demo'?'':api
let token=publicBuild?null:sessionToken()
let signed=false, view='saved', items=[], books=[]
const format=new Intl.NumberFormat('vi-VN')
const node=(tag,value)=>{const el=document.createElement(tag);if(value!==undefined)el.textContent=value;return el}
function guest(){
 try{const x=JSON.parse(localStorage.getItem('guestShelf')||'[]');return Array.isArray(x)?x:[]}catch{return []}
}
function render(){
 const saved=items.filter(x=>x.saved)
 const recent=items.filter(x=>x.page||x.seq)
 for(const [key,list] of [['saved',saved],['recent',recent]]){
   get(key+'Count').textContent=list.length?'('+format.format(list.length)+')':''
   get(key+'Tab').setAttribute('aria-pressed',String(key===view))
 }
 const fragment=document.createDocumentFragment()
 for(const x of view==='saved'?saved:recent){
  const b=books.find(book=>book.id===x.story)
  if(!b)continue
  const href='/truyen/'+b.id
  const card=node('article');card.className='shelf-row'
  const cover=node('a');cover.className='shelf-cover';cover.href=href;cover.setAttribute('aria-label',b.title)
  cover.append(node('span',Array.from(b.title)[0]||'T'))
  if(b.hasCover||b.id===2){const img=node('img');img.alt='';img.loading='lazy';img.src=b.hasCover?base+'/api/books/'+b.id+'/cover':'/kiem.png';img.addEventListener('error',()=>img.remove());cover.append(img)}
  const text=node('div');text.className='shelf-item-text'
  const title=node('strong',b.title), meta=node('small',b.author+(Number.isInteger(b.total)?' · '+format.format(b.total)+' chương':''))
  const seq=x.seq
  const next=node('a',seq?'Đọc tiếp · Chương '+format.format(seq):'Xem truyện')
  next.href=seq?href+'/chuong/'+seq+(x.paragraph?'?p='+x.paragraph:''):href
  text.append(title,meta,next)
  card.append(cover,text)
  if(view==='saved'){
   const remove=node('button','Bỏ lưu');remove.type='button';remove.setAttribute('aria-label','Bỏ lưu '+b.title)
   remove.onclick=()=>unsave(x,remove)
   card.append(remove)
  }
  fragment.append(card)
 }
 get('shelfEmpty').hidden=fragment.childElementCount>0
 get('emptyTitle').textContent=view==='saved'?'Chưa có truyện đã lưu':'Chưa có chương đọc gần đây'
 get('emptyText').textContent=view==='saved'?'Khi đọc gặp truyện hay, bấm Lưu truyện để tìm lại ở đây.':'Khi có tiến độ đọc, bạn có thể mở lại chương từ đây.'
 get('shelfRows').replaceChildren(fragment)
}
async function unsave(entry,button){
 button.disabled=true
 try{
  if(signed){
   const me=await saveShelf({story:entry.story,saved:false},token)
   items=me.items
  }else{
   items=items.map(x=>x.story===entry.story?{...x,saved:false}:x)
   localStorage.setItem('guestShelf',JSON.stringify(items))
  }
  get('shelfStatus').textContent='Đã bỏ lưu truyện.'
  render()
 }catch{get('shelfStatus').textContent='Chưa bỏ lưu được. Bạn thử lại nhé.';button.disabled=false}
}
for(const key of ['saved','recent'])get(key+'Tab').onclick=()=>{view=key;render()}
async function init(){
 items=guest()
 try{
  if(token){
   const me=await getSession()
   if(me.email){signed=true;items=me.items||[]}
  }
  if(api==='demo')books=await json('/stories.json')
  else books=await json(base+'/api/books')

  if(!signed&&!publicBuild){
   const link=node('a','Đăng nhập');link.href='/dang-nhap?next=%2Ftu-truyen'
   get('shelfHint').replaceChildren('Tủ truyện đang lưu trên trình duyệt này. ',link,' để mở tủ tài khoản.')
  }
  get('shelfStatus').textContent=''
  render()
 }catch{get('shelfStatus').textContent='Chưa tải được tủ truyện. Hãy thử tải lại trang.'}
}
init()
