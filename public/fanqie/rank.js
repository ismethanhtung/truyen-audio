/* Bảng xếp hạng — dữ liệu thật từ /api/stories (bản demo tĩnh: /stories.json).
   API chưa có lượt đọc/xu hướng nên bảng xếp theo trường thật: đề cử của
   biên tập, số chương, có audio. Không bịa lượt đọc hay mũi tên xu hướng. */
(function () {
  'use strict';
  var DESCRIPTIONS = {
    1: 'Một tiếng chuông dưới đáy sông, một chiếc chìa khóa cũ và người cha mất tích từ mười năm trước.',
    2: 'Từ một thị trấn làm gốm nhỏ bé, thiếu niên Trần Bình An bước vào thế giới rộng lớn của kiếm khách và tiên nhân.',
    3: 'Bức thư đầu tiên bà ngoại gửi cho tôi là một chiếc phong bì rỗng.',
    4: 'Sáu tháng qua, đêm nào người khách ấy cũng ngủ quên trên chuyến xe cuối.'
  };
  var COVERS = { 2: '/fanqie/assets/img/top-1.jpg' };
  var BOARDS = [
    { id: 'pick', name: 'Bảng đề cử', note: 'Thứ tự đề cử của Thong Thả. Khi có số liệu lượt đọc thật, bảng sẽ chuyển sang xếp theo lượt đọc.' },
    { id: 'chapters', name: 'Bảng nhiều chương', note: 'Xếp theo số chương hiện có trong thư viện, nhiều nhất đứng trước.' },
    { id: 'audio', name: 'Bảng có audio', note: 'Chỉ gồm truyện đã có bản nghe, xếp theo số chương có audio.' }
  ];

  var params = new URLSearchParams(location.search);
  var state = {
    board: BOARDS.some(function (b) { return b.id === params.get('board'); }) ? params.get('board') : 'pick',
    genre: params.get('genre') || 'all'
  };
  var books = null;
  var openBoard = state.board;

  var $ = function (s) { return document.querySelector(s); };
  var esc = function (s) {
    return String(s == null ? '' : s).replace(/[&<>"']/g, function (c) {
      return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c];
    });
  };
  function genreOf(b) { return b.genre || (b.id === 2 ? 'Tiên hiệp' : 'Truyện ngắn'); }
  function audioCount(b) { return (b.chapters || []).filter(function (c) { return c.audio; }).length; }
  function hrefOf(b) { return b.id === 2 ? '/test/kiem-lai.html' : '/test/ben-ke/#book/' + b.id; }

  function syncUrl() {
    var p = new URLSearchParams();
    if (state.board !== 'pick') p.set('board', state.board);
    if (state.genre !== 'all') p.set('genre', state.genre);
    var qs = p.toString();
    history.replaceState(null, '', location.pathname + (qs ? '?' + qs : ''));
  }

  function genres() {
    var list = ['all'];
    (books || []).forEach(function (b) {
      var g = genreOf(b);
      if (list.indexOf(g) < 0) list.push(g);
    });
    return list;
  }

  function renderBoards() {
    $('#rankBoards').innerHTML = BOARDS.map(function (board) {
      var open = openBoard === board.id;
      var items = genres().map(function (g) {
        var active = state.board === board.id && state.genre === g;
        return '<button type="button" class="rank-genre' + (active ? ' is-active' : '') +
          '" data-board="' + board.id + '" data-genre="' + esc(g) + '"' +
          (active ? ' aria-current="true"' : '') + '>' +
          (g === 'all' ? 'Tất cả thể loại' : esc(g)) + '</button>';
      }).join('');
      return '<div class="rank-group' + (open ? ' is-open' : '') + '">' +
        '<button type="button" class="rank-group-head" data-toggle="' + board.id +
        '" aria-expanded="' + open + '"><span>' + board.name + '</span>' +
        '<span class="rank-chevron" aria-hidden="true"></span></button>' +
        '<div class="rank-genres">' + items + '</div></div>';
    }).join('');
  }

  function ranked() {
    var list = (books || []).filter(function (b) {
      if (state.genre !== 'all' && genreOf(b) !== state.genre) return false;
      if (state.board === 'audio' && audioCount(b) === 0) return false;
      return true;
    });
    if (state.board === 'chapters') {
      list.sort(function (a, b) { return b.chapters.length - a.chapters.length || a.id - b.id; });
    } else if (state.board === 'audio') {
      list.sort(function (a, b) { return audioCount(b) - audioCount(a) || a.id - b.id; });
    } else {
      list.sort(function (a, b) { return (b.id === 2) - (a.id === 2) || a.id - b.id; });
    }
    return list.slice(0, 30);
  }

  function row(b, i) {
    var n = (b.chapters || []).length;
    var no = (i + 1 < 10 ? '0' : '') + (i + 1);
    var cover = COVERS[b.id]
      ? '<span class="rank-cover"><img src="' + COVERS[b.id] + '" alt="" loading="lazy"></span>'
      : '<span class="rank-cover rank-cover--jacket rank-cover--' + (b.id || 'x') + '">' +
        '<strong>' + esc(b.title) + '</strong><small>' + esc(b.author) + '</small></span>';
    var meta = esc(genreOf(b)) + '<span class="sep">|</span>' +
      n.toLocaleString('vi-VN') + ' chương' +
      (audioCount(b) ? '<span class="sep">|</span>' + audioCount(b).toLocaleString('vi-VN') + ' chương audio' : '');
    return '<a class="rank-row' + (i < 3 ? ' rank-row--top' : '') + '" href="' + hrefOf(b) + '">' +
      '<span class="rank-index">' + no + '</span>' + cover +
      '<span class="rank-copy"><h2>' + esc(b.title) + '</h2>' +
      '<p class="rank-author">' + esc(b.author) + '</p>' +
      (DESCRIPTIONS[b.id] ? '<p class="rank-desc">' + esc(DESCRIPTIONS[b.id]) + '</p>' : '') +
      '<p class="rank-meta">' + meta +
      (audioCount(b) ? '<span class="rank-badge">Có audio</span>' : '') + '</p>' +
      '</span></a>';
  }

  function render() {
    renderBoards();
    var board = BOARDS.filter(function (b) { return b.id === state.board; })[0];
    $('#rankTitle').textContent = board.name +
      (state.genre === 'all' ? '' : ' · ' + state.genre);
    $('#rankNote').textContent = board.note;
    var list = ranked();
    $('#rankList').innerHTML = list.length
      ? list.map(row).join('')
      : '<div class="rank-empty"><p>Chưa có truyện nào trong bảng này.</p>' +
        '<a href="/fanqie/library.html"><button type="button">Xem thư viện</button></a></div>';
  }

  function skeleton() {
    var one = '<div class="rank-skeleton" aria-hidden="true"><div class="sk-cover"></div>' +
      '<div class="sk-lines"><div class="sk-line short"></div><div class="sk-line mid"></div>' +
      '<div class="sk-line"></div></div></div>';
    $('#rankList').innerHTML = one.repeat(4);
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
        $('#rankList').innerHTML = '<div class="rank-empty"><p>Không tải được bảng xếp hạng. ' +
          'Anh kiểm tra kết nối rồi thử lại nhé.</p>' +
          '<button type="button" id="rankRetry">Thử lại</button></div>';
        $('#rankRetry').addEventListener('click', load);
      });
  }

  document.addEventListener('click', function (e) {
    var head = e.target.closest('[data-toggle]');
    if (head) {
      openBoard = openBoard === head.dataset.toggle ? '' : head.dataset.toggle;
      renderBoards();
      return;
    }
    var item = e.target.closest('[data-board]');
    if (item) {
      state.board = item.dataset.board;
      state.genre = item.dataset.genre;
      openBoard = state.board;
      syncUrl();
      if (books) render(); else renderBoards();
    }
  });

  $('#rankSearchForm').addEventListener('submit', function (e) {
    e.preventDefault();
    var q = $('#searchInput').value.trim();
    location.href = '/fanqie/library.html' + (q ? '?q=' + encodeURIComponent(q) : '');
  });

  renderBoards();
  load();
})();
