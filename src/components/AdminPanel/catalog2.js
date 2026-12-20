;(()=>{
  const num=n=>Number(n||0).toLocaleString('vi-VN')
  const labels={ready:'Chưa chạy',running:'Đang đồng bộ',paused:'Tạm dừng',finished:'Đã xong'}
  let page=1,last=1,turn=0,timer,typing
  function cell(row,text,cls){
    const td=document.createElement('td')
    if(cls)td.className=cls
    if(text)td.textContent=text
    row.append(td)
    return td
  }
  function allowed(raw,hosts){
    try{const url=new URL(raw);if(url.protocol==='https:'&&!url.port&&!url.username&&!url.password&&hosts.includes(url.hostname))return url.href}catch{}
    return ''
  }
  function show(data){
    const {counts,progress,items,sections,synopses}=data
    page=data.page
    last=data.pages
    if(el('c2Section').options.length===1)
      for(const [key,name] of Object.entries(sections))if(key!=='all')el('c2Section').add(new Option(name,key))
    el('c2Count').textContent=num(counts.n)
    el('c2Covers').textContent=num(counts.covers)
    el('c2Size').textContent=counts.txt_mb==null?'–':
      new Intl.NumberFormat('vi-VN',{maximumFractionDigits:2}).format(counts.txt_mb)+' MB'
    const unknown=Number(counts.n)-Number(counts.sized)
    el('c2SizeNote').textContent=unknown>0?'Theo nguồn · '+num(unknown)+' truyện chưa rõ dung lượng':'Theo nguồn · Chưa tải'
    el('c2Progress').textContent=progress?.source_pages?num(progress.next_page-1)+' / '+num(progress.source_pages):'–'
    el('c2State').textContent=labels[progress?.state]||'Chưa chạy'
    const synopsisState={waiting:'chờ xong danh mục',running:'đang bổ sung',finished:'đã kiểm tra xong',paused:'tạm dừng'}
    const synopsisInfo=synopses?'Giới thiệu: '+num(synopses.saved)+' / '+num(counts.n)+' truyện · '+(synopsisState[synopses.state]||'chưa chạy'):''
    el('c2Message').textContent=[progress?.note||'Chỉ metadata · Bìa hiển thị từ nguồn.',synopsisInfo].filter(Boolean).join(' | ')
    el('c2Message').title=synopses?.note||''
    el('c2PageInfo').textContent='Trang '+num(page)+' / '+num(last)+' · '+num(data.total)+' kết quả'
    el('c2Prev').disabled=page<=1
    el('c2Next').disabled=page>=last
    el('c2Rows').replaceChildren(...items.map(book=>{
      const row=document.createElement('tr')
      const thumb=cell(row,'','c2-thumb')
      const imgUrl=allowed(book.cover_url,['img.txt80.cc','www.txt80.cc'])
      if(imgUrl){
        const img=document.createElement('img')
        img.alt=''
        img.width=24
        img.height=31
        img.loading='lazy'
        img.referrerPolicy='no-referrer'
        img.onerror=()=>{thumb.textContent='–'}
        img.src=imgUrl
        thumb.append(img)
      }else thumb.textContent='–'
      const title=cell(row,'','c2-book')
      const name=document.createElement('a')
      name.textContent=book.title
      name.title=book.title
      const source=allowed(book.source_url,['www.txt80.cc','txt80.cc'])
      if(source){name.href=source;name.target='_blank';name.rel='noopener noreferrer'}
      const original=document.createElement('small')
      original.lang='zh'
      original.textContent=book.original_title
      original.title=book.source_id+' · '+book.original_title
      title.append(name,original)
      const author=cell(row,book.author||'–','c2-author')
      author.title=[book.author,book.original_author].filter(Boolean).join(' · ')
      cell(row,sections[book.section]||'–')
      const status=document.createElement('span')
      status.className='c2-badge'
      status.textContent=book.status
      status.title=book.source_status||'Nhãn từ nguồn, chưa kiểm tra TXT'
      cell(row).append(status)
      cell(row,book.file_size||'–','c2-nowrap')
      cell(row,book.source_date||'–','c2-nowrap')
      const saved=cell(row,book.story?'':'Chỉ metadata','c2-nowrap')
      if(book.story){
        const link=document.createElement('a')
        link.href='/truyen/'+Number(book.story)
        link.textContent='Đã nhập'
        saved.append(link)
      }
      return row
    }))
    if(!items.length){
      const row=document.createElement('tr')
      const empty=cell(row,'Không có truyện khớp bộ lọc.','c2-empty')
      empty.colSpan=8
      el('c2Rows').append(row)
    }
  }
  async function read(target=page,quiet=false){
    clearTimeout(timer)
    if(el('catalog2').hidden)return
    const current=++turn
    if(!quiet)el('c2Message').textContent='Đang đọc danh mục trên EC2…'
    el('c2Reload').disabled=true
    try{
      const data={page:target,query:el('c2Query').value,section:el('c2Section').value,status:el('c2Status').value,limit:Number(el('c2Limit').value)}
      const value=await (await post('catalog2/list',data)).json()
      if(current===turn)show(value)
    }catch(e){if(current===turn)el('c2Message').textContent=e.message}
    finally{
      if(current===turn){
        el('c2Reload').disabled=false
        timer=setTimeout(()=>read(page,true),15000)
      }
    }
  }
  el('c2Prev').onclick=()=>read(Math.max(1,page-1))
  el('c2Next').onclick=()=>read(Math.min(last,page+1))
  el('c2Reload').onclick=()=>read()
  for(const id of ['c2Section','c2Status','c2Limit'])el(id).onchange=()=>read(1)
  el('c2Query').oninput=()=>{
    clearTimeout(typing)
    clearTimeout(timer)
    turn++
    typing=setTimeout(()=>read(1),260)
  }
  addEventListener('studio:catalog2',()=>read())
})()
