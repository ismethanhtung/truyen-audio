const icons={
  book:'M12 6Q7 3 2 5V20Q7 18 12 21Q17 18 22 20V5Q17 3 12 6V21',
  download:'M12 3V15M7 10L12 15L17 10M3 15V20H21V15',
  plus:'M12 4V20M4 12H20',disk:'M3 13L6 5H18L21 13V19H3ZM3 13H21M6 16H7',
  check:'M21 12A9 9 0 1 1 3 12A9 9 0 1 1 21 12M8 12L11 15L16 9',
  alert:'M12 3L22 21H2ZM12 10V14M12 17V17.2',copy:'M8 8H21V21H8ZM4 16H3V3H16V4',
  error:'M21 12A9 9 0 1 1 3 12A9 9 0 1 1 21 12M9 9L15 15M9 15L15 9',
  play:'M6 4L20 12L6 20Z',stop:'M5 5H19V19H5Z'
}
for(const icon of document.querySelectorAll('[data-icon]')){
  icon.innerHTML='<svg viewBox="0 0 24 24" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" stroke-linecap="round"><path d="'+icons[icon.dataset.icon]+'"/></svg>'
}
const tabs=document.querySelectorAll('[data-view]')
function view(id){
  for(const tab of tabs){
    const match=tab.dataset.view===id
    el(tab.dataset.view).hidden=!match
    tab.classList.toggle('active',match)
  }
  if(id==='library')load()
  if(id==='catalog2')dispatchEvent(new Event('studio:catalog2'))
  const url=new URL(location.href)
  if(id==='catalog2')url.searchParams.set('tab','catalog2')
  else url.searchParams.delete('tab')
  history.replaceState(null,'',url)
  window.scrollTo(0,0)
}
for(const tab of tabs)tab.onclick=()=>view(tab.dataset.view)
const dialog=document.querySelector('dialog')
el('cancel').onclick=()=>dialog.close()
function describe(book){
  el('editTitle').textContent=book.title
  el('desc').value=book.description||''
  el('editError').textContent=''
  dialog.showModal()
  el('update').onclick=async()=>{
    try{
      await post('description',{id:book.id,description:el('desc').value})
      dialog.close()
      await load()
    }catch(e){el('editError').textContent=e.message}
  }
}
const selected=new Map()
let source=null,sourceTurn=0,sourceBusy=false,sourceActive=false,ready=false,jobActive=false,sourcePage=1
const format=n=>(n||0).toLocaleString('vi-VN')
const byName=(s='')=>s.toLocaleLowerCase('vi').normalize('NFD').replace(/\p{M}/gu,'').replace(/đ/g,'d')
const isDirect=()=>el('options').hidden
function syncStart(){
  const hasLinks=isDirect()?Boolean(el('links').value.trim()):selected.size>0
  el('start').disabled=!ready||jobActive||locked||!hasLinks||!el('rights').checked
  el('selectionCount').textContent=selected.size?'Đã chọn '+format(selected.size)+' truyện.':'Chưa chọn truyện.'
  el('sourceClear').disabled=!selected.size
  el('start').lastChild.textContent=jobActive?'Đang nhập':isDirect()?'Nhập liên kết':selected.size?'Nhập '+format(selected.size)+' truyện':'Nhập truyện đã chọn'
}
function mode(id){
  const direct=id==='direct'
  el('options').hidden=direct
  el('sourceCatalog').hidden=direct
  el('urls').hidden=!direct
  for(const button of ['direct','category'])el(button).setAttribute('aria-pressed',String(id===button))
  syncStart()
}
for(const id of ['direct','category'])el(id).onclick=()=>mode(id)
el('rights').onchange=syncStart
el('links').oninput=syncStart
function renderCatalog(){
  const grid=el('catalogGrid')
  if(!source){grid.replaceChildren();return}
  const query=byName(el('sourceQuery').value.trim())
  const items=source.items.filter(item=>!query||byName([item.title,item.originalTitle,item.author].join(' ')).includes(query))
  grid.replaceChildren(...items.map(item=>{
    const row=document.createElement('div')
    row.className='source-book'
    row.innerHTML='<a class="source-cover" target="_blank" rel="noopener noreferrer"><span aria-hidden="true"></span></a><div class="source-info"><a class="source-title" target="_blank" rel="noopener noreferrer"></a><p class="source-original" lang="zh"></p><p class="source-author"></p><div class="source-meta"><span class="source-status"></span><small></small></div></div><div class="source-choice"></div>'
    const cover=row.querySelector('.source-cover'),title=row.querySelector('.source-title')
    cover.href=title.href=item.url
    cover.setAttribute('aria-label','Mở trang nguồn: '+item.title)
    title.textContent=item.title
    cover.firstChild.textContent=Array.from(item.title)[0]||'·'
    if(item.cover){
      const image=document.createElement('img')
      image.alt=''
      image.loading='lazy'
      image.referrerPolicy='no-referrer'
      image.onerror=()=>image.remove()
      image.src=item.cover
      cover.append(image)
    }
    row.querySelector('.source-original').textContent=item.originalTitle===item.title?'':item.originalTitle
    row.querySelector('.source-author').textContent=[item.author,item.genre].filter(Boolean).join(' · ')
    const status=row.querySelector('.source-status')
    status.textContent=item.status
    status.title=item.originalStatus||''
    row.querySelector('.source-meta small').textContent=[item.fileSize,item.date].filter(Boolean).join(' · ')
    const choice=row.querySelector('.source-choice')
    if(item.savedStory){
      selected.delete(item.key)
      const link=document.createElement('a')
      link.href='/truyen/'+item.savedStory
      link.target='_blank'
      link.rel='noopener'
      link.textContent=item.needsReview?'Đã có · Cần kiểm tra':'Đã có trong thư viện'
      choice.append(link)
    }else{
      const label=document.createElement('label')
      const checkbox=document.createElement('input')
      checkbox.type='checkbox'
      checkbox.checked=selected.has(item.key)
      checkbox.setAttribute('aria-label','Chọn '+item.title)
      checkbox.onchange=()=>{
        if(checkbox.checked){
          if(selected.size>=200){
            checkbox.checked=false
            el('catalogStatus').textContent='Mỗi lô chọn tối đa 200 truyện.'
            return
          }
          selected.set(item.key,item.url)
        }else selected.delete(item.key)
        syncStart()
      }
      label.append(checkbox,' Chọn')
      choice.append(label)
      if(item.possibleStory){
        const possible=document.createElement('small')
        possible.textContent='Có thể đã có'
        possible.title='Đối chiếu theo tên gốc và tác giả. Máy chủ sẽ kiểm tra trùng trước khi lưu.'
        choice.append(possible)
      }
    }
    return row
  }))
  if(!items.length){
    const empty=document.createElement('p')
    empty.className='empty'
    empty.textContent='Không có truyện khớp trên trang này.'
    grid.append(empty)
  }
  el('catalogStatus').textContent='Trang '+format(source.page)+(source.pages?' / '+format(source.pages):'')+
    (source.total?' · '+format(source.total)+' truyện theo nguồn':'')+' · '+format(items.length)+' đang hiển thị'
  syncStart()
}
async function loadCatalog(page){
  if(!el('section').value||!Number.isSafeInteger(page)||page<1||page>10000)return
  const turn=++sourceTurn
  sourcePage=page
  sourceBusy=true
  source=null
  el('sourcePage').value=page
  el('sourcePage').disabled=true
  el('section').disabled=true
  for(const id of ['sourcePrev','sourceNext','sourceReload'])el(id).disabled=true
  el('catalogGrid').setAttribute('aria-busy','true')
  el('catalogGrid').replaceChildren()
  el('catalogStatus').textContent='Đang tải trang '+format(page)+' từ TXT80…'
  try{
    const data=await (await post('import/catalog',{section:el('section').value,page})).json()
    if(turn!==sourceTurn)return
    source=data
    renderCatalog()
  }catch(e){if(turn===sourceTurn)el('catalogStatus').textContent='Không tải được danh mục: '+e.message}
  finally{
    if(turn===sourceTurn){
      sourceBusy=false
      el('section').disabled=false
      el('sourcePage').disabled=false
      el('catalogGrid').setAttribute('aria-busy','false')
      el('sourcePrev').disabled=page<=1
      el('sourceNext').disabled=!source||page>=(source.pages||10000)
      el('sourcePage').max=source?.pages||10000
      el('sourceReload').disabled=false
    }
  }
}
el('section').onchange=()=>loadCatalog(1)
el('sourceQuery').oninput=renderCatalog
el('sourcePrev').onclick=()=>loadCatalog(sourcePage-1)
el('sourceNext').onclick=()=>loadCatalog(sourcePage+1)
el('sourceReload').onclick=()=>loadCatalog(sourcePage)
el('sourceJump').onsubmit=e=>{e.preventDefault();if(!sourceBusy)loadCatalog(Number(el('sourcePage').value))}
el('sourceClear').onclick=()=>{selected.clear();renderCatalog();syncStart()}
const outcomes={saved:'Qua kiểm tra',review:'Cần kiểm tra',failed:'Thất bại',skipped:'Đã bỏ qua'}
let timer,serial=0,locked=false
function display(j){
  const running=j.state==='running',paused=j.state==='paused',active=running||j.busy
  if(!el('section').options.length){
    for(const [key,name] of Object.entries(j.sections))el('section').add(new Option(name,key))
  }
  if(!sourceActive&&!el('importer').hidden){sourceActive=true;loadCatalog(1)}
  const finished=ready&&jobActive&&!active
  ready=true
  jobActive=active
  if(finished&&!sourceBusy)loadCatalog(sourcePage)
  for(const id of ['imported','review','failed','skipped','total'])el(id).textContent=format(j[id])
  el('disk').textContent='Còn '+(j.free/1024**3).toFixed(1)+' GiB'
  el('state').textContent={running:'Đang chạy',paused:j.busy?'Đang dừng':'Đã dừng',finished:'Đã kết thúc',idle:'Sẵn sàng'}[j.state]
  el('stage').textContent=[j.title,j.stage].filter(Boolean).join(' · ')
  el('label').textContent=j.id?j.label+' · '+new Date(j.id).toLocaleString('vi-VN'):'Chưa có lô nào'
  const count=(j.imported||0)+(j.failed||0)+(j.section?0:j.skipped||0)
  el('progress').textContent=j.limit?format(count)+' / '+format(j.limit)+(j.section?' lượt mới':' liên kết'):'–'
  const bar=document.querySelector('progress')
  bar.max=j.limit||1
  bar.value=count
  el('summary').textContent=format(j.chapters)+' chương'
  el('size').textContent=((j.bytes||0)/1048576).toFixed(2)+' MB'
  syncStart()
  el('stop').disabled=!running
  el('stop').hidden=paused
  el('resume').hidden=!paused
  el('resume').disabled=active
  el('retry').hidden=active||!j.failed
  for(const id of ['inputs','direct','category'])el(id).disabled=active
  el('hint').textContent=active?'Dừng sau mục hiện tại. Tiến độ được lưu trên máy chủ.':paused?'Tiếp tục lô cũ hoặc nhấn Bắt đầu để tạo lô mới.':j.id?'Truyện trùng không tính vào giới hạn danh mục. Số cần kiểm tra nằm trong số đã nhập.':'Chọn truyện, xác nhận quyền sử dụng rồi nhấn Nhập.'
  el('items').replaceChildren(...j.items.map(item=>{
    const row=document.createElement('div')
    row.className='log'
    row.innerHTML='<a target="_blank" rel="noreferrer"></a><span></span><b></b><span></span>'
    row.children[0].textContent=item.title+(item.story?' #'+item.story:'')
    row.children[0].href=item.url
    row.children[1].textContent=format(item.chapters)
    row.children[2].className=item.outcome
    row.children[2].textContent=outcomes[item.outcome]
    row.children[3].textContent=item.note
    return row
  }))
  if(!j.items.length)el('items').innerHTML='<div class="empty">Chưa có kết quả để hiển thị.</div>'
  return active
}
async function refresh(action='status'){
  if(locked)return
  const turn=++serial
  clearTimeout(timer)
  locked=action!=='status'
  let delay=12000
  try{
    const data={filter:el('filter').value}
    if(locked){
      el('notice').textContent=''
      el('filter').value=''
      if(action==='start'){
        data.links=isDirect()?el('links').value:[...selected.values()].join('\n')
        data.rights=el('rights').checked
      }
    }
    const j=await (await post('import/'+action,data)).json()
    if(turn!==serial)return
    if(action==='start'&&!isDirect()){selected.clear();renderCatalog()}
    if(display(j))delay=1300
  }catch(e){el('notice').textContent=e.message;delay=3500}
  finally{
    if(turn===serial){
      locked=false
      syncStart()
      timer=setTimeout(()=>refresh(),delay)
    }
  }
}
for(const id of ['start','stop','resume','retry'])el(id).onclick=()=>refresh(id)
el('filter').onchange=()=>refresh()
view(new URLSearchParams(location.search).get('tab')==='catalog2'?'catalog2':'importer')
refresh()
