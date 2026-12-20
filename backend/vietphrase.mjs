import { readFileSync, existsSync } from 'node:fs'
import { join } from 'node:path'

/**
 * Lightweight, fast VietPhrase / HanViet converter using greedy longest-match.
 * Supports standard QuickTranslator format: `中文=Tiếng Việt` (first option if `|`/`/` separated).
 *
 * Usage:
 *   const conv = loadConverter('dict')
 *   const vi = conv.convert('我叫陈平安，我是一名剑客。')
 */
export function loadDict(file, map = new Map(), maxLen = { value: 0 }) {
  if (!existsSync(file)) return map
  const buf = readFileSync(file)
  let text
  if (buf[0] === 0xff && buf[1] === 0xfe) text = buf.subarray(2).toString('utf16le')
  else if (buf[0] === 0xfe && buf[1] === 0xff) {
    const swapped = Buffer.from(buf.subarray(2))
    swapped.swap16()
    text = swapped.toString('utf16le')
  } else text = buf.toString('utf8')
  for (const raw of text.split(/\r?\n/)) {
    const line = raw.trim()
    if (!line || line.startsWith('#')) continue
    const eq = line.indexOf('=')
    if (eq <= 0) continue
    const key = line.slice(0, eq).trim()
    let val = line.slice(eq + 1).trim()
    // QuickTranslator entries often have multiple choices separated by / or |
    const sep = val.search(/[\/|]/)
    if (sep > 0) val = val.slice(0, sep).trim()
    if (!key) continue
    map.set(key, val)
    if (key.length > maxLen.value) maxLen.value = key.length
  }
  return map
}

export function loadConverter(dictDir = 'dict') {
  const maxLen = { value: 1 }
  const dict = new Map()
  // Load in ascending priority: HanViet -> VietPhrase -> Names (Names overrides all)
  loadDict(join(dictDir, 'ChinesePhienAmWords.txt'), dict, maxLen)
  loadDict(join(dictDir, 'VietPhrase.txt'), dict, maxLen)
  loadDict(join(dictDir, 'Names.txt'), dict, maxLen)

  const punct = {
    '，': ', ',
    '。': '. ',
    '！': '! ',
    '？': '? ',
    '：': ': ',
    '；': '; ',
    '“': ' “',
    '”': '” ',
    '‘': ' ‘',
    '’': '’ ',
    '（': ' (',
    '）': ') ',
    '《': '《',
    '》': '》',
    '、': ', ',
    '　': ' ',
  }

  function convert(text) {
    const n = text.length
    const max = Math.min(maxLen.value, 16)
    const out = []
    let i = 0
    while (i < n) {
      const ch = text[i]
      if (punct[ch] !== undefined) {
        out.push(punct[ch])
        i++
        continue
      }
      // ASCII / whitespace / numbers pass through directly
      if (ch.charCodeAt(0) < 0x3400) {
        out.push(ch)
        i++
        continue
      }
      let matched = false
      const limit = Math.min(max, n - i)
      for (let len = limit; len >= 1; len--) {
        const sub = text.slice(i, i + len)
        const val = dict.get(sub)
        if (val !== undefined) {
          out.push(val + ' ')
          i += len
          matched = true
          break
        }
      }
      if (!matched) {
        out.push(ch)
        i++
      }
    }
    return out
      .join('')
      .replace(/[ \t]*\r?\n[ \t]*/g, '\n')
      .replace(/[ \t]+([,.!?…;:)\]”’》])/g, '$1')
      .replace(/([(\[“‘《])[ \t]+/g, '$1')
      .replace(/[ \t]{2,}/g, ' ')
      .trim()
      .replace(/(^|\n|[.!?…]+[”’"')\]]*[ \t]+|[:，,][ \t]+[“"][ \t]*)([“‘"'(\[—–-]*[ \t]*)(\p{Ll})/gu,
        (_, boundary, lead, letter) => boundary + lead + letter.toLocaleUpperCase('vi'))
  }

  // Title-only readings for phrases that otherwise leave Han characters.
  const titleReadings = new Map([
    ['黄鸟','Chim hoàng điểu'],
    ['背着一座银山','Cõng cả một núi bạc'],
    ['离真死了','Ly Chân đã chết'],
    ['人生梦复梦','Đời người, mộng nối mộng'],
    ['人各梦魂中','Mỗi người trong một giấc mộng'],
  ])
  function convertTitle(title) {
    const chapter = /^第(\d+)章\s*(.*)$/u.exec(title)
    const text = chapter ? chapter[2] : title
    const reading = titleReadings.get(text) ?? convert(text)
    return chapter ? 'Chương ' + chapter[1] + (reading ? ' — ' + reading : '') : reading
  }

  return { size: dict.size, maxLen: maxLen.value, convert, convertTitle }
}

export function convertChapterTitles(chapters, converter) {
  return chapters.map(chapter => /\p{Script=Han}/u.test(chapter.title)
    ? { ...chapter, title: converter.convertTitle(chapter.title) }
    : chapter)
}

if (import.meta.main) {
  const dictDir = process.argv[2] || 'dict'
  const file = process.argv[3]
  const t0 = performance.now()
  const conv = loadConverter(dictDir)
  const t1 = performance.now()
  console.log(`Loaded ${conv.size} entries (maxLen=${conv.maxLen}) in ${(t1 - t0).toFixed(1)}ms`)
  if (file) {
    const input = readFileSync(file, 'utf8')
    const s0 = performance.now()
    const out = conv.convert(input)
    const s1 = performance.now()
    console.log(`Converted ${input.length} chars in ${(s1 - s0).toFixed(1)}ms`)
    console.log(out.slice(0, 600))
  }
}
