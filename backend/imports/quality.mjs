import {quality} from '../migration.mjs'

function numeric(value){
  if(/^\d+$/.test(value))return Number(value)
  let n=0,part=0,unit=0
  for(const char of value.replaceAll('两','二').replaceAll('〇','零')){
    const digit='零一二三四五六七八九'.indexOf(char)
    if(digit>=0){unit=unit*10+digit;continue}
    const mul={十:10,百:100,千:1000,万:10000}[char]
    if(!mul)return null
    if(mul===10000){n+=(part+unit||1)*mul;part=0}
    else part+=(unit||1)*mul
    unit=0
  }
  return n+part+unit
}
export function inspect(list,bytes,expected){
  let previous,numbered=0,short=0
  const warnings=[]
  for(const [i,c] of list.entries()){
    if(quality(c.body)!=='ok')throw Error('Nội dung trống hoặc thông báo thay thế ở mục '+(i+1))
    const match=c.title.match(/^(?:第|chương\s+|chapter\s+)([零〇一二三四五六七八九十百千万两\d]+)/iu)
    if(!match)continue
    const number=numeric(match[1])
    if(!Number.isSafeInteger(number))continue
    numbered++
    if(c.body.trim().length<80)short++
    if(previous!=null && previous+1!==number && warnings.length<4){
      warnings.push(number>previous+1?'Có thể thiếu '+(previous+1)+(number>previous+2?'–'+(number-1):''):'Trùng hoặc đổi thứ tự ở chương '+number)
    }else if(previous==null&&number>1)warnings.push('Bắt đầu từ chương '+number)
    previous=number
  }
  if(short)warnings.push(short+' chương dưới 80 ký tự')
  if(!numbered)warnings.push('Không có số chương để đối chiếu')
  if(expected && Math.abs(bytes-expected)>Math.max(2048,expected*.08))warnings.push('Dung lượng lệch so với nguồn')
  if(!expected)warnings.push('Nguồn không nêu dung lượng')
  return warnings
}
