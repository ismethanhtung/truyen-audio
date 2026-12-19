const icon=(path)=>'<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">'+path+'</svg>'
const chevron=icon('<path d="m9 5 7 7-7 7"/>')
const listenIcon=icon('<path d="M3 14v-2a9 9 0 0 1 18 0v2M3 14h4v5H5a2 2 0 0 1-2-2zm18 0h-4v5h2a2 2 0 0 0 2-2z"/>')
const shelfIcon=icon('<path d="M6 4h12v16l-6-4-6 4z"/>')
const booksIcon=icon('<path d="M4 4h4v16H4zm7 0h3v16h-3zm5 2 3-1 4 14-3 1z"/>')
const rays='<svg class="rays" width="26" height="27" viewBox="0 0 26 27" aria-hidden="true"><path fill="none" stroke="currentColor" stroke-width=".75" d="M1 26 9 1M1 26 13 3M1 26 17 6M1 26 21 9M1 26 23 14M1 26 25 19M1 26 26 24"/></svg>'

export function renderHome({ordered,slide,rankPage,recent,book,last,href,demo,esc,kind,hasAudio,jacket}){
 const sample=ordered.find(hasAudio), episode=sample?.chapters.find(c=>c.audio)
 const slides=ordered.slice(0,3)
 const featured=slides[slide]||slides[0]
 const active=slides.indexOf(featured)
 const headlines={
   2:['Mở trang truyện,','bước vào giang hồ.','Kiếm Lai · Từ một làng gốm nhỏ đến cả trời giang hồ.'],
   1:['Sông có tiếng,','đêm có chuyện.','Tiếng chuông dưới lòng sông · Nghe chương đầu.'],
   3:['Một lá thư,','cả một mùa nhớ.','Mở truyện và đọc lại những điều chưa kịp nói.']
 }
 const [lead,line,desc]=headlines[featured?.id]||[featured?.title||'Thong Thả','','Thư viện đọc và nghe truyện']
 const dots=slides.length>1?'<div class="banner-dots" role="group" aria-label="Chọn truyện nổi bật">'+slides.map((b,i)=>'<button data-slide="'+i+'" aria-pressed="'+(i===active)+'" aria-label="'+esc(b.title)+'"><span></span></button>').join('')+'</div>':''
 const quickLink=(tag,title,subtitle,attrs)=>'<'+tag+' class="quick-link" '+attrs+'><span><strong>'+title+'</strong><small>'+subtitle+'</small></span>'+chevron+'</'+tag+'>'
 const pages=Math.ceil(ordered.length/9)
 const page=Math.min(rankPage,pages-1)
 const picks=ordered.slice(page*9,page*9+9)
 const pager=pages<2?'':'<div class="rank-pages">'+Array.from({length:pages},(_,i)=>
   `<button data-rank-page="${i}" aria-label="Trang tuyển chọn ${i+1}" aria-pressed="${page===i}">${i+1}</button>`
 ).join('')+'</div>'
 const ranks=picks.map((b,i)=>'<li><a href="#book/'+b.id+'"><span class="rank-number" aria-hidden="true">'+String(page*9+i+1).padStart(2,'0')+'</span><span class="rank-copy"><strong>'+esc(b.title)+'</strong><small>'+esc(kind(b))+(hasAudio(b)?' <i aria-label="Có audio">'+listenIcon+'</i>':'')+'</small></span>'+jacket(b)+'</a></li>').join('')
 const chapterList=ordered.filter(b=>b.chapters.length)
 const chapters=chapterList.slice(0,7).map(b=>{
   const c=b.chapters.at(-1)
   const label=/\p{Script=Han}/u.test(c.title)?'Chương '+(c.seq??c.id):c.title
   return '<li><a href="'+(demo&&!b.mock?'#book/'+b.id:href(b,c))+'"><span><strong>'+esc(label)+'</strong><small>'+esc(b.title)+'</small></span>'+chevron+'</a></li>'
 }).join('')
 const authors=[...new Set(ordered.map(b=>b.author).filter(Boolean))]
 const writers=authors.map(name=>{
   const titles=ordered.filter(b=>b.author===name)
   return `<button data-author="${esc(name)}"><b>${esc(name.slice(0,1))}</b>
     <span><strong>${esc(name)}</strong><small>${esc(titles[0].title)}</small></span></button>`
 }).join('')
 const genres=[...new Set(ordered.map(kind))]
 const rail='<aside class="home-rail" aria-label="Truy cập nhanh"><a href="#library">'+booksIcon+'<span>Thư viện</span></a><a href="#audio">'+listenIcon+'<span>Nghe truyện</span></a><a href="#shelf">'+shelfIcon+'<span>Tủ truyện</span></a></aside>'
 return '<section class="fan-banner" data-tone="'+Math.max(active,0)+'" aria-labelledby="hero-title">'+'<div class="banner-art" aria-hidden="true"></div>'+'<div class="fan-inner banner-inner"><a href="#book/'+featured.id+'" class="banner-feature"><h1 id="hero-title">'+esc(lead)+(line?'<em>'+esc(line)+'</em>':'')+'</h1><p>'+esc(desc)+'</p></a></div>'+dots+'</section>'+
 '<nav class="quick-band" aria-label="Lối tắt"><div class="fan-inner quick-inner">'+quickLink('a','Thư viện truyện','Tìm truyện theo tên và thể loại','href="#library"')+(episode?quickLink('button','Nghe thử','Nghe chương đầu với giọng đọc','data-play="'+sample.id+'" data-page="'+episode.id+'"'):quickLink('a','Truyện audio','Khám phá truyện có giọng đọc','href="#audio"'))+quickLink('a','Tủ truyện','Truyện đã lưu và lịch sử đọc','href="#shelf"')+'</div></nav>'+
 `<div class="muye-home" id="picks">
   <div class="muye-home-recommend-block">
     <section class="muye-home-block muye-home-top-rank">
       <h2 class="muye-home-block-title">Truyện tuyển chọn</h2>
       <p class="muye-home-top-rank-desc">Gợi ý đọc và nghe từ Thong Thả</p>
       <ol class="muye-home-top-rank-list-wrap rank-list">${ranks}</ol>${pager}
     </section>
     <aside class="muye-home-news-block chapter-news">
       <h2 class="muye-home-block-title">Chương mới nhất ${rays}</h2>
       <div class="muye-home-news-content"><ul>${chapters}</ul><a href="#library">Xem thư viện ›</a></div>
     </aside>
   </div>
   <section class="muye-home-write-block">
     <div class="writer-list-current"><h2 class="muye-home-block-title">Tác giả và tác phẩm</h2>
       <div class="author-wrapper writers">${writers}</div>
     </div>
   </section>
 </div>
 <div class="muye-bottom">
   <div class="muye-bottom-choiceness-block">
     <div class="muye-bottom-choiceness">
       ${[['Truyện đọc','#library',ordered],['Truyện nghe','#audio',ordered.filter(hasAudio)]].filter(([, ,list])=>list.length).map(([title,url,list])=>
         `<section><h2><a href="${url}">${title} ›</a></h2><div class="choice-books">${list.slice(0,3).map(b=>`<a href="#book/${b.id}">${jacket(b)}<strong>${esc(b.title)}</strong></a>`).join('')}</div></section>`
       ).join('')}
     </div>
   </div>
   <section class="muye-bottom-rank-wrapper"><h2>Khám phá thư viện</h2>
     ${genres.map(g=>`<a class="genre-link" href="#library/${encodeURIComponent(g)}">${esc(g)}</a>`).join('')}
   </section>
   ${recent.length?`<section class="muye-bottom-rank-wrapper"><h2>Đọc tiếp</h2>${recent.map(x=>`<a class="genre-link" href="${href(book(x.story),last(book(x.story)))}">${esc(book(x.story).title)}</a>`).join('')}</section>`:''}
 </div>`+rail
}
