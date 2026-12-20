import {readFileSync, writeFileSync, renameSync} from 'node:fs'
import {loadConverter} from '../backend/vietphrase.mjs'

export function inspectBody(body) {
  const paragraphs = body.split(/\n+/).map(p => p.trim()).filter(Boolean)
  const issues = []
  paragraphs.forEach((p, i) => {
    const hits = p.match(/\p{Script=Han}/gu)
    if (hits) issues.push([i + 1, hits.join('')])
  })
  return {paragraphs: paragraphs.length, issues}
}

if (import.meta.main) {
  const read = file => JSON.parse(readFileSync('seed/kiem-lai/' + file + '.json', 'utf8'))
  const converter = loadConverter('dict')
  const chapters = read('index').chapters.map(({id}) => ({
    id, ...inspectBody(converter.convert(read(id).body))
  }))
  const path = 'public/test/translation-audit.json'
  writeFileSync(path + '.tmp', JSON.stringify(chapters))
  renameSync(path + '.tmp', path)
}
