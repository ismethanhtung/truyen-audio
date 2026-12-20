import {getBooks,total,coverUrl} from '/shared/catalog.js'
/* ============================================================
   Fanqie Novel homepage clone — interactions
   Dữ liệu: window.FQ_DATA (data.js), ảnh & font: assets/
   ============================================================ */
(function () {
  'use strict';

  var DATA = window.FQ_DATA;
  if (!DATA) return;

  var $ = function (sel, root) { return (root || document).querySelector(sel); };
  var $$ = function (sel, root) { return Array.prototype.slice.call((root || document).querySelectorAll(sel)); };
  var esc = function (s) {
    return String(s == null ? '' : s).replace(/[&<>"']/g, function (c) {
      return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c];
    });
  };
  var pad2 = function (n) { return (n < 10 ? '0' : '') + n; };
  var raf = window.requestAnimationFrame || function (fn) { return setTimeout(fn, 16); };

  var CHEVRON = '<svg width="7" height="12" viewBox="0 0 7 12" fill="none" xmlns="http://www.w3.org/2000/svg">' +
    '<path d="M1 1L6 6.0003L1 11" stroke="black" stroke-opacity="0.8" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg>';

  /* ============================================================
     HEADER
     ============================================================ */
  var header = $('#siteHeader');
  var lastScrolled = null;
  var syncHeader = function () {
    var scrolled = (window.pageYOffset || document.documentElement.scrollTop || 0) > 0;
    if (scrolled !== lastScrolled) {
      lastScrolled = scrolled;
      header.classList.toggle('scrolled', scrolled);
    }
  };

  /* ============================================================
     HERO BANNER (fade carousel)
     ============================================================ */
  function initBanner() {
    var banner = $('#banner');
    var slidesEl = $('#bannerSlides');
    var indEl = $('#bannerIndicators');
    if (!banner || !slidesEl || !indEl) return;
    var banners = DATA.banners || [];
    if (!banners.length) return;

    var startIdx = 2; // homepage opens on the "聚力成书 执笔同行" campaign slide
    slidesEl.innerHTML = banners.map(function (b, i) {
      return '<a class="banner-slide' + (i === startIdx ? ' active' : '') + '" href="' + esc(b.href || '#') + '" data-i="' + i + '">' +
        '<img src="' + esc(b.img) + '" alt="Sự kiện Thong Thả ' + (i + 1) + '"></a>';
    }).join('');
    indEl.innerHTML = banners.map(function (_, i) {
      return '<li class="' + (i === startIdx ? 'active' : '') + '" data-i="' + i + '"></li>';
    }).join('');
    // banner links are placeholders in the dataset
    slidesEl.addEventListener('click', function (e) {
      var a = e.target.closest('.banner-slide');
      if (a && (!a.getAttribute('href') || a.getAttribute('href') === '#')) e.preventDefault();
    });

    var slides = $$('.banner-slide', slidesEl);
    var dots = $$('li', indEl);
    var cur = startIdx;
    var timer = null;

    function setActive(i) {
      cur = (i + slides.length) % slides.length;
      slides.forEach(function (el, k) { el.classList.toggle('active', k === cur); });
      dots.forEach(function (el, k) { el.classList.toggle('active', k === cur); });
    }
    function start() {
      stop();
      if (banner.matches(':hover')) return;
      timer = setInterval(function () { setActive(cur + 1); }, 5000);
    }
    function stop() { if (timer) { clearInterval(timer); timer = null; } }

    indEl.addEventListener('click', function (e) {
      var li = e.target.closest('li');
      if (!li) return;
      setActive(parseInt(li.getAttribute('data-i'), 10) || 0);
      start();
    });
    banner.addEventListener('mouseenter', stop);
    banner.addEventListener('mouseleave', start);
    document.addEventListener('visibilitychange', function () {
      if (document.hidden) stop(); else start();
    });
    start();
  }

  /* ============================================================
     NOTICE BAR
     ============================================================ */
  function initNotice() {
    var el = $('#noticeBar');
    if (!el) return;
    el.innerHTML = (DATA.notices || []).map(function (n) {
      return '<a class="home-link-item" href="' + esc(n.href || '#') + '" target="_blank" rel="noopener">' +
        '<div class="home-link-item-container">' +
          '<div class="home-link-item-left">' +
            '<div class="home-link-item-left-text">' +
              '<div class="home-link-item-left-text-title">' + esc(n.title) + '</div>' +
              '<div class="home-link-item-left-text-content">' + esc(n.desc) + '</div>' +
            '</div>' +
          '</div>' +
          '<div class="home-link-item-right">' +
            '<svg width="7" height="12" viewBox="0 0 7 12" fill="none" xmlns="http://www.w3.org/2000/svg">' +
              '<path d="M1 1L6 6.0003L1 11" stroke="#222" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"/>' +
            '</svg>' +
          '</div>' +
        '</div>' +
      '</a>';
    }).join('');
  }

  /* ============================================================
     TOP RANK (4-page carousel)
     ============================================================ */
  async function initTopRank() {
    var root = $('#topRankList');
    var track = $('#topRankTrack');
    var dotsEl = $('#topRankIndicators');
    var prevBtn = $('#topRankPrev');
    var nextBtn = $('#topRankNext');
    if (!root || !track) return;
    const pages = []
    try {
      const books = await getBooks()
      books.forEach((book,i) => {
        if (i % 9 === 0) pages.push([])
        pages.at(-1).push({
          idx: String(i+1).padStart(2,'0'),
          name: book.title,
          cate: book.id === 2 ? 'Tiên hiệp · ' + total(book).toLocaleString('vi-VN') + ' chương' : total(book).toLocaleString('vi-VN') + ' chương · ' + book.author,
          cover: coverUrl(book),
          href: '/truyen/'+book.id
        })
      })
    } catch {
      pages.push([DATA.topRank[0][0]])
    }
    if (!pages.length) return;

    track.innerHTML = pages.map(function (page) {
      return '<div class="muye-home-top-rank-list-wrap">' + page.map(function (b) {
        var n = parseInt(b.idx, 10) || 0;
        var cls = n >= 1 && n <= 3 ? ' muye-home-top-rank-list-item-' + n : '';
        var tag = b.href ? 'a' : 'div';
        return '<' + tag + (b.href ? ' href="' + esc(b.href) + '"' : '') + ' class="muye-home-top-rank-list-item' + cls + '">' +
          '<div class="muye-home-top-rank-list-item-content">' +
            '<span class="muye-home-top-rank-list-item-idx">' + esc(b.idx) + '</span>' +
            '<div class="muye-home-top-rank-list-item-info">' +
              '<div class="muye-home-top-rank-list-item-info-name">' + esc(b.name) + '</div>' +
              '<p class="muye-home-top-rank-list-item-info-cate">' + esc(b.cate) + '</p>' +
            '</div>' +
            '<div class="muye-home-top-rank-list-item-cover">' +
              (b.cover ? '<img src="' + esc(b.cover) + '" alt="' + esc(b.name) + '">' :
                '<span class="book-initial">'+esc(b.name[0])+'</span>') +
            '</div>' +
          '</div>' +
        '</' + tag + '>';
      }).join('') + '</div>';
    }).join('');

    if (pages.length === 1) return
    dotsEl.innerHTML = pages.map(function (_, i) {
      return '<li class="' + (i === 0 ? 'active' : '') + '" data-i="' + i + '"></li>';
    }).join('');

    var dots = $$('li', dotsEl);
    var cur = 0;
    var timer = null;

    function update() {
      track.style.transition = '';
      track.style.transform = 'translateX(-' + (cur * 100) + '%)';
      dots.forEach(function (d, i) { d.classList.toggle('active', i === cur); });
      prevBtn.classList.toggle('is-hidden', cur === 0);
      nextBtn.classList.toggle('is-hidden', cur === pages.length - 1);
    }
    function go(n) {
      cur = (n + pages.length) % pages.length;
      update();
    }
    function start() { stop(); timer = setInterval(function () { go(cur + 1); }, 5000); }
    function stop() { if (timer) { clearInterval(timer); timer = null; } }

    prevBtn.addEventListener('click', function () { go(cur - 1); start(); });
    nextBtn.addEventListener('click', function () { go(cur + 1); start(); });
    dotsEl.addEventListener('click', function (e) {
      var li = e.target.closest('li');
      if (!li) return;
      go(parseInt(li.getAttribute('data-i'), 10) || 0);
      start();
    });
    root.addEventListener('mouseenter', stop);
    root.addEventListener('mouseleave', start);
    update();
    start();
  }

  /* ============================================================
     NEWS
     ============================================================ */
  function initNews() {
    var el = $('#newsList');
    if (!el) return;
    el.innerHTML = (DATA.news || []).map(function (title) {
      return '<div class="muye-home-news-content-item">' +
        '<div class="muye-home-news-content-item-text">' +
          '<div class="muye-home-news-content-item-text-title" title="' + esc(title) + '">' + esc(title) + '</div>' +
          '<div class="home-icon">' + CHEVRON + '</div>' +
        '</div>' +
      '</div>';
    }).join('');
  }

  /* ============================================================
     AUTHORS (paged carousel)
     ============================================================ */
  function initAuthors() {
    var wrapper = $('#authorWrapper');
    if (!wrapper) return;
    var prevBtn = $('#authorPrev');
    var nextBtn = $('#authorNext');
    var maskLeft = $('#authorMaskLeft');
    var authors = DATA.authors || [];
    if (!authors.length) return;

    wrapper.innerHTML = authors.map(function (a) {
      var cls = a.cls === 'diantang' ? 'wrapper-item-diantang' : 'wrapper-item-jinfan';
      return '<div class="wrapper-item ' + cls + '">' +
        '<div class="avatar"><img src="' + esc(a.avatar) + '" alt="' + esc(a.name) + '"></div>' +
        '<div class="bottom">' +
          '<div class="title">' + esc(a.name) + '</div>' +
          '<div class="level">' + esc(a.level) + '</div>' +
          '<div class="desc">' + esc(a.desc) + '</div>' +
        '</div>' +
      '</div>';
    }).join('');

    var ITEM_W = 155, GAP = 20, PER_PAGE = 7, VIEW_W = 1300;
    var pitch = ITEM_W + GAP;
    var totalW = authors.length * ITEM_W + (authors.length - 1) * GAP;
    var maxShift = Math.max(0, totalW - VIEW_W);
    var step = PER_PAGE * pitch;
    var maxPage = Math.ceil(Math.max(0, authors.length - PER_PAGE) / PER_PAGE);
    var page = 0;

    function shiftOf(p) { return Math.min(p * step, maxShift); }
    function update() {
      var shift = shiftOf(page);
      wrapper.style.transform = 'translateX(-' + shift + 'px)';
      prevBtn.classList.toggle('is-hidden', page <= 0);
      nextBtn.classList.toggle('is-hidden', shift >= maxShift - 0.5 || page >= maxPage);
      maskLeft.classList.toggle('visible', page > 0);
    }
    prevBtn.addEventListener('click', function () {
      if (page > 0) { page -= 1; update(); }
    });
    nextBtn.addEventListener('click', function () {
      if (page < maxPage) { page += 1; update(); }
    });
    update();
  }

  /* ============================================================
     CHOICENESS (male / female expand-collapse)
     ============================================================ */
  function initChoiceness() {
    var root = $('#choiceness');
    var content = $('#choiceContent');
    var toggle = $('#choiceToggle');
    if (!root || !content) return;

    function panel(gender) {
      var data = DATA.choice[gender];
      var items = data.books.map(function (b) {
        return '<div class="muye-bottom-choiceness-item">' +
          '<div class="muye-bottom-choiceness-cover"><img src="' + esc(b.cover) + '" alt="' + esc(b.title) + '"></div>' +
          '<div class="gender-text book-text">' +
            '<h3 class="title">' + esc(b.title) + '</h3>' +
            '<h4 class="author">' + esc(b.author) + '</h4>' +
          '</div>' +
        '</div>';
      }).join('');
      return '<div class="muye-bottom-choiceness-main ' + gender + '">' +
        '<h2 class="muye-bottom-choiceness-title ' + gender + '">' + esc(data.title) + '</h2>' +
        '<div class="muye-bottom-choiceness-list">' + items + '</div>' +
      '</div>';
    }
    content.innerHTML = '<div class="wrapper">' + panel('male') + panel('female') + '</div>';

    if (toggle) {
      toggle.addEventListener('click', function () {
        var collapsed = root.classList.contains('left-collapse');
        root.classList.toggle('left-collapse', !collapsed);
        root.classList.toggle('left-expand', collapsed);
        // original swaps the arrow direction (pre <-> next) with the panel
        toggle.classList.toggle('next', !collapsed);
        toggle.classList.toggle('pre', collapsed);
      });
    }
  }

  /* ============================================================
     RANK (gender tabs + category pills + card carousel)
     ============================================================ */
  function initRank() {
    var tabsEl = $('#rankTabs');
    var pillsEl = $('#rankPills');
    var track = $('#rankTrack');
    var prevBtn = $('#rankPrev');
    var nextBtn = $('#rankNext');
    if (!tabsEl || !pillsEl || !track) return;

    var PITCH = 982 + 240; // view item width + margin-right
    var state = { gender: 'male', idx: 0 };
    var list = [];

    function catsOf(gender) {
      return (DATA.cats || []).filter(function (c) { return c.g === gender; });
    }
    function renderTabs() {
      tabsEl.innerHTML = [
        { g: 'male', label: 'Bảng xếp hạng Nam' },
        { g: 'female', label: 'Bảng xếp hạng Nữ' }
      ].map(function (t) {
        return '<div class="muye-tab-item' + (state.gender === t.g ? ' selected' : '') + '" data-g="' + t.g + '">' + t.label + '</div>';
      }).join('');
    }
    function rankCard(cat, mold) {
      var title = cat.name + (mold === 'read' ? '·Bảng Đọc' : '·Truyện Mới');
      var books = (mold === 'read' ? cat.read : cat.new) || [];
      var rows = books.map(function (b, i) {
        var name = b[0], author = b[1], desc = b[2], cover = b[3], diff = b[4] || 0;
        var no = pad2(i + 1);
        if (i === 0) {
          return '<div class="rank-item rank-item-active has-border">' +
            '<div class="rank-index order-01">01</div>' +
            '<div class="rank-text book-text">' +
              '<div class="rank-text-left">' +
                '<h3 class="title font-DNMrHsV173Pd4pgy">' + esc(name) + '</h3>' +
                '<div class="author font-DNMrHsV173Pd4pgy">' + esc(author) + '</div>' +
                '<div class="desc font-DNMrHsV173Pd4pgy">' + esc(desc) + '</div>' +
              '</div>' +
            '</div>' +
            '<div class="muye-book-cover rank-cover is-book has-hover">' +
              '<div class="book-cover">' + (cover ? '<img src="' + esc(cover) + '" alt="' + esc(name) + '">' : '') + '</div>' +
            '</div>' +
          '</div>';
        }
        var change = '-';
        if (diff > 0) change = '<i class="up"></i><span>' + diff + '</span>';
        else if (diff < 0) change = '<i class="down"></i><span>' + Math.abs(diff) + '</span>';
        return '<div class="rank-item rank-item has-border">' +
          '<div class="rank-index order-' + no + '">' + no + '</div>' +
          '<div class="rank-text">' +
            '<h3 class="title font-DNMrHsV173Pd4pgy">' + esc(name) + '</h3>' +
            '<div class="rank-text-change">' + change + '</div>' +
          '</div>' +
        '</div>';
      }).join('');

      return '<div class="muye-bottom-rank-content-block ' + mold + '">' +
        '<div class="muye-bottom-rank-content-header">' +
          '<a href="javascript:void(0)">' +
            '<span>' + esc(title) + '</span>' +
            '<div class="home-icon">' + CHEVRON + '</div>' +
          '</a>' +
          '<p>Chỉ hiển thị tác phẩm gốc，Số liệu cập nhật đến12-17 24:00</p>' +
        '</div>' +
        '<div class="muye-bottom-rank-content-main rank-main">' + rows + '</div>' +
      '</div>';
    }
    function renderPills() {
      pillsEl.innerHTML = list.map(function (c, i) {
        return '<div class="muye-category-item' + (i === state.idx ? ' selected' : '') + '" data-i="' + i + '">' + esc(c.name) + '</div>';
      }).join('');
    }
    function renderTrack() {
      track.innerHTML = list.map(function (c) {
        return '<div class="muye-bottom-rank-view-item">' + rankCard(c, 'read') + rankCard(c, 'new') + '</div>';
      }).join('');
    }
    function updateArrows() {
      prevBtn.classList.toggle('disabled', state.idx <= 0);
      nextBtn.classList.toggle('disabled', state.idx >= list.length - 1);
    }
    function applyTransform(animate) {
      if (!animate) track.style.transition = 'none';
      track.style.transform = 'translateX(-' + (state.idx * PITCH) + 'px)';
      if (!animate) {
        // force style flush then restore the CSS transition
        void track.offsetWidth;
        track.style.transition = '';
      }
    }
    function scrollPillToView() {
      var el = pillsEl.children[state.idx];
      if (!el) return;
      // only scroll when the selected pill is outside the visible row
      var left = el.offsetLeft - pillsEl.offsetLeft;
      var right = left + el.offsetWidth;
      var viewL = pillsEl.scrollLeft;
      var viewR = viewL + pillsEl.clientWidth;
      if (left < viewL + 100) {
        pillsEl.scrollTo && pillsEl.scrollTo({ left: Math.max(0, left - 100), behavior: 'smooth' });
      } else if (right > viewR - 100) {
        pillsEl.scrollTo && pillsEl.scrollTo({ left: right - pillsEl.clientWidth + 100, behavior: 'smooth' });
      }
    }
    function selectIndex(i, animate) {
      if (i < 0 || i >= list.length) return;
      state.idx = i;
      $$('.muye-category-item', pillsEl).forEach(function (el, k) {
        el.classList.toggle('selected', k === i);
      });
      applyTransform(animate !== false);
      updateArrows();
      scrollPillToView();
    }
    function loadGender(gender) {
      state.gender = gender;
      state.idx = 0;
      list = catsOf(gender);
      renderTabs();
      renderPills();
      renderTrack();
      applyTransform(false);
      updateArrows();
      if (pillsEl.scrollTo) pillsEl.scrollTo({ left: 0, behavior: 'auto' });
      else pillsEl.scrollLeft = 0;
    }

    tabsEl.addEventListener('click', function (e) {
      var tab = e.target.closest('.muye-tab-item');
      if (!tab) return;
      var g = tab.getAttribute('data-g');
      if (g && g !== state.gender) loadGender(g);
    });
    pillsEl.addEventListener('click', function (e) {
      var pill = e.target.closest('.muye-category-item');
      if (!pill) return;
      var i = parseInt(pill.getAttribute('data-i'), 10);
      if (isNaN(i) || i === state.idx) return;
      selectIndex(i, true);
    });
    prevBtn.addEventListener('click', function () {
      if (state.idx > 0) selectIndex(state.idx - 1, true);
    });
    nextBtn.addEventListener('click', function () {
      if (state.idx < list.length - 1) selectIndex(state.idx + 1, true);
    });

    // drag / swipe on the pill row for desktop mice
    var drag = { down: false, startX: 0, startLeft: 0, moved: false };
    pillsEl.addEventListener('mousedown', function (e) {
      drag.down = true; drag.moved = false;
      drag.startX = e.pageX; drag.startLeft = pillsEl.scrollLeft;
      pillsEl.style.cursor = 'grabbing';
    });
    window.addEventListener('mousemove', function (e) {
      if (!drag.down) return;
      var dx = e.pageX - drag.startX;
      if (Math.abs(dx) > 4) drag.moved = true;
      pillsEl.scrollLeft = drag.startLeft - dx;
    });
    window.addEventListener('mouseup', function () {
      if (!drag.down) return;
      drag.down = false;
      pillsEl.style.cursor = '';
    });
    pillsEl.addEventListener('click', function (e) {
      if (drag.moved) { e.stopPropagation(); drag.moved = false; }
    }, true);

    loadGender('male');
  }

  /* ============================================================
     COPYRIGHT MARQUEE
     ============================================================ */
  function initCopyright() {
    var el = $('#copyrightList');
    if (!el) return;
    var items = (DATA.copyright || []).map(function (c) {
      return '<div class="home-copyright-list-item"><img src="' + esc(c.img) + '" alt=""></div>';
    }).join('');
    el.innerHTML = items + items; // duplicate for a seamless loop
  }

  /* ============================================================
     PUBLISH (scroll reveal: typography <=> cover wall)
     ============================================================ */
  function initPublish() {
    var section = $('#publishSection');
    var grid = $('#pubGrid');
    if (!section || !grid) return;

    // geometry measured on the live page (books state)
    var COL_OFFSETS = [-189, -45, -165, 0, -144, -232];
    grid.innerHTML = (DATA.publish || []).map(function (it, i) {
      var col = i % 6, row = Math.floor(i / 6);
      var left = -242 + col * 312;
      var top = 42 + row * 372 + COL_OFFSETS[col];
      var delay = (0.04 + row * 0.07 + (col % 3) * 0.03 + Math.abs(COL_OFFSETS[col]) / 1400).toFixed(2);
      return '<div class="pub-item" style="left:' + left + 'px;top:' + top + 'px;--d:' + delay + 's" data-i="' + i + '">' +
        '<div class="pub-item-content"><img src="' + esc(it.img) + '" alt="' + esc(it.book) + '"></div>' +
        '<div class="pub-item-caption"><div class="pub-item-caption-inner">' +
          '<div class="cap-line-1"><span class="book">' + esc(it.book) + '</span><span class="author">' + esc(it.author || '') + '</span></div>' +
          '<div class="cap-line-2"><span class="author">Bản gốc · Xuất bản chọn lọc</span></div>' +
        '</div></div>' +
      '</div>';
    }).join('');

    var shown = null;
    function sync() {
      var vh = window.innerHeight || document.documentElement.clientHeight || 1000;
      var r = section.getBoundingClientRect();
      // reveal the cover wall once the section reaches the top of the viewport
      var show = r.top <= 0 && r.bottom >= vh * 0.55;
      if (show !== shown) {
        shown = show;
        section.classList.toggle('show-books', show);
        if (!show) grid.style.transform = '';
      }
    }

    // pointer parallax on the cover wall
    section.addEventListener('mousemove', function (e) {
      if (!section.classList.contains('show-books')) return;
      var r = section.getBoundingClientRect();
      var nx = (e.clientX - r.left) / r.width - 0.5;
      var ny = (e.clientY - r.top) / r.height - 0.5;
      grid.style.transform = 'translate3d(' + (-nx * 26).toFixed(1) + 'px,' + (-ny * 18).toFixed(1) + 'px,0) scale(1.03)';
    });
    section.addEventListener('mouseleave', function () {
      if (shown) grid.style.transform = 'translate3d(0,0,0) scale(1.03)';
    });

    window.addEventListener('resize', sync);
    window.__fqSyncPublish = sync;
    sync();
  }

  /* ============================================================
     RECENT UPDATES
     ============================================================ */
  function initUpdates() {
    var table = $('#updateTable');
    if (!table) return;
    var head = '<thead class="update-list-header"><tr>' +
      '<th class="update-item">Thể loại</th>' +
      '<th class="update-item">Tên truyện</th>' +
      '<th class="update-item">Chương mới nhất</th>' +
      '<th class="update-item">Tác giả</th>' +
      '<th class="update-item">Thời gian cập nhật</th>' +
    '</tr></thead>';
    var body = (DATA.updates || []).map(function (r) {
      return '<tr class="update-list-item has-border">' +
        '<td class="update-item">' + esc(r[0]) + '</td>' +
        '<td class="update-item can-enter book-name"><a href="javascript:void(0)">' + esc(r[1]) + '</a></td>' +
        '<td class="update-item can-enter chapter-name"><a class="update-item-chapter" href="javascript:void(0)">' + esc(r[2]) + '</a></td>' +
        '<td class="update-item can-enter author-name"><a class="update-item-author" href="javascript:void(0)">' + esc(r[3]) + '</a></td>' +
        '<td class="update-item">' + esc(r[4]) + '</td>' +
      '</tr>';
    }).join('');
    table.innerHTML = head + '<tbody>' + body + '</tbody>';
  }

  /* ============================================================
     INIT + scroll listeners
     ============================================================ */
  initBanner();
  initNotice();
  initTopRank();
  initNews();
  initAuthors();
  initChoiceness();
  initRank();
  initCopyright();
  initPublish();
  initUpdates();

  var floatBar = $('#floatBar');
  function syncFloat() {
    if (!floatBar) return;
    var doc = document.documentElement;
    var max = doc.scrollHeight - (window.innerHeight || 1000);
    var y = window.pageYOffset || doc.scrollTop || 0;
    // the original docks the floating bar absolutely once the page nears its end
    var dock = max > 200 && y >= max - 200;
    floatBar.classList.toggle('float-absolute', dock);
  }

  var ticking = false;
  function onScrollOrResize() {
    if (ticking) return;
    ticking = true;
    raf(function () {
      ticking = false;
      syncHeader();
      syncFloat();
      if (window.__fqSyncPublish) window.__fqSyncPublish();
    });
  }
  window.addEventListener('scroll', onScrollOrResize, { passive: true });
  window.addEventListener('resize', onScrollOrResize);
  syncHeader();
  syncFloat();
})();
