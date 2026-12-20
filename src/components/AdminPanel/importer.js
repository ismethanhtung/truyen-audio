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
for(const id of ['direct','category'])el(id).onclick=()=>{
  el('options').hidden=id==='direct'
  el('urls').hidden=id==='category'
  for(const button of ['direct','category'])el(button).setAttribute('aria-pressed',id===button)
}
const format=n=>(n||0).toLocaleString('vi-VN')
const outcomes={saved:'Qua kiểm tra',review:'Cần kiểm tra',failed:'Thất bại',skipped:'Đã bỏ qua'}
let timer,serial=0,locked=false
function display(j){
  const running=j.state==='running',paused=j.state==='paused',active=running||j.busy
  if(!el('section').options.length)for(const [key,name] of Object.entries(j.sections))el('section').add(new Option(name,key))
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
  el('start').disabled=active
  el('stop').disabled=!running
  el('stop').hidden=paused
  el('resume').hidden=!paused
  el('resume').disabled=active
  el('retry').hidden=active||!j.failed
  for(const id of ['inputs','direct','category'])el(id).disabled=active
  el('hint').textContent=active?'Dừng sau mục hiện tại. Tiến độ được lưu trên máy chủ.':paused?'Tiếp tục lô cũ hoặc nhấn Bắt đầu để tạo lô mới.':j.id?'Truyện trùng không tính vào giới hạn danh mục. Số cần kiểm tra nằm trong số đã nhập.':'Nhấn Bắt đầu để thử một truyện mẫu hoặc thay liên kết.'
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
        if(el('options').hidden)data.links=el('links').value
        else Object.assign(data,{section:el('section').value,page:+el('page').value,pages:+el('pages').value,limit:+el('limit').value})
      }
    }
    const j=await (await post('import/'+action,data)).json()
    if(turn!==serial)return
    if(display(j))delay=1300
  }catch(e){el('notice').textContent=e.message;delay=3500}
  finally{
    if(turn===serial){
      locked=false
      timer=setTimeout(()=>refresh(),delay)
    }
  }
}
for(const id of ['start','stop','resume','retry'])el(id).onclick=()=>refresh(id)
el('filter').onchange=()=>refresh()
view('importer')
refresh()
