const $=s=>document.querySelector(s)
const view=$('#view'), modal=$('#modal'), dialog=$('dialog'), audio=$('audio'), search=$('input[type=search]')
const publicSite=document.documentElement.dataset.public==='true'
const base=document.documentElement.dataset.api, demo=base==='demo'
const esc=s=>String(s??'').replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;').replaceAll('"','&quot;').replaceAll("'","&#39;")
const norm=s=>s.normalize('NFD').replace(/\p{M}/gu,'').toLowerCase().replaceAll('đ','d')
const descriptions={
 1:'Một tiếng chuông dưới đáy sông, một chiếc chìa khóa cũ và người cha mất tích từ mười năm trước.',
 2:'Từ một thị trấn làm gốm nhỏ bé, thiếu niên Trần Bình An bước vào thế giới rộng lớn của kiếm khách và tiên nhân.',
 3:'Bức thư đầu tiên bà ngoại gửi cho tôi là một chiếc phong bì rỗng.',
 4:'Sáu tháng qua, đêm nào người khách ấy cũng ngủ quên trên chuyến xe cuối.'
}
let books=[],me={items:[]},filter='Tất cả',playing,timeout,renderId=0,connected=false
const item=id=>me.items.find(i=>i.story===id)
const book=id=>books.find(b=>b.id===Number(id))
const href=(b,c)=>'#read/'+b.id+'/'+c.id
const last=b=>b.chapters.find(c=>c.id===item(b.id)?.page)||b.chapters[0]
function notify(message){
 clearTimeout(timeout)
 $('#notice').textContent=message
 timeout=setTimeout(()=>$('#notice').textContent='',3400)
}
async function api(path,data){
 const token=!publicSite&&sessionStorage.getItem('session')
 const response=await fetch(base+'/api/'+path,{
   method:data?'POST':'GET',body:data?JSON.stringify(data):undefined,
   headers:{...(data?{'Content-Type':'application/json'}:{}),...(token?{Authorization:'Bearer '+token}:{})},
   cache:'no-store',signal:AbortSignal.timeout(12000)
 })
 if(!response.ok){
   const err=await response.json().catch(()=>({}))
   throw Error(err.error||'Không thể hoàn tất yêu cầu. Hãy thử lại.')
 }
 return response.json()
}
function status(ok){
 connected=ok
 $('#status').className=ok?(demo?'':'ok'):'bad'
 $('#status').textContent=!ok?'Mất kết nối API':demo?'Nghe thử · Dữ liệu mẫu':'Đã kết nối API'
 $('#retry').hidden=ok
}
async function load(){
 try{
   if(demo){
     books=await fetch('/stories.json').then(r=>r.json())
     for(const b of books)for(const c of b.chapters){c.seq=c.id;c.audio=c.id}
   }else{
     books=await api('stories')
     for(const b of books){
       if(!Number.isSafeInteger(b.id)||typeof b.title!=='string'||typeof b.author!=='string')throw Error()
       for(const c of b.chapters){
         if(!/^[a-z0-9]+$/.test(c.id)||!Number.isSafeInteger(c.seq))throw Error()
       }
     }
     me=publicSite?{disabled:true,items:[]}:await api('me')
     if(me.disabled)me.items=JSON.parse(localStorage.getItem('guestShelf')||'[]')
   }
   if(!books.length)throw Error()
   status(true)
   draw()
 }catch{
   status(false)
   if(!books.length)view.textContent='Không tải được thư viện. Vui lòng thử lại.'
 }
}
$('#retry').onclick=load
if(!demo){
 setInterval(async()=>{
   if(document.hidden)return
   if(!connected)return load()
   try{status((await fetch(base+'/api/health',{signal:AbortSignal.timeout(8000)})).ok)}catch{status(false)}
 },60000)
 window.addEventListener('online',load)
 window.addEventListener('offline',()=>status(false))
}
function popup(html){
 modal.innerHTML=html
 if(!dialog.open) dialog.showModal()
}
$('#dismiss').onclick=()=>dialog.close()
$('#vip').onclick=()=>popup('<h2>Bến Kể VIP</h2><p>Gói nghe truyện dài đang được chuẩn bị. Chưa mở bán.</p><p>Hiện bạn có thể nghe miễn phí hai chương “Tiếng chuông dưới lòng sông”.</p><button data-play="1" class="primary">▶ Nghe thử</button>')
function auth(register=false){
 if((publicSite&&!demo)||me.disabled)return popup('<h2>Tủ truyện trên thiết bị</h2><p>Bản công khai chưa mở đăng nhập. Tủ truyện và tiến độ được lưu trong trình duyệt này.</p><a class="btn primary" href="#shelf" id="guestShelf">Xem tủ truyện</a>')
 if(demo)return popup('<h2>Bản nghe thử</h2><p>Đăng nhập cần kết nối với máy chủ Bến Kể.</p>')
 if(me.email){
   popup('<h2>Tài khoản</h2><p>'+esc(me.email)+'</p><p>'+me.items.filter(x=>x.saved).length+' truyện trong tủ</p><button id="logout">Đăng xuất</button>')
   $('#logout').onclick=async()=>{
     try{await api('logout',{})}catch{notify('Không thể thu hồi phiên trên máy chủ.')}
     sessionStorage.removeItem('session')
     me={clientId:me.clientId,items:[]}
     stop()
     dialog.close()
     draw()
   }
   return
 }
 const label=register?'Tạo tài khoản':'Đăng nhập'
 popup(`<h2>${label}</h2><p class="muted">Lưu tủ truyện và tiếp tục từ chương đang đọc.</p>
 <div id="google"></div>
 <form><label>Email<input type="email" name="email" required autocomplete="email" placeholder="ban@example.com"></label>
 <label>Mật khẩu<input type="password" name="password" required minlength="10" maxlength="128" autocomplete="${register?'new-password':'current-password'}" placeholder="Ít nhất 10 ký tự"></label>
 <button class="primary">${label}</button></form><div id="err" role="alert"></div>
 <button id="toggle" class="link">${register?'Đã có tài khoản? Đăng nhập':'Chưa có tài khoản? Đăng ký'}</button>`)
 const google=$('#google')
 async function submit(path,data){
   const err=$('#err')
   try{
     const result=await api(path,data)
     sessionStorage.setItem('session',result.token)
     me=result
     dialog.close()
     draw()
     notify('Đăng nhập thành công')
   }catch(e){err.textContent=e.message}
 }
 $('form').onsubmit=e=>{
   e.preventDefault()
   submit(register?'register':'login',Object.fromEntries(new FormData(e.target)))
 }
 $('#toggle').onclick=()=>auth(!register)
 if(me.clientId){
   const init=()=>{
     if(!google.isConnected)return
     const gis=window.google.accounts.id
     gis.initialize({client_id:me.clientId,callback:({credential})=>submit('google',{credential})})
     gis.renderButton(google,{theme:'outline',size:'large',locale:'vi'})
   }
   if(window.google?.accounts)init()
   else{
     const script=document.createElement('script')
     script.src='https://accounts.google.com/gsi/client?hl=vi'
     script.onload=init
     script.onerror=()=>google.textContent='Không tải được đăng nhập Google.'
     document.head.append(script)
   }
 }else google.innerHTML='<button disabled style="width:100%">Google · Chưa cấu hình</button>'
}
$('#login').onclick=()=>auth()
async function update(data){
 if(me.disabled){
   const entry=item(data.story)||{story:data.story}
   me.items=[{...entry,...data},...me.items.filter(i=>i.story!==data.story)]
   localStorage.setItem('guestShelf',JSON.stringify(me.items))
   return
 }
 if(!me.email)return
 const email=me.email
 try{
   const result=await api('shelf',data)
   if(email===me.email)me.items=result.items
 }catch{notify('Chưa lưu được vào tủ truyện.')}
}
const saveButton=b=>`<button data-save="${b.id}">${item(b.id)?.saved?'✓ Đã lưu':'+ Tủ truyện'}</button>`
const card=b=>`<a class="card" href="#book/${b.id}"><div class="cover c${b.id}"><small>${b.chapters.some(c=>c.audio)?'▶ Audio':b.id===2?'中文  Nguyên tác':'Đọc chữ'} · ${b.chapters.length.toLocaleString('vi-VN')} chương</small></div><h3>${esc(b.title)}</h3><p>${esc(b.author)}${item(b.id)?.page?' · Ch. '+last(b).seq:''}</p></a>`
const grid=list=>list.length?'<div class="grid">'+list.map(card).join('')+'</div>':'<p class="panel muted">Chưa có truyện phù hợp. <a class="link" href="#home" data-all>Khám phá truyện</a></p>'
function home(){
 const b=book(2),q=norm(search.value.trim())
 const list=books.filter(x=>norm(x.title+' '+x.author+(x.id===2?' 剑来 tiên hiệp':'')).includes(q)&&
  (filter==='Tất cả'||(filter==='Có audio'?x.chapters.some(c=>c.audio):filter==='Tiên hiệp'?x.id===2:x.id!==2)))
 const recent=me.items.filter(x=>x.page&&book(x.story))
 view.innerHTML=(!q&&b?`<section class="hero"><div class="tag">✦  TRUYỆN NỔI BẬT</div>
 <h1>Kiếm Lai</h1><strong>Phong Hỏa Hí Chư Hầu</strong>　·　Tiên hiệp
 <p>${descriptions[2]}</p><div class="actions"><a class="btn primary" href="#book/2">Khám phá truyện　→</a>${saveButton(b)}</div></section>`:'')+
 (!q&&recent.length?`<div class="panel actions"><b>Đọc tiếp</b> ${recent.slice(0,3).map(x=>`<a class="link" href="${href(book(x.story),last(book(x.story)))}">${esc(book(x.story).title)} · Ch. ${last(book(x.story)).seq}</a>`).join('')}</div>`:'')+
 `<div class="split"><h2>${q?'Kết quả tìm kiếm':'Thư viện truyện'}</h2><div class="tabs">${['Tất cả','Có audio','Tiên hiệp','Truyện ngắn'].map(f=>`<button data-filter="${f}" class="${filter===f?'active':''}">${f}</button>`).join('')}</div></div>`+grid(list)
}
function shelf(){
 view.innerHTML='<h1>Tủ truyện</h1>'+(me.email||me.disabled?
 '<div class="split"><h2>Đã lưu</h2></div>'+grid(me.items.filter(i=>i.saved).map(i=>book(i.story)).filter(Boolean))+
 '<div class="split"><h2>Lịch sử đọc và nghe</h2></div>'+grid(me.items.filter(i=>i.page).map(i=>book(i.story)).filter(Boolean)):
 '<div class="panel"><p>Đăng nhập để lưu truyện và đồng bộ chương đang đọc.</p><button class="primary" data-auth>Đăng nhập</button></div>')
}
function detail(b){
 const c=last(b)
 view.innerHTML=`<a href="#home" class="link">← Khám phá</a>
 <section class="panel"><h1>${esc(b.title)}</h1><p class="muted">${esc(b.author)} · ${b.chapters.length.toLocaleString('vi-VN')} chương</p><p>${descriptions[b.id]||''}</p>
 ${b.id===2?'<p class="muted">Có nội dung mở đầu tiếng Việt. Mục lục dẫn đến bản tiếng Trung trên Zongheng, một số chương cần tài khoản hoặc trả phí.</p>':''}
 <div class="actions">${demo?'':`<a class="btn primary" href="${href(b,c)}">${item(b.id)?.page?'Đọc tiếp · Ch. '+c.seq:b.id===2&&c.kind==='Tóm tắt tiếng Việt'?'Đọc tóm tắt':'Đọc ngay'}</a>`}
 ${c.audio?`<button data-play="${b.id}">▶ Nghe truyện</button>`:''}${saveButton(b)}</div></section>
 <div class="panel"><div class="split" style="margin-top:0"><h2>Danh sách chương</h2>${b.chapters.length>30?'<input id="jump" placeholder="Tìm số hoặc tên chương">':''}</div><div id="rows"></div><div class="actions" id="pager"></div></div>`
 function rows(start=0){
   const q=norm($('#jump')?.value||'')
   const list=b.chapters.filter(x=>!q||String(x.seq)===q||norm(x.title).includes(q))
   $('#rows').innerHTML=list.slice(start,start+30).map(x=>`<div class="row">
   ${demo?esc(x.title):`<a href="${href(b,x)}">Chương ${x.seq} · ${esc(x.title)}</a>`}
   ${x.audio?`<button data-play="${b.id}" data-page="${x.id}">▶ Nghe</button>`:`<small>${esc(x.kind)}</small>`}</div>`).join('')||'Không tìm thấy chương.'
   $('#pager').replaceChildren()
   for(const offset of [start-30,start+30])if(offset>=0&&offset<list.length){
     const btn=document.createElement('button')
     btn.textContent=offset<start?'← Trang trước':'Trang sau →'
     btn.onclick=()=>{rows(offset);$('#jump').scrollIntoView()}
     $('#pager').append(btn)
   }
 }
 if($('#jump'))$('#jump').oninput=()=>rows()
 rows()
}
async function reader(b,id,version){
 const i=b.chapters.findIndex(c=>c.id===id)
 if(i<0)return detail(b)
 view.textContent='Đang mở chương…'
 const c=await api('pages/'+id)
 if(version!==renderId)return
 if(c.id!==id||!Number.isSafeInteger(c.seq)||(c.source&&!/^https:\/\/read\.zongheng\.com\/chapter\/672340\/\d+\.html$/.test(c.source)))throw Error()
 const link=(n,text)=>b.chapters[n]?`<a class="btn" href="${href(b,b.chapters[n])}">${text}</a>`:''
 view.innerHTML=`<a class="link" href="#book/${b.id}">← ${esc(b.title)} · Mục lục</a>
 <article><div class="actions"><button id="smaller">A−</button><button id="larger">A+</button><button id="theme">☾ Sáng / tối</button>${saveButton(b)}</div>
 <div class="split"><h2>Chương ${c.seq} · ${esc(c.title)}</h2>${c.audio?`<button data-play="${b.id}" data-page="${id}">▶ Nghe</button>`:''}</div>
 <strong>${esc(c.kind)}</strong><div id="body">${esc(c.body)}</div>
 ${c.source?`<p>Nguyên tác tiếng Trung · Zongheng</p><a class="btn primary" target="_blank" rel="noopener noreferrer" href="${esc(c.source)}">Đọc tại nguồn ↗</a>`:''}
 <div class="split">${link(i-1,'← Trước')}<a href="#book/${b.id}">Mục lục</a>${link(i+1,'Tiếp →')}</div></article>`
 let size=Number(localStorage.fontSize)||21
 function style(){localStorage.fontSize=size;$('#body').style.fontSize=size+'px';$('article').classList.toggle('night',localStorage.theme==='night')}
 $('#smaller').onclick=()=>{size=Math.max(15,size-2);style()}
 $('#larger').onclick=()=>{size=Math.min(35,size+2);style()}
 $('#theme').onclick=()=>{localStorage.theme=localStorage.theme==='night'?'day':'night';style()}
 style()
 update({story:b.id,page:id,seconds:item(b.id)?.page===id?item(b.id).seconds:0})
}
function draw(){
 const version=++renderId
 $('#login').textContent=me.disabled?'Khách':me.email?.split('@')[0]||'Đăng nhập'
 const [route,id,page]=location.hash.slice(1).split('/')
 $('#shelf').classList.toggle('active',route==='shelf')
 $('#home').classList.toggle('active',route!=='shelf')
 if(route==='shelf')shelf()
 else if(route==='book'&&book(id))detail(book(id))
 else if(route==='read'&&book(id)&&!demo)reader(book(id),page,version).catch(()=>{if(version===renderId)view.textContent='Không mở được chương. Hãy quay lại mục lục.'})
 else home()
}
function progress(){
 if(playing)update({...playing,seconds:Math.floor(audio.currentTime||0)})
}
function stop(){
 audio.pause()
 playing=null
 $('footer').classList.remove('show')
}
function play(b,c){
 dialog.close()
 playing={story:b.id,page:c.id}
 $('#track').textContent=b.title
 $('#sub').textContent='Chương '+c.seq+' · '+c.title
 $('footer').classList.add('show')
 const pos=item(b.id)?.page===c.id?item(b.id).seconds:0
 audio.src=demo?'/'+c.audio+'.wav':base+'/api/audio/'+c.audio
 audio.onloadedmetadata=()=>{if(pos&&pos<audio.duration-1)audio.currentTime=pos}
 audio.onended=()=>{
   const next=b.chapters[b.chapters.indexOf(c)+1]
   if(next?.audio)play(b,next)
   else progress()
 }
 audio.play().catch(()=>notify('Hãy nhấn phát để nghe.'))
}
audio.onplay=progress
audio.onpause=progress
setInterval(()=>{if(!audio.paused)progress()},10000)
$('#close').onclick=()=>{progress();stop()}
document.addEventListener('click',async e=>{
 const t=e.target.closest('button,a')
 if(!t)return
 const d=t.dataset
 if(t.id==='guestShelf')dialog.close()
 if(d.auth!==undefined)auth()
 if(d.all!==undefined){filter='Tất cả';search.value='';draw()}
 if(d.play){const b=book(d.play);play(b,b.chapters.find(c=>c.id===d.page)||last(b))}
 if(d.filter){filter=d.filter;home()}
 if(d.save){
   if(!me.email&&!me.disabled)return auth()
   const story=Number(d.save)
   await update({story,saved:!item(story)?.saved})
   t.textContent=item(story)?.saved?'✓ Đã lưu':'+ Tủ truyện'
 }
})
search.oninput=()=>{filter='Tất cả';if(location.hash!=='#home')location.hash='home';else draw()}
window.onhashchange=()=>{if(location.hash!=='#home')search.value='';draw();window.scrollTo(0,0)}
load()
