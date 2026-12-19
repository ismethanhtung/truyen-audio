import {renderHome} from './home.js'
const $=s=>document.querySelector(s)
const view=$('#view'), modal=$('#modal'), dialog=$('dialog'), audio=$('audio'), search=$('input[type=search]')
const publicSite=document.documentElement.dataset.public==='true'
const base=document.documentElement.dataset.api, demo=base==='demo'
const previewMode=new URLSearchParams(location.search).get('preview')==='library'
const previewSpecs=[["Nhặt Trăng Trên Đỉnh Vân Sơn","Tạ Vân","Tiên hiệp","Người giữ núi","Tấm gương treo trên đỉnh Vân Sơn chỉ phản chiếu những điều chưa xảy ra. Đêm nay, nó hiện lên một vầng trăng vỡ.","jade","peak"],["Khách Sạn Không Có Tầng Mười Ba","Mộc Châu","Kỳ bí","Chìa khóa số 13","Lễ tân dặn tôi chỉ có mười hai tầng. Khi thang máy dừng, chiếc chìa khóa trong túi đột nhiên ấm lên.","wine","hotel"],["Bản Đồ Những Ngày Mưa","Hạ Miên","Đời thường","Những con đường biến mất","Ngày tôi quay về, tiệm sách cũ đã đóng cửa. Trên cánh cửa còn dán một bản đồ vẽ bằng thứ mực chỉ hiện trong mưa.","ink","map"],["Hẹn Nhau Nơi Gió Tắt","An Nhiên","Tình cảm","Bức thư chưa gửi","Gió làm cánh thiệp tuột khỏi tay Linh. Người cúi xuống nhặt nó là người cô đã tìm suốt ba mùa hè.","rose","bloom"],["Thư Viện Sau Nửa Đêm","Lam Phố","Kỳ bí","Đèn sáng cuối hành lang","Đúng mười hai giờ, chiếc đèn cuối hành lang bật sáng. Trên chiếc bàn vốn để trống có một cuốn sách đang tự lật trang.","navy","arch"],["Kẻ Vẽ Mùa Đông","Yên Sương","Kỳ ảo","Một nét cọ màu trắng","Người thợ vẽ đặt một nét cọ lên phố. Tuyết lập tức phủ kín ô cửa, dù cây phượng ngoài sân vẫn đang nở đỏ.","ice","ridge"],["Quán Trà Dưới Tán Mây","Diệp Thảo","Đời thường","Chén trà đầu ngày","Bà chủ quán pha hai chén trà, đặt một chén cạnh cửa sổ. Bà bảo ngày nào mây xuống thấp, sẽ có người đến uống cùng.","sage","bowl"],["Kinh Thành Trên Lưng Cá","Cửu Hà","Kỳ ảo","Khi mái nhà biết bơi","Đứa trẻ nhìn thấy con phố nhấc khỏi mặt đất. Bên dưới nó, một vây cá khổng lồ khẽ rẽ nước.","blue","fish"],["Mùa Hoa Nở Ngược","Tịnh Vi","Tình cảm","Khu vườn tháng chín","Khi Minh quay lại, cây hoa sứ đã ra nụ trên nhánh từng bị bão bẻ gãy. Dưới gốc cây có một phong thư.","lilac","bloom"],["Người Lái Đò Chở Giấc Mơ","Hàn Dương","Kỳ ảo","Bến sông không có tên","Thuyền của ông chỉ rời bến khi trăng xuống. Khách không phải trả tiền, nhưng phải để lại một giấc mơ.","teal","boat"],["Tiệm Sửa Đồng Hồ Ngày Mai","Bạch Vũ","Kỳ bí","Kim giây quay ngược","Người thợ nghe tiếng gõ cửa lúc trời chưa sáng. Vị khách đưa cho ông một chiếc đồng hồ đang chạy lùi.","ochre","clock"],["Lời Thì Thầm Trên Đèo Cũ","Vũ Mộc","Kỳ bí","Ngọn đèn dưới chân đèo","Đêm ấy đèo không có sương. Vậy mà cứ sau một khúc cua, chiếc đèn vàng lại đứng chờ ở đúng khoảng cách cũ.","moss","ridge"],["Đi Qua Một Mùa Vắng","Thanh Lộ","Truyện ngắn","Chìa khóa dưới chậu hoa","Tôi tìm thấy chìa khóa dưới chậu hoa như mọi khi. Lần này, người giấu nó đã dọn đi từ lâu.","plum","window"],["Bên Kia Đồng Muối","Ngân Thủy","Truyện ngắn","Bóng người ở cuối ruộng","Chiều, muối trắng đến lóa mắt. Dì tôi kéo nón xuống và chỉ về phía có một người đang xách túi đi bộ về làng.","sand","dune"]]
const mockBooks=()=>previewSpecs.map(([title,author,genre,chapter,description,palette,shape],i)=>({
 id:101+i,title,author,genre,description,palette,shape,mock:true,
 chapters:[{id:'sample'+(101+i),title:chapter,seq:1,kind:'Đoạn đọc mẫu',body:description}]
}))
const previewPalettes={
 jade:['#102823','#276654','#edd6a0'],wine:['#260e1c','#74242e','#ffcba1'],ink:['#101b33','#375570','#d8e4eb'],
 rose:['#3f1837','#9e4a60','#ffe0a6'],navy:['#101a36','#46588b','#c6a9f4'],ice:['#17243a','#6e8ca6','#f1e5d2'],
 sage:['#222d22','#52745e','#e4daad'],blue:['#111f3e','#335da0','#f5d599'],lilac:['#332344','#69538a','#f2bfce'],
 teal:['#092a37','#166a78','#fcda99'],ochre:['#362219','#945121','#ffe0a0'],moss:['#132622','#45716c','#a8d7a6'],
 plum:['#2f2037','#745277','#f0c7b3'],sand:['#49301e','#a75a37','#f9e2ad']
}
const previewShapes={
 peak:'<path d="M-8 302 65 204l34 27 59-91 98 162z" fill="currentColor"/><path d="m99 231 59-91-11 82 22-24 60 104H103l29-58-32 25z" fill="#162522" opacity=".58"/><path d="m142 165 16-25 27 40-22-15-16 12z" fill="#fff5d7" opacity=".82"/>',
 hotel:'<path d="M65 302V162h26v-34h18v-26h24v27h18v32h25v141z" fill="currentColor"/><path d="M66 301v-29h112v29M93 184v53m27-53v53m27-53v53" fill="none" stroke="#25192e" stroke-width="11"/><path d="M76 166h87M103 151h33" fill="none" stroke="#25192e" stroke-width="3"/>',
 map:'<path d="M29 185 81 165l44 19 49-20 40 17v101l-40-18-49 18-44-17-52 22z" fill="currentColor"/><path d="M81 165v100m44-81v98m49-118v100M43 245q37-44 76-22t71-24" fill="none" stroke="#2b435a" stroke-width="3" stroke-dasharray="3 5"/>',
 bloom:'<path d="M111 308q7-75 45-110m-14 52q-40 3-57-31 33-4 57 31m-15 25q35-22 62-19-10 32-62 19m-14 17q-43-11-52-44 35 4 52 44" fill="none" stroke="currentColor" stroke-width="4"/><path d="M157 207c-44 2-53-37-19-37-8-36 30-44 36-17 25-13 41 20 14 33 15 26-27 43-31 21z" fill="currentColor"/><circle cx="161" cy="184" r="8" fill="#452142"/>',
 arch:'<path d="M36 309V191a84 84 0 0 1 168 0v118zm20 0h128V191a64 64 0 1 0-128 0z" fill="currentColor" fill-rule="evenodd"/><path d="M82 288v-78m24 78v-65m27 65v-81m24 81v-68m-91 70h109" fill="none" stroke="currentColor" stroke-width="6" opacity=".65"/><path d="M110 174l10-20 9 20-9 13z" fill="currentColor"/>',
 ridge:'<path d="M-10 283 63 179 102 211l30-63 118 154H-10z" fill="currentColor"/><path d="m104 207 28-59 46 60-40-21-9 27z" fill="#fff6dc" opacity=".75"/><path d="M49 295q33-42 81-42t37-34" fill="none" stroke="#263848" stroke-width="5"/>',
 bowl:'<path d="M44 242h151c-5 32-26 52-75 54-47 0-71-19-76-54zM67 298h104v5H67z" fill="currentColor"/><path d="M103 226c-25-31 31-37 3-67m19 76c-19-29 31-31 16-62m5 51c-7-12 10-16 12-27" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round"/>',
 fish:'<path d="M19 252q39-73 110-68 36 1 59 22l41-24-14 34 15 30-41-15q-75 67-170 21z" fill="currentColor"/><circle cx="63" cy="230" r="6" fill="#263846"/><path d="M85 184v-24h20v-17h17v32l17-6v-18h12v29m-82 7q55-13 110 25" fill="none" stroke="currentColor" stroke-width="5"/>',
 boat:'<path d="M33 263h166l-33 26H58zm80-10v-99l-55 99zm8 0v-81l56 81z" fill="currentColor"/><path d="M4 299q37-8 77 0t80 0 80 0m-231 12q45-7 87 0t70 0 74 0" fill="none" stroke="currentColor" stroke-width="2" opacity=".65"/>',
 clock:'<circle cx="120" cy="230" r="70" fill="none" stroke="currentColor" stroke-width="10"/><circle cx="120" cy="230" r="54" fill="none" stroke="currentColor" stroke-width="1.5" stroke-dasharray="3 8"/><path d="M120 190v40l28 19m-28-116v25" fill="none" stroke="currentColor" stroke-width="5" stroke-linecap="round"/>',
 window:'<path d="M49 303V184q71-65 142 0v119zm16-15h110v-96q-55-48-110 0z" fill="currentColor" fill-rule="evenodd"/><path d="M118 166v127m-60-67h122m-110 50 25-29 13 13 23-21 42 46z" fill="none" stroke="currentColor" stroke-width="4"/>',
 dune:'<path d="M-10 257q32-33 90-16t85 3 85-14v98H-10z" fill="currentColor"/><path d="M0 272q39-21 87-8t109-8m-180 30q40-14 103-8t104-11m-130 37q45-20 136-24" fill="none" stroke="#71422e" stroke-width="1.5"/><path d="M160 243v-23m0 3-8 10m8-10 8 9" stroke="#472f2f" stroke-width="3"/><circle cx="160" cy="217" r="4" fill="#472f2f"/>'
}
function previewArt(b){
 const i=b.id-101,[dark,mid,light]=previewPalettes[b.palette]
 const sparks=Array.from({length:25},(_,n)=>'<circle cx="'+((n*89+i*23)%224+8)+'" cy="'+((n*53+i*11)%146+141)+'" r="'+(n%4===0?1.65:.72)+'" opacity="'+(.19+(n%4)*.13)+'"/>').join('')
 return '<svg class="specimen-art" viewBox="0 0 240 320" preserveAspectRatio="xMidYMid slice" aria-hidden="true" style="color:'+light+';background:radial-gradient(ellipse at 65% 72%,'+mid+' 0,'+dark+' 72%)"><path d="M12 13h216v294H12z" fill="none" stroke="currentColor" opacity=".44"/><path d="M17 18h206v284H17z" fill="none" stroke="currentColor" opacity=".20"/><circle cx="'+(51+i*19%121)+'" cy="'+(154+i*7%52)+'" r="'+(18+i*7%34)+'" fill="currentColor" opacity=".38"/><g fill="currentColor">'+sparks+'</g><g opacity=".9">'+previewShapes[b.shape]+'</g><path d="M12 304l4-5 4 5-4 5zm208 0 4-5 4 5-4 5z" fill="currentColor"/></svg>'
}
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
     me=(publicSite||previewMode)?{disabled:true,items:[]}:await api('me')
     if(me.disabled&&!previewMode)me.items=JSON.parse(localStorage.getItem('guestShelf')||'[]')
   }
   if(previewMode){books.push(...mockBooks());me.disabled=true}
   if(!books.length)throw Error()
   status(true)
   draw()
 }catch{
   status(false)
   if(previewMode){books=mockBooks();me.disabled=true;status(true);draw()}
   else if(!books.length)view.textContent='Không tải được thư viện. Vui lòng thử lại.'
 }
}
$('#retry').onclick=load
if(!demo&&!previewMode){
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
function auth(register=false){
 if((publicSite&&!demo)||me.disabled)return popup('<h2>Tủ truyện trên thiết bị</h2><p>Bản công khai chưa mở đăng nhập. Tủ truyện và tiến độ được lưu trong trình duyệt này.</p><a class="btn primary" href="#shelf" id="guestShelf">Xem tủ truyện</a>')
 if(demo)return popup('<h2>Bản nghe thử</h2><p>Đăng nhập cần kết nối với máy chủ Thong Thả.</p>')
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
   if(!previewMode)localStorage.setItem('guestShelf',JSON.stringify(me.items))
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
const count=b=>b.chapters.length.toLocaleString('vi-VN')+' chương'
const hasAudio=b=>b.chapters.some(c=>c.audio)
const kind=b=>b.genre||(b.id===2?'Tiên hiệp':'Truyện ngắn')
const filters=['Tất cả','Có audio','Tiên hiệp','Truyện ngắn',...(previewMode?['Kỳ bí','Kỳ ảo','Tình cảm','Đời thường']:[])]
const cover=b=>b.mock?jacket(b):'<div class="cover c'+b.id+'" aria-hidden="true">'+(b.id>4?'<span class="cover-initial">'+esc(b.title.trim().slice(0,1))+'</span>':'')+'</div>'
const card=b=>'<a class="card" href="#book/'+b.id+'">'+cover(b)+'<div class="card-copy"><span class="format'+(hasAudio(b)?' audio-label':'')+'">'+(hasAudio(b)?'▶ Có audio':kind(b))+'</span><h3>'+esc(b.title)+'</h3><p>'+esc(b.author)+'</p><small>'+count(b)+(item(b.id)?.page?' · Ch. '+last(b).seq:'')+'</small></div></a>'
const grid=list=>list.length?'<div class="grid">'+list.map(card).join('')+'</div>':'<p class="panel muted">Chưa có truyện phù hợp. <a class="link" href="#home" data-all>Khám phá truyện</a></p>'
function catalog(){
 const q=norm(search.value.trim())
 const list=books.filter(x=>norm(x.title+' '+x.author+(x.id===2?' 剑来 tiên hiệp':'')).includes(q)&&
  (filter==='Tất cả'||(filter==='Có audio'?hasAudio(x):kind(x)===filter)))
 const tabs=filters.map(f=>'<button data-filter="'+f+'" class="'+(filter===f?'active':'')+'" aria-pressed="'+(filter===f)+'">'+f+'</button>').join('')
 view.innerHTML='<section id="catalog" class="library-page"><div class="section-heading"><h1 id="catalog-title">'+(q?'Kết quả tìm kiếm':'Thư viện truyện')+'</h1><span class="catalog-count">'+list.length+' truyện</span></div><div class="tabs" role="group" aria-label="Lọc truyện">'+tabs+'</div>'+grid(list)+'</section>'
}
let slide=0
const coverNames={1:'Tiếng chuông',2:'Kiếm Lai'}
const coverNote=b=>({1:'Một đêm bên sông',2:'Phong Hỏa Hí Chư Hầu',3:'Một phong thư cũ',4:'Chạm vào thành phố'}[b.id]||b.author)
const jacket=b=>'<span class="fan-jacket fan-jacket--'+(b.mock?'sample':b.id)+'" aria-hidden="true">'+(b.mock?previewArt(b):'')+'<span class="fan-jacket-type"><strong>'+esc(coverNames[b.id]||b.title)+'</strong><small>'+esc(coverNote(b))+'</small></span></span>'
let rankPage=0
function home(){
 if(!books.length)return
 const ordered=[book(2),...books.filter(b=>b.id!==2)].filter(Boolean)
 const recent=me.items.filter(x=>x.page&&book(x.story)?.chapters.length).slice(0,3)
 view.innerHTML=renderHome({ordered,slide,rankPage,recent,book,last,href,demo,esc,kind,hasAudio,jacket})
}
const plans=[
 ['Starter','49K','1 giờ audio','Nghe chương có audio','Tủ truyện cá nhân'],
 ['Creator','99K','3 giờ audio','Nghe chương có audio','Lưu tiến độ nghe'],
 ['Pro','199K','8 giờ audio','Nghe chương có audio','Lưu tiến độ đọc và nghe'],
 ['Studio','399K','20 giờ audio','Nghe chương có audio','Lưu tiến độ đọc và nghe']
]
function vip(){
 view.innerHTML='<section class="vip-page" aria-labelledby="vip-title"><h1 id="vip-title">Gói nghe cho bạn.</h1><p class="vip-lede">Xem gói và thời lượng audio trước khi chọn. Giá hiển thị bằng VND.</p>'+
 '<div class="vip-mode"><strong>Gói nghe truyện</strong><a href="#audio">Thư viện audio</a></div>'+
 '<aside class="vip-note"><strong>Bản xem trước</strong><p>Giá và thời lượng dưới đây chỉ để minh họa giao diện.</p><small>Chưa mở bán và không có thanh toán.</small></aside>'+
 '<div class="vip-perks"><span>Các gói đều có:</span><b>'+icon('<path d="M3 14v-2a9 9 0 0 1 18 0v2M3 14h4v5H5a2 2 0 0 1-2-2zm18 0h-4v5h2a2 2 0 0 0 2-2z"/>')+' Nghe truyện</b><b>'+icon('<path d="M6 4h12v16l-6-4-6 4z"/>')+' Tủ cá nhân</b><b>'+icon('<path d="M3 12h4l3-7 4 14 3-7h4"/>')+' Lưu tiến độ</b></div>'+
 '<div class="vip-table-wrap"><table class="vip-table"><thead><tr><th scope="col">Gói</th><th scope="col">Giá</th><th scope="col">Audio</th><th scope="col">Gồm</th><th scope="col"><span class="sr">Tùy chọn</span></th></tr></thead><tbody>'+
 plans.map(([name,price,time,a,b],i)=>'<tr'+(i===2?' class="vip-highlight"':'')+'><th scope="row"><span class="vip-plan">'+name+'</span>'+(i===2?' <small class="vip-label">Gợi ý</small>':'')+'</th><td><strong class="vip-price">'+price+'</strong> đ<small>Giá minh họa</small></td><td>~'+time+'<small>Thời hạn mẫu: 30 ngày</small></td><td><span>— '+a+'</span><span>— '+b+'</span></td><td><button class="primary" data-plan="'+i+'" aria-label="Xem gói '+name+'">Xem gói này</button></td></tr>').join('')+'</tbody></table></div></section>'
}
function shelf(){
 view.innerHTML='<h1>Tủ truyện</h1>'+(me.email||me.disabled?
 '<div class="split"><h2>Đã lưu</h2></div>'+grid(me.items.filter(i=>i.saved).map(i=>book(i.story)).filter(Boolean))+
 '<div class="split"><h2>Lịch sử đọc và nghe</h2></div>'+grid(me.items.filter(i=>i.page).map(i=>book(i.story)).filter(Boolean)):
 '<div class="panel"><p>Đăng nhập để lưu truyện và đồng bộ chương đang đọc.</p><button class="primary" data-auth>Đăng nhập</button></div>')
}
function detail(b){
 const c=last(b)
 view.innerHTML=`<a href="#home" class="link">Về khám phá</a>
 <section class="panel book-intro">${cover(b)}<div class="book-copy"><p class="eyebrow">${kind(b)}</p><h1>${esc(b.title)}</h1><p class="muted">${esc(b.author)} · ${b.chapters.length.toLocaleString('vi-VN')} chương</p><p>${esc(b.description||descriptions[b.id]||'')}</p>
 ${b.id===2?'<p class="muted">Có nội dung mở đầu tiếng Việt. Mục lục dẫn đến bản tiếng Trung trên Zongheng, một số chương cần tài khoản hoặc trả phí.</p>':''}
 <div class="actions">${demo&&!b.mock?'':`<a class="btn primary" href="${href(b,c)}">${item(b.id)?.page?'Đọc tiếp · Ch. '+c.seq:b.id===2&&c.kind==='Tóm tắt tiếng Việt'?'Đọc tóm tắt':'Đọc ngay'}</a>`}
 ${c.audio?`<button data-play="${b.id}">▶ Nghe truyện</button>`:''}${saveButton(b)}</div></div></section>
 <div class="panel"><div class="split" style="margin-top:0"><h2>Danh sách chương</h2>${b.chapters.length>30?'<input id="jump" aria-label="Tìm chương" placeholder="Tìm số hoặc tên chương">':''}</div><div id="rows"></div><div class="actions" id="pager"></div></div>`
 function rows(start=0){
   const q=norm($('#jump')?.value||'')
   const list=b.chapters.filter(x=>!q||String(x.seq)===q||norm(x.title).includes(q))
   $('#rows').innerHTML=list.slice(start,start+30).map(x=>`<div class="row">
   ${demo&&!b.mock?esc(x.title):`<a href="${href(b,x)}">Chương ${x.seq} · ${esc(x.title)}</a>`}
   ${x.audio?`<button data-play="${b.id}" data-page="${x.id}">▶ Nghe</button>`:`<small>${esc(x.kind)}</small>`}</div>`).join('')||'Không tìm thấy chương.'
   $('#pager').replaceChildren()
   for(const offset of [start-30,start+30])if(offset>=0&&offset<list.length){
     const btn=document.createElement('button')
     btn.textContent=offset<start?'← Trang trước':'Trang sau →'
     btn.onclick=()=>{rows(offset);$('#jump')?.scrollIntoView({block:'center'})}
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
 const c=b.mock?b.chapters[i]:await api('pages/'+id)
 if(version!==renderId)return
 if(c.id!==id||!Number.isSafeInteger(c.seq)||(c.source&&!/^https:\/\/read\.zongheng\.com\/chapter\/672340\/\d+\.html$/.test(c.source)))throw Error()
 const link=(n,text)=>b.chapters[n]?`<a class="btn" href="${href(b,b.chapters[n])}">${text}</a>`:''
 view.innerHTML=`<a class="link" href="#book/${b.id}">← ${esc(b.title)} · Mục lục</a>
 <article><div class="actions"><button id="smaller">A−</button><button id="larger">A+</button><button id="theme">☾ Sáng / tối</button>${saveButton(b)}</div>
 <div class="split"><h2>Chương ${c.seq} · ${esc(c.title)}</h2>${c.audio?`<button data-play="${b.id}" data-page="${id}">▶ Nghe</button>`:''}</div>
 <strong>${esc(c.kind)}</strong><div id="body">${esc(c.body)}</div>
 ${c.source?`<p>Nguyên tác tiếng Trung · Zongheng</p><a class="btn primary" target="_blank" rel="noopener noreferrer" href="${esc(c.source)}">Đọc tại nguồn</a>`:''}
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
 const isHome=!route||route==='home'||route==='picks'
 document.body.classList.toggle('is-home',isHome)
 document.body.classList.toggle('is-vip',route==='vip')
 for(const [id,active] of [['home',isHome],['library',route==='library'],['shelf',route==='shelf'],['vip',route==='vip'],['audio-link',route==='audio']]){
   const link=$('#'+id);link.classList.toggle('active',active)
   if(active)link.setAttribute('aria-current','page');else link.removeAttribute('aria-current')
 }
 if(previewMode&&!$('#preview-marker')){
   const marker=document.createElement('aside')
   marker.id='preview-marker';marker.className='preview-marker'
   marker.innerHTML='<b>Thư viện mẫu</b><a href="/">Về bản thường</a>'
   document.body.append(marker)
 }
 if(route==='vip')vip()
 else if(route==='library'||route==='audio')catalog()
 else if(route==='shelf')shelf()
 else if(route==='book'&&book(id))detail(book(id))
 else if(route==='read'&&book(id)&&(!demo||book(id).mock))reader(book(id),page,version).catch(()=>{if(version===renderId)view.textContent='Không mở được chương. Hãy quay lại mục lục.'})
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
 if(t.classList.contains('skip')){e.preventDefault();view.focus();view.scrollIntoView()}
 if(t.id==='guestShelf')dialog.close()
 if(d.auth!==undefined)auth()
 if(d.all!==undefined){e.preventDefault();filter='Tất cả';search.value='';if(location.hash!=='#library')location.hash='library';else draw()}
 if(d.play){const b=book(d.play);play(b,b.chapters.find(c=>c.id===d.page)||last(b))}
 if(d.author!==undefined){
   search.value=d.author
   search.oninput()
 }
 if(d.rankPage!==undefined){
   rankPage=Number(d.rankPage)
   home()
   view.querySelector('[data-rank-page="'+rankPage+'"]')?.focus({preventScroll:true})
 }
 if(d.slide!==undefined){slide=Number(d.slide);home();view.querySelector('[data-slide="'+slide+'"]')?.focus({preventScroll:true})}
 if(d.plan!==undefined){const [name]=plans[Number(d.plan)];popup('<h2>'+name+'</h2><p>Đây là gói minh họa. Thong Thả chưa mở bán và không thu phí.</p>')}
 if(d.filter){filter=d.filter;catalog();Array.from(view.querySelectorAll('[data-filter]')).find(b=>b.dataset.filter===filter)?.focus({preventScroll:true})}
 if(d.save){
   if(!me.email&&!me.disabled)return auth()
   const story=Number(d.save)
   await update({story,saved:!item(story)?.saved})
   t.textContent=item(story)?.saved?'✓ Đã lưu':'+ Tủ truyện'
 }
})
search.oninput=()=>{filter='Tất cả';if(location.hash!=='#library')location.hash='library';else draw()}
window.onhashchange=()=>{
 if(!location.hash.startsWith('#library')||location.hash.startsWith('#library/'))search.value=''
 filter=routeFilter()
 draw()
 if(location.hash==='#picks')$('#picks')?.scrollIntoView();else window.scrollTo(0,0)
}
function routeFilter(){
 if(location.hash==='#audio')return 'Có audio'
 return filters.find(f=>location.hash==='#library/'+encodeURIComponent(f))||'Tất cả'
}
filter=routeFilter()
load()
