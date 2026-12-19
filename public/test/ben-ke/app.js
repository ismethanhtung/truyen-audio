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
$('#register').onclick=()=>auth(true)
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
const saveButton=(b,label)=>`<button data-save="${b.id}" data-add-label="${label||'+ Tủ truyện'}"><span class="save-label">${item(b.id)?.saved?'✓ Đã lưu':label||'+ Tủ truyện'}</span></button>`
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
const coverClass=b=>'c'+(b.id>=1&&b.id<=4?b.id:3)
const bookStatus=b=>b.chapters.length>=100?'Đang ra':'Hoàn thành'
function bookTags(b){
 const tags=[]
 if(b.id===2)tags.push('Tiên hiệp')
 if(b.chapters.some(c=>c.audio))tags.push('Có audio')
 for(const k of new Set(b.chapters.map(c=>c.kind).filter(Boolean)))if(!tags.includes(k))tags.push(k)
 return tags.slice(0,5)
}
function detail(b){
 const c=last(b),latest=b.chapters[b.chapters.length-1]
 const intro=descriptions[b.id]
 view.innerHTML=`<div class="book-top"><div class="wrap crumb"><a href="#home">Trang chủ</a> / ${esc(b.title)}</div>
 <section class="wrap book-hero">
  <div class="book-cover ${coverClass(b)}">${b.id>2?`<div class="cover-title">${esc(b.title)}</div>`:''}</div>
  <div class="book-info">
   <h1>${esc(b.title)}</h1>
   <div class="book-tags"><span class="status-tag">${bookStatus(b)}</span>${bookTags(b).map(t=>`<span>${esc(t)}</span>`).join('')}</div>
   <div class="book-meta"><b>${b.chapters.length.toLocaleString('vi-VN')}</b> <small>chương</small></div>
   ${latest?`<div class="book-latest">Cập nhật gần nhất: ${demo?`Chương ${latest.seq} · ${esc(latest.title)}`:`<a href="${href(b,latest)}">Chương ${latest.seq} · ${esc(latest.title)}</a>`}</div>`:''}
   <div class="book-actions">
    ${demo?(c.audio?`<button class="btn-read" data-play="${b.id}">▶ Nghe ngay</button>`:''):`<a class="btn btn-read" href="${href(b,c)}">${item(b.id)?.page?'Đọc tiếp · Ch. '+c.seq:'Đọc ngay'}</a>`}
    ${!demo&&c.audio?`<button class="btn-soft" data-play="${b.id}">▶ Nghe truyện</button>`:''}
    ${saveButton(b,'Thêm vào tủ')}
    <button class="btn-square" id="shareBook" aria-label="Chia sẻ truyện" title="Chia sẻ"><svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="6" cy="12" r="2.5"/><circle cx="17" cy="5" r="2.5"/><circle cx="17" cy="19" r="2.5"/><path d="m8.2 10.8 6.6-4.6M8.2 13.2l6.6 4.6"/></svg></button>
   </div>
  </div>
  <aside class="book-author">
   <div class="author-ava">${esc((b.author||'B').trim().charAt(0).toUpperCase())}</div>
   <div class="author-name"><span class="author-badge">Tác giả</span>${esc(b.author)}</div>
  </aside>
 </section></div>
 <div class="wrap"><section class="book-card">
  <h2>Giới thiệu truyện</h2>
  <div class="book-intro">${intro?`<p>${esc(intro)}</p>`:'<p class="book-note">Truyện chưa có phần giới thiệu.</p>'}
  ${b.id===2?'<p class="book-note">Có nội dung mở đầu tiếng Việt. Mục lục dẫn đến bản tiếng Trung trên Zongheng, một số chương cần tài khoản hoặc trả phí.</p>':''}</div>
  <div class="toc-head"><h2>Mục lục · ${b.chapters.length.toLocaleString('vi-VN')} chương</h2>${b.chapters.length>30?'<input id="jump" placeholder="Tìm số hoặc tên chương" aria-label="Tìm chương">':''}</div>
  <div class="chapter-grid" id="rows"></div>
 </section></div>
 <div class="float-tools">
  <button data-soon><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="7" y="2.5" width="10" height="19" rx="2.5"/><path d="M11 18.5h2"/></svg>Ứng dụng</button>
  <button id="helpBtn"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M9.5 9.3A2.6 2.6 0 1 1 12 12.6V14"/><circle cx="12" cy="17.2" r=".6" fill="currentColor"/></svg>Trợ giúp</button>
  <button data-soon><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z"/></svg>Trợ lý tác giả</button>
 </div>
 <div class="site-footer"><div class="wrap">
  <div><a class="logo" href="#home"><b><i></i><i></i><i></i><i></i><i></i></b>Bến Kể</a>
  <p><a href="#" data-soon>Điều khoản</a> · <a href="#" data-soon>Chính sách bảo mật</a></p>
  <p>Copyright © Bến Kể. Đọc và nghe truyện.</p></div>
  <div class="foot-mid">Liên hệ, báo cáo nội dung và hợp tác bản quyền:<br>thông tin sẽ được cập nhật tại đây.</div>
  <div class="foot-qr"><div><div class="qr-box"></div>Ứng dụng</div><div><div class="qr-box"></div>Cộng đồng</div></div>
 </div></div>`
 view.querySelector('[data-save]').className='btn-soft'
 $('#shareBook').onclick=async()=>{
   try{await navigator.clipboard.writeText(location.href);notify('Đã sao chép liên kết truyện.')}
   catch{notify('Liên kết truyện: '+location.href)}
 }
 $('#helpBtn').onclick=()=>popup('<h2>Trợ giúp</h2><p>Chọn chương trong mục lục để đọc, hoặc bấm Nghe truyện nếu truyện có audio. Tủ truyện và chương đang đọc được lưu tự động.</p>')
 function rows(){
   const q=norm($('#jump')?.value||'')
   const list=b.chapters.filter(x=>!q||String(x.seq)===q||norm(x.title).includes(q))
   $('#rows').innerHTML=list.map(x=>`<div class="chapter-cell">
   ${demo?`<span>Chương ${x.seq}: ${esc(x.title)}</span>`:`<a href="${href(b,x)}" title="Chương ${x.seq}: ${esc(x.title)}">Chương ${x.seq}: ${esc(x.title)}</a>`}
   ${x.audio?`<button class="play-mini" data-play="${b.id}" data-page="${x.id}" aria-label="Nghe chương ${x.seq}">▶</button>`:x.kind?`<span class="kind">${esc(x.kind)}</span>`:''}</div>`).join('')||'<p class="muted">Không tìm thấy chương.</p>'
 }
 if($('#jump'))$('#jump').oninput=rows
 rows()
}
let keyHandler=null
async function reader(b,id,version){
 const i=b.chapters.findIndex(c=>c.id===id)
 if(i<0)return detail(b)
 view.innerHTML='<div class="reader-col"><div class="reader-body"><p class="reader-empty">Đang mở chương…</p></div></div>'
 const c=await api('pages/'+id)
 if(version!==renderId)return
 if(c.id!==id||!Number.isSafeInteger(c.seq)||(c.source&&!/^https:\/\/read\.zongheng\.com\/chapter\/672340\/\d+\.html$/.test(c.source)))throw Error()
 const body=(c.body||'').trim()
 const words=body?(/[一-鿿]/.test(body)&&!/\s/.test(body)?body.replace(/\s/g,'').length:body.split(/\s+/).filter(Boolean).length):0
 const paras=body?body.split(/\n+/).map(p=>p.trim()).filter(Boolean):[]
 const prev=b.chapters[i-1],next=b.chapters[i+1]
 const accountLabel=me.disabled?'Khách':me.email?me.email.split('@')[0]:'Đăng nhập'
 view.innerHTML=`<div class="reader-col">
  <div class="reader-head">
   <a class="reader-back" href="#book/${b.id}"><svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="m14.5 5-7 7 7 7"/></svg><span>${esc(b.title)}</span></a>
   <button class="reader-account" data-auth>${esc(accountLabel)}</button>
  </div>
  <div class="reader-body">
   <h1>Chương ${c.seq} · ${esc(c.title)}</h1>
   <div class="reader-meta">${c.kind?`<span>${esc(c.kind)}</span>`:''}${words?`<span>Số chữ chương: ${words.toLocaleString('vi-VN')}</span>`:''}</div>
   ${paras.length?`<div class="chapter-text" id="chapterText">${paras.map(p=>`<p>${esc(p)}</p>`).join('')}</div>`
     :`<p class="reader-empty">Chương này chưa có nội dung chữ trên Bến Kể.${c.source?' Bạn có thể đọc nguyên tác tại nguồn bên dưới.':''}</p>`}
   ${c.source?`<div class="reader-source"><p class="muted">Nguyên tác tiếng Trung · Zongheng</p><a class="btn btn-read" target="_blank" rel="noopener noreferrer" href="${esc(c.source)}">Đọc tại nguồn ↗</a></div>`:''}
   <div class="reader-nav">
    ${prev?`<a class="btn btn-prev" href="${href(b,prev)}">Chương trước</a>`:''}
    ${next?`<a class="btn btn-next" href="${href(b,next)}">Chương sau</a>`:`<a class="btn btn-next" href="#book/${b.id}">Về trang truyện</a>`}
   </div>
  </div>
 </div>
 <div class="reader-tools" id="readerTools">
  <button class="tool-btn" data-save="${b.id}" data-add-label="Thêm tủ"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 5v14M5 12h14"/></svg><span class="save-label">${item(b.id)?.saved?'✓ Đã lưu':'Thêm tủ'}</span></button>
  <button class="tool-btn" id="tocBtn"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M8 6h13M8 12h13M8 18h13"/><circle cx="4" cy="6" r="1" fill="currentColor"/><circle cx="4" cy="12" r="1" fill="currentColor"/><circle cx="4" cy="18" r="1" fill="currentColor"/></svg>Mục lục</button>
  <button class="tool-btn" id="themeBtn"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M20 13.5A8.5 8.5 0 1 1 10.5 4a7 7 0 0 0 9.5 9.5Z"/></svg><span id="themeLabel">Đêm</span></button>
  <button class="tool-btn" id="fontBtn"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M4 19 10 5l6 14M6.2 14h7.6M18.5 19l2.5-6 2.5 6"/></svg>Cỡ chữ
   <span class="font-panel" id="fontPanel" hidden><span class="a-small">A</span><input type="range" id="fontRange" min="14" max="24" step="1" aria-label="Cỡ chữ"><span class="a-large">A</span></span>
  </button>
  <button class="tool-btn" id="listenBtn" ${c.audio?'':'disabled title="Chương này chưa có audio"'}><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M4 10v4h3l5 4.5v-13L7 10H4Z"/><path d="M15.5 9.5a4 4 0 0 1 0 5M18 7a7.5 7.5 0 0 1 0 10"/></svg>Nghe</button>
 </div>
 <div id="drawerRoot"></div>`
 // Cỡ chữ + chế độ đêm (giữ khóa localStorage cũ)
 let size=Math.min(24,Math.max(14,Number(localStorage.fontSize)||16))
 const textEl=$('#chapterText'),range=$('#fontRange')
 function applyStyle(){
   localStorage.fontSize=size
   if(textEl)textEl.style.fontSize=size+'px'
   range.value=size
   const night=localStorage.theme==='night'
   document.body.classList.toggle('reader-night',night)
   $('#themeLabel').textContent=night?'Ngày':'Đêm'
 }
 range.oninput=()=>{size=Number(range.value);applyStyle()}
 range.onclick=e=>e.stopPropagation()
 $('#fontBtn').onclick=e=>{if(e.target!==range)$('#fontPanel').hidden=!$('#fontPanel').hidden}
 $('#themeBtn').onclick=()=>{localStorage.theme=localStorage.theme==='night'?'day':'night';applyStyle()}
 applyStyle()
 if(c.audio)$('#listenBtn').onclick=()=>play(b,b.chapters[i])
 // Thanh công cụ tự mờ khi không tương tác
 const tools=$('#readerTools')
 let dimTimer
 const wake=()=>{tools.classList.remove('dim');clearTimeout(dimTimer);dimTimer=setTimeout(()=>tools.classList.add('dim'),2600)}
 wake()
 view.onmousemove=wake
 view.ontouchstart=wake
 // Drawer mục lục
 let reversed=false
 function openDrawer(){
   const root=$('#drawerRoot')
   const list=reversed?[...b.chapters].reverse():b.chapters
   root.innerHTML=`<div class="drawer-mask" id="drawerMask"></div>
   <aside class="drawer" aria-label="Mục lục">
    <div class="drawer-head"><div class="drawer-cover ${coverClass(b)}"></div>
     <div><h3>${esc(b.title)}</h3><p>${bookStatus(b)} · ${esc(b.author)}</p></div></div>
    <div class="drawer-bar"><b>Mục lục · ${b.chapters.length.toLocaleString('vi-VN')} chương</b><button id="reverseBtn">⇅ Đảo thứ tự</button></div>
    <div class="drawer-list" id="drawerList">${list.map(x=>`<a href="${href(b,x)}" class="${x.id===id?'current':''}">${x.id===id?'<span class="target">◎</span>':''}<span>Chương ${x.seq}: ${esc(x.title)}</span></a>`).join('')}</div>
   </aside>`
   $('#drawerMask').onclick=closeDrawer
   $('#reverseBtn').onclick=()=>{reversed=!reversed;openDrawer()}
   root.querySelector('.current')?.scrollIntoView({block:'center'})
 }
 function closeDrawer(){$('#drawerRoot').innerHTML=''}
 $('#tocBtn').onclick=openDrawer
 // Phím mũi tên chuyển chương
 keyHandler=e=>{
   if(e.target.matches('input,textarea')||dialog.open)return
   if(e.key==='ArrowLeft'&&prev)location.hash=href(b,prev).slice(1)
   if(e.key==='ArrowRight'&&next)location.hash=href(b,next).slice(1)
   if(e.key==='Escape')closeDrawer()
 }
 document.addEventListener('keydown',keyHandler)
 update({story:b.id,page:id,seconds:item(b.id)?.page===id?item(b.id).seconds:0})
}
function draw(){
 const version=++renderId
 if(keyHandler){document.removeEventListener('keydown',keyHandler);keyHandler=null}
 view.onmousemove=view.ontouchstart=null
 $('#login').textContent=me.disabled?'Khách':me.email?.split('@')[0]||'Đăng nhập'
 $('#register').hidden=!!(me.disabled||me.email)
 const [route,id,page]=location.hash.slice(1).split('/')
 document.body.className=route==='book'&&book(id)?'book-page':route==='read'&&book(id)&&!demo?'reader-page':''
 if(route!=='read')document.body.classList.remove('reader-night')
 $('#shelf').classList.toggle('active',route==='shelf')
 $('#home').classList.toggle('active',route==='home'||route==='')
 if(route==='shelf')shelf()
 else if(route==='book'&&book(id))detail(book(id))
 else if(route==='read'&&book(id)&&!demo)reader(book(id),page,version).catch(()=>{if(version===renderId)view.innerHTML='<div class="reader-col"><div class="reader-body"><p class="reader-empty">Không mở được chương. <a class="link" href="#book/'+id+'">Quay lại mục lục</a>.</p></div></div>'})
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
 if(d.soon!==undefined){e.preventDefault();notify('Mục này sắp ra mắt.')}
 if(d.auth!==undefined)auth()
 if(d.all!==undefined){filter='Tất cả';search.value='';draw()}
 if(d.play){const b=book(d.play);play(b,b.chapters.find(c=>c.id===d.page)||last(b))}
 if(d.filter){filter=d.filter;home()}
 if(d.save){
   if(!me.email&&!me.disabled)return auth()
   const story=Number(d.save)
   await update({story,saved:!item(story)?.saved})
   const label=t.querySelector('.save-label')
   if(label)label.textContent=item(story)?.saved?'✓ Đã lưu':t.dataset.addLabel||'+ Tủ truyện'
 }
})
search.oninput=()=>{filter='Tất cả';if(location.hash!=='#home')location.hash='home';else draw()}
window.onhashchange=()=>{if(location.hash!=='#home')search.value='';draw();window.scrollTo(0,0)}
load()
