import {json,saveShelf,getSession,sessionToken} from '/shared/api.js'
const get = id => document.getElementById(id)
const params = new URLSearchParams(location.search)
const route = location.pathname.match(/^\/truyen\/([1-9]\d*)\/chuong\/([1-9]\d*)\/?$/)
const storyId = Number(route?.[1] || params.get('book') || 2)
const requested = Number(route?.[2] || params.get('c') || 1)
const api = document.documentElement.dataset.api
const base = api === 'demo' ? '' : api
const localEdition = storyId === 2
const entry = base + '/api/books/' + storyId
const bookHref = '/truyen/' + storyId
const nav = {prev:[get('prevBot'),get('prevTop')],next:[get('nextBot'),get('nextTop')]}
const format = new Intl.NumberFormat('vi-VN')
const han = /\p{Script=Han}/u
const audio = get('chapterAudio')
const convertBtn = get('convertBtn')
const saveBtn = get('saveBtn')
const tocDialog = get('tocDialog')
const fontDialog = get('fontDialog')
let mode = (api === 'demo' || params.get('lang') === 'zh') && !params.get('p') ? 'zh' : 'vi'
let current = requested, targetParagraph = Number(params.get('p')) || 0
let chapters = [], bookTitle = 'Đọc truyện', raw = null, shown = null, abort, observerTimer
let signedIn = false, saved = false
const token = api === '' ? sessionToken() : null
const displayLabel = c => /^chương\s*\d|^第.+章/u.test(c.title.toLowerCase()) ? c.title : 'Chương ' + format.format(c.id) + ' · ' + c.title
const storage = (key,fallback,session=localStorage) => {
  try{return JSON.parse(session.getItem(key)) ?? fallback}catch{return fallback}
}
function report(text){
  const status=get('reader-status')
  status.textContent=text; status.hidden=false
  clearTimeout(observerTimer)
  observerTimer=setTimeout(()=>{status.hidden=true},2600)
}
function updateAddress(){
  const q=new URLSearchParams()
  if(mode==='zh')q.set('lang','zh')
  if(targetParagraph>0)q.set('p',String(targetParagraph))
  history.replaceState(null,'','/truyen/'+storyId+'/chuong/'+current+(q.size?'?'+q:''))
}
function updateArrows(){
  const i=chapters.findIndex(c=>c.id===current)
  for(const b of nav.prev)b.disabled=i<=0
  for(const b of nav.next)b.disabled=i<0||i>=chapters.length-1
}
function setChapterAudio(id){
  audio.pause()
  audio.hidden=!id
  if(id)audio.src=base+'/api/audio/'+id
  else if(audio.hasAttribute('src')){ audio.removeAttribute('src');audio.load() }
}
function loadError(text){
  get('title').textContent=text
  get('content').setAttribute('aria-busy','false')
}
function render(ch){
  shown=ch
  const lines=String(ch.body||'').split(/\n+/).map(line=>line.trim()).filter(Boolean)
  const label=displayLabel(ch)
  get('title').textContent=label
  document.title=label+' · '+bookTitle
  const body=get('content')
  const section=document.createDocumentFragment()
  for(const [index,line] of lines.entries()){
    const p=document.createElement('p')
    p.id='p-'+(index+1)
    if(mode==='vi'&&han.test(line)){
      for(const part of line.split(/(\p{Script=Han}+)/gu)){
        if(han.test(part)){const mark=document.createElement('mark');mark.textContent=part;p.append(mark)}
        else if(part)p.append(part)
      }
    }else p.textContent=line
    section.append(p)
  }
  if(!lines.length){
    const p=document.createElement('p')
    p.className='empty';p.textContent=ch.quality==='placeholder'?'Bản nguồn bị thiếu nội dung chương này. Bạn có thể chuyển sang chương tiếp theo.':'Chương này chưa có nội dung để đọc.'
    section.append(p)
  }
  body.replaceChildren(section)
  body.setAttribute('aria-busy','false')
  const meta=get('sub')
  const counter=document.createElement('span')
  if(mode==='zh'&&han.test(ch.body||'')) counter.textContent='Số chữ: '+format.format((ch.body.match(/\p{Script=Han}/gu)||[]).length)
  else counter.textContent='Số từ: '+format.format(String(ch.body||'').trim().split(/\s+/).filter(Boolean).length)
  const edition=document.createElement('span')
  edition.textContent=ch.engine==='edited'?'Bản biên tập':ch.engine==='ai'?'Bản dịch AI':mode==='vi'&&ch.dictSize?'VietPhrase':'Chương '+format.format(current)+' / '+format.format(chapters.length)
  meta.replaceChildren(counter,edition)
  convertBtn.setAttribute('aria-pressed',String(mode==='vi'&&Boolean(ch.dictSize||ch.engine)))
  convertBtn.querySelector('span').textContent=mode==='vi'&&(ch.dictSize||ch.engine)?'Bản gốc':'VietPhrase'
}
async function loadChapter(id,{jump=true}={}){
  recordProgress()
  abort?.abort()
  const request=new AbortController()
  abort=request
  current=id
  raw=null;shown=null
  updateAddress()
  get('chapterSelect').value=String(id)
  updateArrows()
  setChapterAudio(null)
  get('title').textContent='Đang tải chương…'
  get('sub').replaceChildren()
  get('content').replaceChildren()
  get('content').setAttribute('aria-busy','true')
  convertBtn.disabled=true
  try{
    const options={signal:request.signal}
    const loaded=await json(api==='demo'&&localEdition?'/test/chapters/'+id+'.json':entry+'/'+id,options)
    if(request.signal.aborted)return
    raw=loaded
    setChapterAudio(raw.audio)
    const resume=previous && (previous.page===raw.page && raw.page || previous.seq===id)
    if(resume && raw.audio && previous.seconds)audio.currentTime=previous.seconds
    if(resume && !targetParagraph)targetParagraph=previous.paragraph||0
    previous=null
    if(mode==='vi'&&api!=='demo'&&han.test(raw.title+raw.body)){
      try{
        const text=await json(entry+'/'+id+'?lang=vi',options)
        if(request.signal.aborted)return
        render(text)
      }catch{
        if(request.signal.aborted)return
        mode='zh';updateAddress();render(raw);report('Chưa đổi được VietPhrase. Đang hiện bản gốc.')
      }
    }else render(raw)
    convertBtn.disabled=api==='demo'||!han.test(raw.title+raw.body)
    if(jump){
      const target=targetParagraph>0&&get('p-'+targetParagraph)
      if(target)target.scrollIntoView()
      else window.scrollTo(0,0)
    }
    recordProgress()
  }catch{
    if(!request.signal.aborted)loadError('Không tải được chương '+format.format(id)+'.')
  }
}
function shift(offset){
  const i=chapters.findIndex(c=>c.id===current)
  const target=i>=0&&chapters[i+offset]
  if(target)go(target.id)
}
function go(id){
  if(!chapters.some(c=>c.id===id))return
  targetParagraph=0
  if(tocDialog.open)tocDialog.close()
  return loadChapter(id)
}
async function init(){
  if(!Number.isSafeInteger(storyId)||storyId<1)return loadError('Không tìm thấy truyện.')
  get('bookLink').href=bookHref
  get('fullToc').href=bookHref+'#muc-luc'
  get('accountLink').href='/dang-nhap?next='+encodeURIComponent(location.pathname+location.search)
  try{
    const toc=await json(api==='demo'&&localEdition?'/novel/kiem-lai-toc.json':entry)
    bookTitle=toc.title
    get('bookMeta').textContent=bookTitle
    chapters=toc.chapters.filter(c=>Number.isSafeInteger(c.id)&&c.id>0).sort((a,b)=>a.id-b.id)
    get('chapterSelect').replaceChildren(...chapters.map(c=>new Option(displayLabel(c),c.id)))
    if(localEdition && api!=='demo'){
      get('audit').hidden=false
      import('/test/translation-audit.js').catch(()=>{get('audit').hidden=true})
    }
    if(!chapters.some(c=>c.id===requested)){
      updateArrows()
      return loadError('Không tìm thấy chương '+format.format(requested)+'.')
    }
    await loadChapter(requested)
  }catch{loadError('Không tải được danh sách chương.')}
}
for(const b of nav.prev)b.onclick=()=>shift(-1)
for(const b of nav.next)b.onclick=()=>shift(1)
get('chapterSelect').onchange=e=>go(Number(e.target.value))
get('tocBtn').onclick=()=>tocDialog.showModal()
get('fontBtn').onclick=()=>fontDialog.showModal()
const shareDialog=get('shareDialog')
get('shareBtn').onclick=()=>{
  const url=new URL(location.href)
  url.search='';url.hash=''
  get('shareUrl').value=url.href
  get('shareStatus').textContent=''
  shareDialog.showModal()
}
get('copyLink').onclick=async ()=>{
  try{
    await navigator.clipboard.writeText(get('shareUrl').value)
    get('shareStatus').textContent='Đã sao chép liên kết.'
  }catch{
    get('shareUrl').focus()
    get('shareUrl').select()
    get('shareStatus').textContent='Hãy sao chép liên kết đã chọn.'
  }
}
convertBtn.onclick=async ()=>{
  if(!raw||!shown)return
  const nextMode=mode==='vi'?'zh':'vi'
  mode=nextMode
  await loadChapter(current,{jump:false})
}
document.addEventListener('keydown',e=>{
  if(tocDialog.open||fontDialog.open||shareDialog.open||e.altKey||e.ctrlKey||e.metaKey||e.shiftKey||e.target.closest('input,textarea,select,button,a,audio,[contenteditable]'))return
  if(e.key==='ArrowLeft'){e.preventDefault();shift(-1)}
  if(e.key==='ArrowRight'){e.preventDefault();shift(1)}
})
function setTheme(dark){
  document.documentElement.dataset.theme=dark?'dark':'light'
  get('themeBtn').setAttribute('aria-pressed',String(dark))
  get('themeBtn').querySelector('span').textContent=dark?'Ban ngày':'Ban đêm'
  localStorage.setItem('thongtha-reader-theme',dark?'dark':'light')
}
setTheme(localStorage.getItem('thongtha-reader-theme')==='dark')
get('themeBtn').onclick=()=>setTheme(document.documentElement.dataset.theme!=='dark')
let fontSize=Math.max(14,Math.min(30,Number(localStorage.getItem('thongtha-reader-size'))||16))
function setFont(){
  document.documentElement.style.setProperty('--reading-size',fontSize+'px')
  get('fontSize').textContent=fontSize+' px'
  get('fontDown').disabled=fontSize<=14
  get('fontUp').disabled=fontSize>=30
  localStorage.setItem('thongtha-reader-size',String(fontSize))
}
get('fontDown').onclick=()=>{fontSize-=2;setFont()}
get('fontUp').onclick=()=>{fontSize+=2;setFont()}
setFont()
function setSaved(value){
  saved=Boolean(value)
  saveBtn.setAttribute('aria-pressed',String(saved))
  saveBtn.querySelector('span').textContent=saved?'Đã lưu':'Lưu truyện'
}
function listGuest(){
  const bookmarks=storage('guestShelf',[])
  return Array.isArray(bookmarks)?bookmarks:[]
}
async function initShelf(){
  previous=listGuest().find(x=>x.story===storyId)
  setSaved(previous?.saved)
  if(!token)return
  saveBtn.disabled=true
  try{
    const me=await getSession()
    if(me.email){
      signedIn=true
      get('accountLink').textContent='Tủ truyện'
      get('accountLink').href='/tu-truyen'
      previous=me.items?.find(x=>x.story===storyId)
      setSaved(previous?.saved)
    }
  }catch{}finally{saveBtn.disabled=false}
}
saveBtn.onclick=async()=>{
  const next=!saved
  saveBtn.disabled=true
  try{
    if(signedIn){
      const me=await saveShelf({story:storyId,saved:next},token)
      previous=me.items?.find(x=>x.story===storyId)
      setSaved(previous?.saved)
    }else{
      const list=listGuest()
      const old=list.find(x=>x.story===storyId)||{story:storyId}
      localStorage.setItem('guestShelf',JSON.stringify([{...old,saved:next},...list.filter(x=>x.story!==storyId)]))
      setSaved(next)
    }
    report(saved?(signedIn?'Đã lưu vào tủ truyện.':'Đã lưu trên trình duyệt này.'):'Đã bỏ lưu truyện.')
  }catch{report('Chưa cập nhật được tủ truyện.')}
  finally{saveBtn.disabled=false}
}
let previous, lastWrite='', progressTimer
function recordProgress(leaving=false){
  if(!shown || !raw || raw.quality && raw.quality!=='ok')return
  const rows=get('content').children
  let lo=0,hi=rows.length
  while(lo<hi){
    const mid=(lo+hi)>>1
    if(rows[mid].getBoundingClientRect().bottom<70)lo=mid+1
    else hi=mid
  }
  const paragraph=Math.min(rows.length,lo+1)
  const seconds=raw.audio ? Math.floor(audio.currentTime||0) : 0
  const data={story:storyId,page:raw.page,seconds,paragraph}
  const key=JSON.stringify([current,paragraph,seconds])
  if(key===lastWrite)return
  lastWrite=key
  if(signedIn){
    saveShelf(data,token,leaving).catch(()=>{lastWrite='';report('Chưa đồng bộ được vị trí đọc.')})
  }else if(!token){
    const list=listGuest()
    const old=list.find(x=>x.story===storyId)
    try{localStorage.setItem('guestShelf',JSON.stringify([{...old,...data,seq:current,updated:Date.now()},...list.filter(x=>x.story!==storyId)]))}
    catch{report('Không thể lưu vị trí trên trình duyệt này.')}
  }
}
addEventListener('scroll',()=>{
  clearTimeout(progressTimer)
  progressTimer=setTimeout(()=>recordProgress(),650)
},{passive:true})
addEventListener('pagehide',()=>recordProgress(true))
audio.addEventListener('pause',()=>recordProgress())
setInterval(()=>{if(!audio.paused)recordProgress()},10000)
initShelf().then(init)
