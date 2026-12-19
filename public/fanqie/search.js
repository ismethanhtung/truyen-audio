/* Tìm kiếm — dữ liệu thật từ /api/stories (bản demo tĩnh: /stories.json).
   Tìm không dấu theo tên truyện + tác giả, tô cam phần trùng từ khóa,
   gợi ý khi gõ lấy từ chính thư viện, lịch sử tìm gần đây ở localStorage.
   Lọc theo trường thật có: hình thức, thể loại, số chương. */
(function () {
  'use strict';
  var PAGE_SIZE = 10;
  var RECENT_KEY = 'thongtha-search-recent';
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
    sort: params.get('sort') || 'rel',       // rel | chapters | az
    format: params.get('format') || 'all',   // all | audio | text
    genre: params.get('genre') || 'all',
    size: params.get('size') || 'all',       // all | short | mid | long
    page: Math.max(1, Number(params.get('page')) || 1)
  };
  var books = null;
  var cursor = -1;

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
  function audioCount(b) { return (b.chapters || []).filter(function (c) { return c.audio; }).length; }
  function hrefOf(b) { return b.id === 2 ? '/test/kiem-lai.html' : '/test/ben-ke/#book/' + b.id; }

  /* Tô cam phần trùng từ khóa, khớp cả khi gõ không dấu. */
  function highlight(text, q) {
    var nq = norm(q.trim());
    if (!nq) return esc(text);
    var nt = norm(text);
    var out = '';
    var i = 0;
    while (i < text.length) {
      var at = nt.indexOf(nq, i);
      if (at < 0) { out += esc(text.slice(i)); break; }
      out += esc(text.slice(i, at)) + '<mark>' + esc(text.slice(at, at + nq.length)) + '</mark>';
      i = at + nq.length;
    }
    return out;
  }

  function syncUrl() {
    var p = new URLSearchParams();
    if (state.q) p.set('q', state.q);
    if (state.sort !== 'rel') p.set('sort', state.sort);
    if (state.format !== 'all') p.set('format', state.format);
    if (state.genre !== 'all') p.set('genre', state.genre);
    if (state.size !== 'all') p.set('size', state.size);
    if (state.page > 1) p.set('page', state.page);
    var qs = p.toString();
    history.replaceState(null, '', location.pathname + (qs ? '?' + qs : ''));
  }

  /* ---- Lịch sử tìm gần đây ---- */
  function recent() {
    try { return JSON.parse(localStorage.getItem(RECENT_KEY) || '[]'); }
    catch (e) { return []; }
  }
  function remember(q) {
    if (!q) return;
    var list = recent().filter(function (x) { return norm(x) !== norm(q); });
    list.unshift(q);
    try { localStorage.setItem(RECENT_KEY, JSON.stringify(list.slice(0, 8))); } catch (e) {}
    renderRecent();
  }
  function renderRecent() {
    var box = $('#searchRecent');
    var list = recent();
    if (!list.length) { box.hidden = true; box.innerHTML = ''; return; }
    box.hidden = false;
    box.innerHTML = '<div class="sr-head"><span>Tìm gần đây</span>' +
      '<button type="button" class="sr-clear" id="recentClear">Xóa hết</button></div>' +
      '<div class="sr-chips">' + list.map(function (q) {
        return '<button type="button" class="sr-chip" data-recent="' + esc(q) + '">' + esc(q) + '</button>';
      }).join('') + '</div>';
  }

  /* ---- Tab + panel lọc ---- */
  function renderTabs() {
    var sorts = [['rel', 'Liên quan nhất'], ['chapters', 'Nhiều chương'], ['az', 'Tên A–Z']];
    $('#searchSortTabs').innerHTML = sorts.map(function (o) {
      var active = state.sort === o[0];
      return '<button type="button" role="tab" class="search-tab' + (active ? ' is-active' : '') +
        '" data-sort="' + o[0] + '" aria-selected="' + active + '">' + o[1] + '</button>';
    }).join('');
  }
  function pillRow(label, key, options) {
    return '<div class="search-filter-row"><span class="search-filter-label">' + label + '</span>' +
      '<div class="search-filter-options" role="group" aria-label="' + label + '">' +
      options.map(function (o) {
        var active = state[key] === o[0];
        return '<button type="button" class="search-pill' + (active ? ' is-active' : '') +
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
    $('#filterPanel').innerHTML =
      pillRow('Hình thức', 'format', [['all', 'Tất cả'], ['audio', 'Có audio'], ['text', 'Chỉ đọc chữ']]) +
      pillRow('Thể loại', 'genre', [['all', 'Tất cả']].concat(genres.map(function (g) { return [g, g]; }))) +
      pillRow('Số chương', 'size', [['all', 'Tất cả'], ['short', 'Dưới 10 chương'], ['mid', '10–100 chương'], ['long', 'Trên 100 chương']]);
  }

  function score(b, nq) {
    var t = norm(b.title), a = norm(b.author);
    if (t === nq) return 0;
    if (t.indexOf(nq) === 0) return 1;
    if (t.indexOf(nq) > 0) return 2;
    if (a.indexOf(nq) >= 0) return 3;
    return 4;
  }
  function results() {
    var nq = norm(state.q.trim());
    var list = (books || []).filter(function (b) {
      if (nq && norm(b.title + ' ' + b.author).indexOf(nq) < 0) return false;
      if (state.format === 'audio' && !audioCount(b)) return false;
      if (state.format === 'text' && audioCount(b)) return false;
      if (state.genre !== 'all' && genreOf(b) !== state.genre) return false;
      var n = (b.chapters || []).length;
      if (state.size === 'short' && n >= 10) return false;
      if (state.size === 'mid' && (n < 10 || n > 100)) return false;
      if (state.size === 'long' && n <= 100) return false;
      return true;
    });
    if (state.sort === 'chapters') {
      list.sort(function (a, b) { return b.chapters.length - a.chapters.length || a.id - b.id; });
    } else if (state.sort === 'az') {
      list.sort(function (a, b) { return a.title.localeCompare(b.title, 'vi'); });
    } else if (nq) {
      list.sort(function (a, b) { return score(a, nq) - score(b, nq) || a.id - b.id; });
    } else {
      list.sort(function (a, b) { return (b.id === 2) - (a.id === 2) || a.id - b.id; });
    }
    return list;
  }

  function row(b) {
    var n = (b.chapters || []).length;
    var cover = COVERS[b.id]
      ? '<span class="search-cover"><img src="' + COVERS[b.id] + '" alt="" loading="lazy"></span>'
      : '<span class="search-cover search-cover--jacket search-cover--' + (b.id || 'x') + '">' +
        '<strong>' + esc(b.title) + '</strong><small>' + esc(b.author) + '</small></span>';
    var meta = highlight(b.author, state.q) + '<span class="sep">·</span>' + esc(genreOf(b)) +
      '<span class="sep">·</span>' + n.toLocaleString('vi-VN') + ' chương' +
      (audioCount(b) ? '<span class="search-badge">Có audio</span>' : '');
    var last = (b.chapters || [])[n - 1];
    var foot = last
      ? 'Chương mới nhất: <b>' + esc(last.title || ('Chương ' + n)) + '</b>' +
        (audioCount(b) ? ' · ' + audioCount(b).toLocaleString('vi-VN') + ' chương có bản nghe' : '')
      : '';
    return '<a class="search-row" href="' + hrefOf(b) + '">' + cover +
      '<span class="search-copy"><h2>' + highlight(b.title, state.q) + '</h2>' +
      '<p class="search-meta">' + meta + '</p>' +
      (DESCRIPTIONS[b.id] ? '<p class="search-desc">' + esc(DESCRIPTIONS[b.id]) + '</p>' : '') +
      (foot ? '<p class="search-foot">' + foot + '</p>' : '') +
      '</span><span class="search-read">Đọc ngay</span></a>';
  }

  function renderPagination(pages) {
    var nav = $('#searchPagination');
    if (pages <= 1) { nav.innerHTML = ''; return; }
    var nums = [];
    for (var i = 1; i <= pages; i++) {
      if (i === 1 || i === pages || Math.abs(i - state.page) <= 1) nums.push(i);
      else if (nums[nums.length - 1] !== '…') nums.push('…');
    }
    nav.innerHTML =
      '<button type="button" class="search-page-btn wide" data-page="' + (state.page - 1) + '"' +
      (state.page === 1 ? ' disabled' : '') + '>Trang trước</button>' +
      nums.map(function (n) {
        if (n === '…') return '<span class="search-page-ellipsis">…</span>';
        return '<button type="button" class="search-page-btn' + (n === state.page ? ' is-active' : '') +
          '" data-page="' + n + '"' + (n === state.page ? ' aria-current="page"' : '') + '>' + n + '</button>';
      }).join('') +
      '<button type="button" class="search-page-btn wide" data-page="' + (state.page + 1) + '"' +
      (state.page === pages ? ' disabled' : '') + '>Trang sau</button>';
  }

  function render() {
    renderTabs();
    renderFilters();
    var list = results();
    var pages = Math.max(1, Math.ceil(list.length / PAGE_SIZE));
    if (state.page > pages) state.page = pages;
    var start = (state.page - 1) * PAGE_SIZE;
    $('#searchCount').innerHTML = state.q
      ? 'Tìm thấy <b>' + list.length.toLocaleString('vi-VN') + '</b> truyện cho “' + esc(state.q) + '”'
      : 'Thư viện có <b>' + list.length.toLocaleString('vi-VN') + '</b> truyện — gõ tên truyện hoặc tác giả để tìm';
    if (list.length) {
      $('#searchList').innerHTML = list.slice(start, start + PAGE_SIZE).map(row).join('');
    } else {
      $('#searchList').innerHTML =
        '<div class="search-empty"><div class="search-empty-art" aria-hidden="true"></div>' +
        '<h2>Không tìm thấy truyện nào</h2>' +
        '<p>Thử gõ ngắn hơn, bỏ dấu, hoặc <a href="/fanqie/library.html">xem toàn bộ thư viện</a> nhé.</p>' +
        '<button type="button" id="searchReset">Xóa bộ lọc</button></div>';
      $('#searchReset').addEventListener('click', function () {
        state = { q: '', sort: 'rel', format: 'all', genre: 'all', size: 'all', page: 1 };
        input.value = ''; syncClear(); syncUrl(); render();
      });
    }
    renderPagination(pages);
  }

  function skeleton() {
    var one = '<div class="search-skeleton" aria-hidden="true"><div class="sk-cover"></div>' +
      '<div class="sk-lines"><div class="sk-line short"></div><div class="sk-line mid"></div>' +
      '<div class="sk-line"></div></div></div>';
    $('#searchList').innerHTML = one.repeat(3);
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
        $('#searchCount').textContent = '';
        $('#searchList').innerHTML =
          '<div class="search-empty"><div class="search-empty-art" aria-hidden="true"></div>' +
          '<h2>Không tải được thư viện</h2>' +
          '<p>Anh kiểm tra kết nối rồi thử lại nhé.</p>' +
          '<button type="button" id="searchRetry">Thử lại</button></div>';
        $('#searchRetry').addEventListener('click', load);
      });
  }

  /* ---- Gợi ý khi gõ ---- */
  var input = $('#bigSearchInput');
  var suggest = $('#searchSuggest');
  function hideSuggest() {
    suggest.hidden = true;
    suggest.innerHTML = '';
    cursor = -1;
    input.setAttribute('aria-expanded', 'false');
  }
  function showSuggest() {
    var q = input.value.trim();
    var nq = norm(q);
    if (!nq || !books) { hideSuggest(); return; }
    var items = [];
    books.forEach(function (b) {
      if (norm(b.title).indexOf(nq) >= 0) {
        items.push({ kind: 'Truyện', text: b.title, sub: b.author, q: b.title });
      } else if (norm(b.author).indexOf(nq) >= 0 &&
                 !items.some(function (x) { return x.kind === 'Tác giả' && x.text === b.author; })) {
        items.push({ kind: 'Tác giả', text: b.author, sub: b.title, q: b.author });
      }
    });
    items = items.slice(0, 6);
    if (!items.length) { hideSuggest(); return; }
    cursor = -1;
    suggest.innerHTML = items.map(function (x, i) {
      return '<button type="button" role="option" data-suggest="' + esc(x.q) + '" data-idx="' + i + '">' +
        '<span class="sg-kind">' + x.kind + '</span><span>' + highlight(x.text, q) + '</span>' +
        '<span class="sg-sub">' + esc(x.sub) + '</span></button>';
    }).join('');
    suggest.hidden = false;
    input.setAttribute('aria-expanded', 'true');
  }
  function submit(q) {
    state.q = q.trim();
    state.page = 1;
    input.value = state.q;
    syncClear();
    hideSuggest();
    remember(state.q);
    syncUrl();
    if (books) render();
  }
  function syncClear() { $('#searchClear').hidden = !input.value; }

  input.value = state.q;
  syncClear();
  input.addEventListener('input', function () { syncClear(); showSuggest(); });
  input.addEventListener('focus', showSuggest);
  input.addEventListener('keydown', function (e) {
    var btns = suggest.querySelectorAll('[data-suggest]');
    if (e.key === 'Escape') { hideSuggest(); return; }
    if (suggest.hidden || !btns.length) return;
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      cursor = e.key === 'ArrowDown'
        ? Math.min(cursor + 1, btns.length - 1)
        : Math.max(cursor - 1, -1);
      btns.forEach(function (b, i) { b.classList.toggle('is-cursor', i === cursor); });
    } else if (e.key === 'Enter' && cursor >= 0) {
      e.preventDefault();
      submit(btns[cursor].dataset.suggest);
    }
  });
  document.addEventListener('click', function (e) {
    if (!e.target.closest('.search-box')) hideSuggest();
    var sg = e.target.closest('[data-suggest]');
    if (sg) { submit(sg.dataset.suggest); return; }
    var chip = e.target.closest('[data-recent]');
    if (chip) { submit(chip.dataset.recent); return; }
    if (e.target.id === 'recentClear') {
      try { localStorage.removeItem(RECENT_KEY); } catch (err) {}
      renderRecent();
      return;
    }
    var tab = e.target.closest('[data-sort]');
    if (tab) { state.sort = tab.dataset.sort; state.page = 1; syncUrl(); if (books) render(); return; }
    var pill = e.target.closest('[data-filter]');
    if (pill) { state[pill.dataset.filter] = pill.dataset.value; state.page = 1; syncUrl(); if (books) render(); return; }
    var pageBtn = e.target.closest('[data-page]');
    if (pageBtn && !pageBtn.disabled) {
      state.page = Number(pageBtn.dataset.page);
      syncUrl(); render();
      window.scrollTo({ top: 0, behavior: 'smooth' });
    }
  });
  $('#searchForm').addEventListener('submit', function (e) {
    e.preventDefault();
    submit(input.value);
  });
  $('#searchClear').addEventListener('click', function () {
    input.value = '';
    syncClear();
    hideSuggest();
    input.focus();
    submit('');
  });
  $('#filterToggle').addEventListener('click', function () {
    var panel = $('#filterPanel');
    var open = panel.hidden;
    panel.hidden = !open;
    this.setAttribute('aria-expanded', String(open));
  });

  renderTabs();
  renderFilters();
  renderRecent();
  if (state.q) remember(state.q);
  load();
})();
