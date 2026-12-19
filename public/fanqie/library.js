/* Thư viện truyện — dữ liệu thật từ /api/stories (bản demo tĩnh: /stories.json).
   Lọc theo trường dữ liệu thật có: hình thức (audio/chữ), thể loại, số chương.
   Không bịa kênh nam/nữ, trạng thái hay số chữ vì API chưa có các trường đó. */
(function () {
  'use strict';
  var PAGE_SIZE = 18;
  var DESCRIPTIONS = {
    1: 'Một tiếng chuông dưới đáy sông, một chiếc chìa khóa cũ và người cha mất tích từ mười năm trước.',
    2: 'Từ một thị trấn làm gốm nhỏ bé, thiếu niên Trần Bình An bước vào thế giới rộng lớn của kiếm khách và tiên nhân.',
    3: 'Bức thư đầu tiên bà ngoại gửi cho tôi là một chiếc phong bì rỗng.',
    4: 'Sáu tháng qua, đêm nào người khách ấy cũng ngủ quên trên chuyến xe cuối.'
  };
  var COVERS = { 2: '/fanqie/assets/img/top-1.jpg' };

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

  function genreOf(b) { return b.genre || (b.id === 2 ? 'Tiên hiệp' : 'Truyện ngắn'); }
  function hasAudio(b) { return (b.chapters || []).some(function (c) { return c.audio; }); }
  function hrefOf(b) {
    return b.id === 2 ? '/test/kiem-lai.html' : '/test/ben-ke/#book/' + b.id;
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
    var genres = [];
    (books || []).forEach(function (b) {
      var g = genreOf(b);
      if (genres.indexOf(g) < 0) genres.push(g);
    });
    $('#libFilters').innerHTML =
      pillRow('Hình thức', 'format', [['all', 'Tất cả'], ['audio', 'Có audio'], ['text', 'Chỉ đọc chữ']]) +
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
      var n = (b.chapters || []).length;
      if (state.size === 'short' && n >= 10) return false;
      if (state.size === 'mid' && (n < 10 || n > 100)) return false;
      if (state.size === 'long' && n <= 100) return false;
      return true;
    });
    if (state.sort === 'chapters') {
      list.sort(function (a, b) { return b.chapters.length - a.chapters.length; });
    } else if (state.sort === 'az') {
      list.sort(function (a, b) { return a.title.localeCompare(b.title, 'vi'); });
    } else {
      list.sort(function (a, b) { return (b.id === 2) - (a.id === 2) || a.id - b.id; });
    }
    return list;
  }

  function card(b) {
    var n = (b.chapters || []).length;
    var cover = COVERS[b.id]
      ? '<span class="lib-cover"><img src="' + COVERS[b.id] + '" alt="" loading="lazy"></span>'
      : '<span class="lib-cover lib-cover--jacket lib-cover--' + (b.id || 'x') + '">' +
        '<strong>' + esc(b.title) + '</strong><small>' + esc(b.author) + '</small></span>';
    return '<a class="lib-card" href="' + hrefOf(b) + '">' + cover +
      '<span class="lib-card-copy"><h2>' + esc(b.title) + '</h2>' +
      '<p class="lib-card-meta">' + esc(b.author) + '</p>' +
      '<p class="lib-card-meta">' + esc(genreOf(b)) + ' · ' + n.toLocaleString('vi-VN') + ' chương' +
      (hasAudio(b) ? '<span class="lib-badge">Có audio</span>' : '') + '</p>' +
      (DESCRIPTIONS[b.id] ? '<p class="lib-card-desc">' + esc(DESCRIPTIONS[b.id]) + '</p>' : '') +
      '</span></a>';
  }

  function render() {
    renderFilters();
    var list = filtered();
    var pages = Math.max(1, Math.ceil(list.length / PAGE_SIZE));
    if (state.page > pages) state.page = pages;
    var start = (state.page - 1) * PAGE_SIZE;
    var pageItems = list.slice(start, start + PAGE_SIZE);

    $('#libCount').textContent = list.length + ' truyện';
    var query = $('#libQuery');
    if (state.q) {
      query.hidden = false;
      query.innerHTML = 'Kết quả cho <b>“' + esc(state.q) + '”</b>' +
        '<button type="button" id="libClearQ">Xóa tìm kiếm</button>';
      $('#libClearQ').addEventListener('click', function () {
        state.q = ''; state.page = 1; $('#searchInput').value = ''; syncUrl(); render();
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
      $('#searchInput').value = ''; syncUrl(); render();
    });

    var nav = $('#libPagination');
    if (pages <= 1) { nav.innerHTML = ''; return; }
    var html = '<button type="button" class="lib-page-btn" data-page="' + (state.page - 1) + '"' +
      (state.page === 1 ? ' disabled' : '') + ' aria-label="Trang trước">‹</button>';
    for (var i = 1; i <= pages; i++) {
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

  function load() {
    skeleton();
    fetch('/api/stories', { cache: 'no-store' })
      .then(function (r) { if (!r.ok) throw new Error(r.status); return r.json(); })
      .catch(function () {
        return fetch('/stories.json').then(function (r) {
          if (!r.ok) throw new Error(r.status);
          return r.json();
        });
      })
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
      state.page = 1; syncUrl(); render();
      return;
    }
    var tab = e.target.closest('[data-sort]');
    if (tab) {
      state.sort = tab.dataset.sort;
      state.page = 1; syncUrl(); render();
      return;
    }
    var pageBtn = e.target.closest('[data-page]');
    if (pageBtn && !pageBtn.disabled) {
      state.page = Number(pageBtn.dataset.page);
      syncUrl(); render();
      window.scrollTo({ top: 0, behavior: 'smooth' });
    }
  });

  var input = $('#searchInput');
  input.value = state.q;
  $('#libSearchForm').addEventListener('submit', function (e) {
    e.preventDefault();
    var q = input.value.trim();
    location.href = '/fanqie/search.html' + (q ? '?q=' + encodeURIComponent(q) : '');
  });

  renderFilters();
  load();
})();
