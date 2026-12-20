import {getBooks,total,coverUrl,genreOf,audioCount} from '/shared/catalog.js'
(function () {
  'use strict';
  var PAGE_SIZE = 18;
  var DESCRIPTIONS = {
    1: 'Một tiếng chuông dưới đáy sông, một chiếc chìa khóa cũ và người cha mất tích từ mười năm trước.',
    2: 'Từ một thị trấn làm gốm nhỏ bé, thiếu niên Trần Bình An bước vào thế giới rộng lớn của kiếm khách và tiên nhân.',
    3: 'Bức thư đầu tiên bà ngoại gửi cho tôi là một chiếc phong bì rỗng.',
    4: 'Sáu tháng qua, đêm nào người khách ấy cũng ngủ quên trên chuyến xe cuối.'
  };

  var params = new URLSearchParams(location.search);
  var state = {
    q: params.get('q') || '',
    format: params.get('format') || 'all',   // all | audio | text
    genre: params.get('genre') || 'all',
    size: params.get('size') || 'all',       // all | short | mid | long
    sort: params.get('sort') || 'pick',      // pick | chapters | az
    page: Math.max(1, Number(params.get('page')) || 1)
  };
  var books = null;
  var flags = document.documentElement.dataset;
  var unified = flags.catalogPreview === 'true' || flags.catalogLive === 'true';
  var catalogUrl = flags.catalogPreview === 'true' ? '/_local/library-preview' : flags.api + '/api/library';
  var combined = null, request = null;

  var $ = function (s) { return document.querySelector(s); };
  var esc = function (s) {
    return String(s == null ? '' : s).replace(/[&<>"']/g, function (c) {
      return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c];
    });
  };
  var norm = function (s) {
    return String(s).normalize('NFD').replace(/[\u0300-\u036f]/g, '')
      .toLowerCase().replace(/đ/g, 'd');
  };

  function hasAudio(b) { return audioCount(b)>0; }
  function hrefOf(b) {
    return '/truyen/' + b.id;
  }

  function syncUrl() {
    var p = new URLSearchParams();
    if (state.q) p.set('q', state.q);
    if (state.format !== 'all') p.set('format', state.format);
    if (state.genre !== 'all') p.set('genre', state.genre);
    if (state.size !== 'all') p.set('size', state.size);
    if (state.sort !== 'pick') p.set('sort', state.sort);
    if (state.page > 1) p.set('page', state.page);
    var qs = p.toString();
    history.replaceState(null, '', location.pathname + (qs ? '?' + qs : ''));
  }

  function pillRow(label, key, options) {
    return '<div class="lib-filter-row"><span class="lib-filter-label">' + label + '</span>' +
      '<div class="lib-filter-options" role="group" aria-label="' + label + '">' +
      options.map(function (o) {
        var active = state[key] === o[0];
        return '<button type="button" class="lib-pill' + (active ? ' is-active' : '') +
          '" data-filter="' + key + '" data-value="' + esc(o[0]) + '" aria-pressed="' + active + '">' +
          esc(o[1]) + '</button>';
      }).join('') + '</div></div>';
  }

  function renderFilters() {
    var genres = combined ? combined.genres.slice() : [];
    (books || []).forEach(function (b) {
      var g = genreOf(b);
      if (genres.indexOf(g) < 0) genres.push(g);
    });
    var formats=[['all','Tất cả'],['audio','Có audio'],['text','Chỉ đọc chữ']];
    if(unified)formats.splice(1,0,['ready','Đọc được']);
    $('#libFilters').innerHTML =
      pillRow('Hình thức','format',formats) +
      pillRow('Phân loại', 'genre', [['all', 'Tất cả']].concat(genres.map(function (g) { return [g, g]; }))) +
      pillRow('Số chương', 'size', [['all', 'Tất cả'], ['short', 'Dưới 10 chương'], ['mid', '10–100 chương'], ['long', 'Trên 100 chương']]);
    var sorts = [['pick', 'Đề cử'], ['chapters', 'Nhiều chương'], ['az', 'Tên A–Z']];
    $('#libSortTabs').innerHTML = sorts.map(function (o) {
      var active = state.sort === o[0];
      return '<button type="button" role="tab" class="lib-sort-tab' + (active ? ' is-active' : '') +
        '" data-sort="' + o[0] + '" aria-selected="' + active + '">' + o[1] + '</button>';
    }).join('');
  }

  function filtered() {
    var q = norm(state.q.trim());
    var list = (books || []).filter(function (b) {
      if (q && norm(b.title + ' ' + b.author).indexOf(q) < 0) return false;
      if (state.format === 'audio' && !hasAudio(b)) return false;
      if (state.format === 'text' && hasAudio(b)) return false;
      if (state.genre !== 'all' && genreOf(b) !== state.genre) return false;
      var n = total(b);
      if (state.size === 'short' && n >= 10) return false;
      if (state.size === 'mid' && (n < 10 || n > 100)) return false;
      if (state.size === 'long' && n <= 100) return false;
      return true;
    });
    if (state.sort === 'chapters') {
      list.sort(function (a, b) { return total(b) - total(a); });
    } else if (state.sort === 'az') {
      list.sort(function (a, b) { return a.title.localeCompare(b.title, 'vi'); });
    } else {
      list.sort(function (a, b) { return (b.id === 2) - (a.id === 2) || a.id - b.id; });
    }
    return list;
  }

  function card(b) {
    var n = total(b);
    var coverLink = b.cover || coverUrl(b);
    var cover = coverLink
      ? '<span class="lib-cover"><img src="' + esc(coverLink) + '" alt="" loading="lazy" referrerpolicy="no-referrer"></span>'
      : '<span class="lib-cover lib-cover--jacket lib-cover--' + (b.id || 'x') + '">' +
        '<strong>' + esc(b.title) + '</strong><small>' + esc(b.author) + '</small></span>';
    return '<a class="lib-card" href="' + hrefOf(b) + '">' + cover +
      '<span class="lib-card-copy"><h2>' + esc(b.title) + '</h2>' +
      '<p class="lib-card-meta">' + esc(b.author) + '</p>' +
      '<p class="lib-card-meta">' + esc(genreOf(b)) + (b.pending ? '' : ' · ' + n.toLocaleString('vi-VN') + ' chương') +
      (hasAudio(b) ? '<span class="lib-badge">Có audio</span>' : '') + '</p>' +
      ((b.description || DESCRIPTIONS[b.id]) ? '<p class="lib-card-desc">' + esc((b.description || DESCRIPTIONS[b.id])) + '</p>' : '') +
      '</span></a>';
  }

  function render() {
    renderFilters();
    var list = combined ? combined.items : filtered();
    var pages = combined ? combined.pages : Math.max(1, Math.ceil(list.length / PAGE_SIZE));
    if(combined)state.page=combined.page;
    if (state.page > pages) state.page = pages;
    var start = (state.page - 1) * PAGE_SIZE;
    var pageItems = combined ? list : list.slice(start, start + PAGE_SIZE);

    $('#libCount').textContent = (combined ? combined.total : list.length).toLocaleString('vi-VN') + ' truyện';
    var query = $('#libQuery');
    if (state.q) {
      query.hidden = false;
      query.innerHTML = 'Kết quả cho <b>“' + esc(state.q) + '”</b>' +
        '<button type="button" id="libClearQ">Xóa tìm kiếm</button>';
      $('#libClearQ').addEventListener('click', function () {
        state.q = ''; state.page = 1; $('#searchInput').value = ''; syncUrl(); rerender();
      });
    } else {
      query.hidden = true;
      query.innerHTML = '';
    }

    $('#libGrid').innerHTML = pageItems.length
      ? pageItems.map(card).join('')
      : '<div class="lib-empty"><p>Chưa có truyện nào khớp bộ lọc này.</p>' +
        '<button type="button" id="libReset">Xem tất cả truyện</button></div>';
    var reset = $('#libReset');
    if (reset) reset.addEventListener('click', function () {
      state = { q: '', format: 'all', genre: 'all', size: 'all', sort: state.sort, page: 1 };
      $('#searchInput').value = ''; syncUrl(); rerender();
    });

    var nav = $('#libPagination');
    if (pages <= 1) { nav.innerHTML = ''; return; }
    var html = '<button type="button" class="lib-page-btn" data-page="' + (state.page - 1) + '"' +
      (state.page === 1 ? ' disabled' : '') + ' aria-label="Trang trước">‹</button>';
    var nums = [...new Set([1,state.page-1,state.page,state.page+1,pages])].filter(n=>n>=1&&n<=pages).sort((a,b)=>a-b);
    var previous=0;
    for (var i of nums) {
      if(previous && i-previous>1)html += '<span class="lib-page-gap">…</span>';
      previous=i;
      html += '<button type="button" class="lib-page-btn' + (i === state.page ? ' is-active' : '') +
        '" data-page="' + i + '"' + (i === state.page ? ' aria-current="page"' : '') + '>' + i + '</button>';
    }
    html += '<button type="button" class="lib-page-btn" data-page="' + (state.page + 1) + '"' +
      (state.page === pages ? ' disabled' : '') + ' aria-label="Trang sau">›</button>';
    nav.innerHTML = html;
  }

  function skeleton() {
    var one = '<div class="lib-skeleton" aria-hidden="true"><div class="sk-cover"></div>' +
      '<div class="sk-lines"><div class="sk-line mid"></div><div class="sk-line short"></div>' +
      '<div class="sk-line"></div><div class="sk-line mid"></div></div></div>';
    $('#libGrid').innerHTML = one.repeat(6);
    $('#libCount').textContent = 'Đang tải…';
  }

  function rerender() {
    if(unified)load();else render();
  }

  function load() {
    skeleton();
    if(unified){
      request?.abort();
      var current = new AbortController();
      request=current;
      var qs = new URLSearchParams(state);
      fetch(catalogUrl+'?'+qs,{signal:current.signal,cache:'no-store'})
        .then(r=>{if(!r.ok)throw Error('catalog');return r.json()})
        .then(data=>{if(request!==current)return;combined=data;render();syncUrl()})
        .catch(e=>{
          if(request!==current||e.name==='AbortError')return;
          unified=false;combined=null;
          $('#libNotice').hidden=false;
          if(state.format==='ready')state.format='all';
          load();
        });
      return;
    }
    getBooks()
      .then(function (data) {
        if (!Array.isArray(data) || !data.length) throw new Error('empty');
        books = data;
        render();
      })
      .catch(function () {
        $('#libCount').textContent = '';
        $('#libGrid').innerHTML = '<div class="lib-empty"><p>Không tải được thư viện. ' +
          'Anh kiểm tra kết nối rồi thử lại nhé.</p>' +
          '<button type="button" id="libRetry">Thử lại</button></div>';
        $('#libRetry').addEventListener('click', load);
      });
  }

  document.addEventListener('click', function (e) {
    var pill = e.target.closest('[data-filter]');
    if (pill) {
      state[pill.dataset.filter] = pill.dataset.value;
      state.page = 1; syncUrl(); rerender();
      return;
    }
    var tab = e.target.closest('[data-sort]');
    if (tab) {
      state.sort = tab.dataset.sort;
      state.page = 1; syncUrl(); rerender();
      return;
    }
    var pageBtn = e.target.closest('[data-page]');
    if (pageBtn && !pageBtn.disabled) {
      state.page = Number(pageBtn.dataset.page);
      syncUrl(); rerender();
      window.scrollTo({ top: 0, behavior: 'smooth' });
    }
  });

  var input = $('#searchInput');
  input.value = state.q;
  $('#libSearchForm').addEventListener('submit', function (e) {
    e.preventDefault();
    var q = input.value.trim();
    if(unified){
      state.q=q;state.page=1;syncUrl();load();return;
    }
    location.href = '/tim-kiem' + (q ? '?q=' + encodeURIComponent(q) : '');
  });

  renderFilters();
  load();
})();
