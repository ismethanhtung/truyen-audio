const flags=document.documentElement.dataset
export const accountsAvailable=flags.public!=='true'||flags.accounts==='true'
export function sessionToken() {
  if (!accountsAvailable) return null
  try { return sessionStorage.getItem('session') } catch { return null }
}

let sessionCheck
let checkedToken
export function getSession({refresh = false} = {}) {
  if(!accountsAvailable)return Promise.resolve({disabled:true,items:[]})
  const token = sessionToken()
  if (refresh || !sessionCheck || checkedToken !== token) {
    checkedToken = token
    sessionCheck = fetch('/api/me', {
      headers: token ? {Authorization: 'Bearer '+token} : {},
      cache: 'no-store'
    }).then(async response => {
      if (!response.ok) throw Error('Không kiểm tra được phiên đăng nhập.')
      return response.json()
    })
  }
  return sessionCheck
}

export async function api(path,data,token){
  if(!accountsAvailable)throw Error('Bản xem công khai chưa mở đăng nhập.')
  const headers={}
  if(token)headers.Authorization='Bearer '+token
  if(data!==undefined)headers['Content-Type']='application/json'
  const options={headers,cache:'no-store',method:data!==undefined?'POST':'GET'}
  if(data!==undefined)options.body=JSON.stringify(data)
  const response=await fetch('/api/'+path,options)
  const payload=await response.json().catch(()=>({}))
  if(!response.ok)throw new Error(payload.error||(path==='google'?'Google chưa xác minh được đăng nhập. Hãy thử lại.':'Không thực hiện được yêu cầu. Hãy thử lại.'))
  return payload
}

export async function json(url,options) {
  const response=await fetch(url,{cache:'no-store',...options})
  if (!response.ok) throw Error('HTTP '+response.status)
  return response.json()
}

export function saveShelf(data,token,keepalive=false) {
  return json('/api/shelf',{method:'POST',keepalive,
    headers:{'Content-Type':'application/json',Authorization:'Bearer '+token},body:JSON.stringify(data)})
}
