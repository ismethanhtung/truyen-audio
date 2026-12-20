import {readFileSync} from 'node:fs'
const topbar=readFileSync(new URL('../src/components/Topbar/topbar.html',import.meta.url),'utf8')
export function withTopbar(html,{skin,tab}={}){
 return html.replace(/<!-- TOPBAR:([a-z]+) -->/g,(_,page)=>{
  const active=tab||page
  const searchId=({library:'libSearchForm',rank:'rankSearchForm'})[page]||'topbarSearch'
  return topbar.replace('{{PAGE}}',skin||page).replace('{{SEARCH}}',searchId).replace('data-tab="'+active+'"','data-tab="'+active+'" aria-current="page"')
 })
}
