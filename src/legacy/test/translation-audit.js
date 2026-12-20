(() => {
  const get = id => document.getElementById(id)
  const number = n => n.toLocaleString('vi-VN')
  const character = get('auditChar')
  const chapter = get('auditChapter')
  let data, rows, offset

  function nextPage() {
    for (const [id, paragraph, hits] of rows.slice(offset, offset + 50)) {
      const link = document.createElement('a')
      link.href = '/truyen/2/chuong/' + id + '?p=' + paragraph
      link.textContent = 'Chương ' + id + ' · Đoạn ' + paragraph + ' — ' + [...hits].join(' ')
      get('results').append(link)
    }
    offset += 50
    get('more').hidden = offset >= rows.length
  }

  function filter() {
    const selected = character.value
    rows = []
    let occurrences = 0
    for (const {id, issues} of data) {
      if (chapter.value && Number(chapter.value) !== id) continue
      for (const [p, hits] of issues) {
        if (selected && !hits.includes(selected)) continue
        rows.push([id, p, hits])
        occurrences += [...hits].filter(c => !selected || c === selected).length
      }
    }
    get('matches').textContent = number(rows.length) + ' đoạn · ' + number(occurrences) + ' lượt' + (selected ? ' chữ ' + selected : ' chữ sót')
    get('results').replaceChildren()
    offset = 0
    nextPage()
  }

  get('audit').addEventListener('toggle', async () => {
    if (!get('audit').open || data) return
    try {
      const response = await fetch('/test/translation-audit.json')
      if (!response.ok) throw new Error()
      data = await response.json()
      const counts = new Map()
      let total = 0, affected = 0, chapters = 0, hits = 0
      for (const {id, paragraphs, issues} of data) {
        total += paragraphs
        affected += issues.length
        if (issues.length) chapters++
        chapter.add(new Option('Chương ' + id + ' · ' + issues.length + ' đoạn lỗi', id))
        for (const [, chars] of issues) {
          for (const c of chars) {
            counts.set(c, (counts.get(c) || 0) + 1)
            hits++
          }
        }
      }
      for (const [c, count] of [...counts].sort((a,b) => b[1] - a[1])) {
        character.add(new Option(c + ' · ' + number(count) + ' lượt', c))
      }
      get('auditTotal').textContent = number(affected) + ' / ' + number(total) + ' đoạn còn chữ Hán (' +
        (affected / total).toLocaleString('vi-VN', {style:'percent', maximumFractionDigits:2}) +
        '). ' + number(hits) + ' lượt · ' + number(counts.size) + ' chữ khác nhau · ' +
        number(chapters) + ' / ' + number(data.length) + ' chương có lỗi.'
      filter()
    } catch {
      get('auditTotal').textContent = 'Chưa tải được thống kê. Đóng và mở lại để thử lại.'
    }
  })
  character.onchange = chapter.onchange = () => { if (data) filter() }
  get('more').onclick = nextPage
})()
