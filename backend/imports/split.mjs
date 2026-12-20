const heading = /^(?:(?:chương|chapter)\s+(?:\d+|[ivxlcdm]+)(?=$|[\s.:–—-])|第[零〇一二三四五六七八九十百千万两\d]+[章节回])/iu

function repeatedHeading(first, second) {
  if (first === second || first.match(heading)?.[0] === second) return true
  const key = title => title.replace(heading, '').replace(/[^\p{L}\p{N}]/gu, '')
  const name = key(first)
  const next = key(second)
  return !!name && (name === next || (name.length >= 8 && next.startsWith(name)))
}

export function chapters(text) {
  if (typeof text !== 'string' || !text.trim() || /[\u0000\uFFFD]/u.test(text)) throw Error('Cần văn bản UTF-8 hợp lệ.')
  const list = []
  let title = 'Mở đầu', lines = []
  function flush() {
    const body = lines.join('\n').trim()
    if (body) list.push({title, body})
    else if (title !== 'Mở đầu') throw Error('Chương thiếu nội dung: ' + title)
    lines = []
  }
  for (const line of text.trim().split(/\r\n?|\n/u)) {
    if (line.length < 240 && heading.test(line.trim())) {
      if (title !== 'Mở đầu' && lines.every(part => !part.trim()) && repeatedHeading(title, line.trim())) continue
      flush()
      title = line.trim()
    } else lines.push(line)
  }
  flush()
  if (list.length === 1 && list[0].title === 'Mở đầu') list[0].title = 'Toàn văn'
  return list
}

