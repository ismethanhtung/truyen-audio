const $ = selector => document.querySelector(selector)
const num = new Intl.NumberFormat('vi-VN')
const sourceKey = location.pathname.match(/^\/truyen\/(txt[0-9]{1,10})\/?$/)?.[1]
const id = Number(location.pathname.match(/^\/truyen\/(\d+)\/?$/)?.[1])
const api = document.documentElement.dataset.api
// Original editorial blurbs, keyed by the exact source edition.
const editorialSynopsis=Object.freeze({
  txt9206:'Tiêu Viêm từng là thiên tài của Tiêu gia, cho đến khi tu vi tụt dốc không rõ lý do. Sau khi lời hôn ước bị hủy, cậu gặp Dược Lão, một luyện dược sư ẩn trong chiếc nhẫn mẹ để lại. Từ đó, Tiêu Viêm vừa học luyện dược, vừa truy tìm những ngọn dị hỏa để giành lại thực lực và tự định đoạt con đường của mình.',
  txt7002:'Sau khi chuyển sinh đến Đấu La Đại Lục, Đường Tam lớn lên trong một thế giới nơi mỗi người thức tỉnh một võ hồn. Võ hồn tưởng chừng tầm thường không ngăn cậu gia nhập học viện Sử Lai Khắc, kết bạn với Tiểu Vũ và cùng đồng đội rèn luyện. Khi thân thế dần hé lộ, hành trình trở thành hồn sư của Đường Tam cũng cuốn cậu vào cuộc đối đầu với Võ Hồn Điện.'
})
const known = {
  1: ['Truyện ngắn','Một tiếng chuông dưới đáy sông, một chiếc chìa khóa cũ và người cha mất tích từ mười năm trước.'],
  2: ['Tiên hiệp','Từ một thị trấn làm gốm nhỏ bé, thiếu niên Trần Bình An bước vào thế giới rộng lớn của kiếm khách và tiên nhân.'],
  3: ['Truyện ngắn','Bức thư đầu tiên bà ngoại gửi cho tôi là một chiếc phong bì rỗng.'],
  4: ['Truyện ngắn','Sáu tháng qua, đêm nào người khách ấy cũng ngủ quên trên chuyến xe cuối.']
}
const norm = s => String(s).normalize('NFD').replace(/\p{M}/gu,'').toLowerCase().replaceAll('đ','d')
const chapterLink = c => api === 'demo' && id !== 2 ? '/test/ben-ke/#book/' + id : '/truyen/' + id + '/chuong/' + c.id
const sourceNumber = c => Number(/^chương\s*([0-9]+)(?:[\s:·.\-–]|$)/i.exec(c.title)?.[1] || c.id)
const chapterLabel = c => /^chương\s*\d/i.test(c.title) ? c.title : 'Chương ' + num.format(c.id) + ' · ' + c.title
const el = (tag, text) => {
  const node = document.createElement(tag)
  if(text !== undefined) node.textContent = text
  return node
}
function error(message){
  const box = $('#page-state')
  const link = el('a','Về thư viện')
  link.href = '/thu-vien'
  box.replaceChildren(el('p',message),link)
}
async function getBook(){
  if(api === 'demo'){
    if(id === 2){
      const index=await fetch('/novel/kiem-lai-toc.json')
      return index.ok ? index.json() : null
    }
    const res = await fetch('/stories.json')
    if(!res.ok) throw Error('load')
    return (await res.json()).find(item=>item.id===id)
  }
  const catalogUrl=document.documentElement.dataset.catalogLive==='true' ? api+'/api/library' : '/_local/library-preview'
  const url=sourceKey ? catalogUrl+'/'+sourceKey : api + '/api/books/' + id
  const res = await fetch(url,{cache:'no-cache'})
  if(res.status===404)return null
  if(!res.ok)throw Error('load')
  return res.json()
}
function showBook(book){
  if(sourceKey&&book.canonicalId){location.replace('/truyen/'+book.canonicalId+location.search+location.hash);return}
  const title = book.title, author = book.author || 'Chưa rõ tác giả'
  const chapters = book.chapters.filter(c=>Number.isSafeInteger(c.id)&&c.id>0).sort((a,b)=>a.id-b.id)
  document.title = title + ' · Thong Thả'
  for(const selector of ['#crumb-title','#book-title']) $(selector).textContent = title
  $('#author-name').textContent = author
  const initials = author.trim().split(/\s+/).slice(0,2).map(x=>Array.from(x)[0]||'').join('')
  $('#author-avatar').textContent = initials.toLocaleUpperCase('vi')
  $('#book-count').textContent = num.format(chapters.length)
  $('#toc-count').textContent = '· ' + num.format(chapters.length) + ' chương'
  const meta = known[id] || []
  const synopsis=$('#synopsis')
  const pending=sourceKey&&book.descriptionState==='pending'
  synopsis.textContent=editorialSynopsis[sourceKey]||book.description||meta[1]||(pending?'Đang bổ sung giới thiệu từ nguồn.':
    book.descriptionState==='gone'?'Hiện không mở được trang giới thiệu ở nguồn.':
    sourceKey&&book.descriptionState==='missing'?'Nguồn không có giới thiệu cho truyện này.':'Truyện này chưa có giới thiệu.')
  const tags = ['Truyện chữ',book.genre || meta[0],book.status,...(book.tags||"").split(",").map(tag=>tag.trim()),chapters.some(c=>c.audio) ? 'Có audio' : null].filter(Boolean)
  $('#book-tags').replaceChildren(...tags.map(tag=>el('li',tag)))
  $('.cover span').textContent = Array.from(title.trim())[0] || 'T'
  if(book.cover || book.hasCover || id===2){
    const img = el('img')
    img.alt = ''
    img.decoding = 'async'
    img.addEventListener('error',()=>img.remove(),{once:true})
    img.referrerPolicy = 'no-referrer'
    img.src = book.cover || (book.hasCover ? api + '/api/books/' + id + '/cover' : '/kiem.png')
    $('#book-cover').append(img)
  }
  if(chapters.length){
    $('#read-first').href = chapterLink(chapters[0])
    $('#read-first').hidden = false
    const latest = $('#latest a')
    latest.href = chapterLink(chapters.at(-1))
    latest.textContent = chapterLabel(chapters.at(-1))
    $('#latest').hidden = false
  }
  wireCatalog(chapters)
  $('#page-state').hidden = true
  $('#novel').hidden = false
  if(location.hash === '#muc-luc') $('#muc-luc').scrollIntoView()
}
function wireCatalog(chapters){
  const search = $('#chapter-search'), reverse = $('#reverse'), root = $('#chapter-groups')
  let descending = false
  const draw = ()=>{
    const q = norm(search.value.trim())
    const exactNumber = /^\d+$/.test(q) ? Number(q) : null
    const matches = c => exactNumber === null ? norm(c.title).includes(q) : sourceNumber(c) === exactNumber
    let visible = q ? chapters.filter(matches) : chapters
    if(!visible.length && exactNumber!==null)visible=chapters.filter(c=>c.id===exactNumber)
    if(descending)visible=visible.toReversed()
    if(!visible.length){
      root.replaceChildren(el('p',q?'Không tìm thấy chương phù hợp.':'Truyện này chưa có chương.'))
      return
    }
    const fragment = document.createDocumentFragment()
    for(let offset=0;offset<visible.length;offset+=96){
      const batch = visible.slice(offset,offset+96)
      const first = batch[0], last = batch.at(-1), group = el('details')
      group.className = 'chapter-group'
      group.open = offset===0
      const summary = el('summary',q?'Kết quả tìm kiếm · '+num.format(visible.length)+' chương':first.id===last.id?'Danh sách chương':'Chương '+num.format(first.id)+' – '+num.format(last.id)+' · '+batch.length+' chương')
      const list = el('ul')
      list.className = 'chapters'
      for(const c of batch){
        const item = el('li'), link = el('a',chapterLabel(c))
        link.href = chapterLink(c)
        if(c.quality==='placeholder') link.textContent+=' · Thiếu nội dung'
        link.title = link.textContent
        item.append(link)
        list.append(item)
      }
      group.append(summary,list)
      fragment.append(group)
    }
    root.replaceChildren(fragment)
  }
  $('#toc-tools').hidden = chapters.length<2
  search.addEventListener('input',draw)
  reverse.addEventListener('click',()=>{
    descending=!descending
    reverse.setAttribute('aria-pressed',String(descending))
    reverse.textContent=descending?'Thứ tự ↓':'Thứ tự ↑'
    draw()
  })
  draw()
}
$('#share').addEventListener('click',async ()=>{
  try{
    await navigator.clipboard.writeText(location.origin + '/truyen/' + (sourceKey||id))
    $('#share-state').classList.remove('sr')
    $('#share-state').textContent='Đã sao chép liên kết'
  }catch{
    $('#share-state').classList.remove('sr')
    $('#share-state').textContent='Bạn có thể sao chép địa chỉ trên thanh trình duyệt.'
  }
})
if(!sourceKey&&(!Number.isSafeInteger(id)||id<1))error('Không tìm thấy truyện.')
else getBook().then(book=>book?showBook(book):error('Không tìm thấy truyện.')).catch(()=>error('Chưa tải được thông tin truyện.'))
