import {accountsAvailable,api,getSession,sessionToken} from '/shared/api.js'

const get = id => document.getElementById(id)
const registration = location.pathname === '/dang-ky'
const account = location.pathname === '/tai-khoan'
const form = get('accountForm')
const button = get('submitBtn')
const title = get('page-title')
const pass = get('password')
const confirm = get('confirm')
const intent = new URLSearchParams(location.search).get('next')
let busy = false

function allowedNext(value){
  if(typeof value!=='string'||!value.startsWith('/')||value.startsWith('//')||value.includes('\\'))return null
  const url=new URL(value,location.origin)
  if(url.origin!==location.origin)return null
  if(!['/','/tu-truyen','/thu-vien','/bang-xep-hang','/tim-kiem','/test/ben-ke/'].includes(url.pathname) &&
     !/^\/truyen\/[1-9]\d*(?:\/chuong\/[1-9]\d*)?$/.test(url.pathname) &&
     !/^\/fanqie\/(library|rank|search)\.html$/.test(url.pathname))return null
  return url.pathname+url.search+url.hash
}
const next = allowedNext(intent)
const suffix = next ? '?next='+encodeURIComponent(next) : ''
get('loginTab').href='/dang-nhap'+suffix
get('registerTab').href='/dang-ky'+suffix
get('guestLink').href=next||'/'
const label=registration?'Đăng ký':'Đăng nhập'
if(!account){
  get(registration?'registerTab':'loginTab').setAttribute('aria-current','page')
  title.textContent=label+' · Thong Thả'
  document.title=title.textContent
  button.textContent=label
  get('confirmField').hidden=!registration
  confirm.required=registration
  pass.autocomplete=registration?'new-password':'current-password'
  get('formHint').textContent=registration?'Tạo mật khẩu từ 10 đến 128 ký tự.':'Đọc tiếp từ chương đang dở và lưu truyện yêu thích.'
}

function showStatus(message=''){
  const target=get('status')
  target.textContent=message
  target.hidden=!message
}
function applyBusy(value){
  busy=value
  button.disabled=value
  button.textContent=value?'Đang xử lý…':label
}
async function signIn(path,values){
  if(busy)return
  showStatus()
  applyBusy(true)
  try{
    const result=await api(path,values)
    if(!result.token||!result.email)throw Error('Máy chủ chưa tạo phiên đăng nhập.')
    sessionStorage.setItem('session',result.token)
    location.replace(next||'/tai-khoan')
  }catch(e){
    showStatus(e instanceof TypeError?'Không kết nối được máy chủ. Thử lại nhé.':e.message)
    applyBusy(false)
  }
}
form.addEventListener('submit',event=>{
  event.preventDefault()
  if(registration && pass.value!==confirm.value){showStatus('Hai mật khẩu chưa khớp.');confirm.focus();return}
  signIn(registration?'register':'login',{email:get('email').value.trim(),password:pass.value})
})
get('togglePassword').onclick=()=>{
  const visible=pass.type==='password'
  pass.type=visible?'text':'password'
  get('togglePassword').setAttribute('aria-pressed',String(visible))
  get('togglePassword').setAttribute('aria-label',visible?'Ẩn mật khẩu':'Hiện mật khẩu')
}
for(const field of form.querySelectorAll('input'))field.addEventListener('input',()=>showStatus())

function googleButton(id){
  if(!id)return
  const block=get('googleBlock')
  const root=get('googleButton')
  block.hidden=false
  const script=document.createElement('script')
  script.src='https://accounts.google.com/gsi/client'
  script.async=true
  script.onload=()=>{
    if(!window.google?.accounts?.id){block.hidden=true;return}
    const google=window.google.accounts.id
    google.initialize({
      client_id:id,
      use_fedcm_for_button:true,
      button_auto_select:false,
      callback:result=>{if(result.credential)signIn('google',{credential:result.credential})}
    })
    google.renderButton(root,{type:'standard',theme:'outline',size:'large',text:registration?'signup_with':'signin_with',locale:'vi',width:Math.min(364,root.clientWidth)})
  }
  script.onerror=()=>{block.hidden=true}
  document.head.append(script)
}
async function init(){
  if(!accountsAvailable){
    form.hidden=true
    showStatus('Bản xem công khai chưa mở đăng nhập. Bạn vẫn có thể đọc truyện mà không cần tài khoản.')
    return
  }
  try{
    const token=sessionToken()
    const me=await getSession()
    if(me.disabled){
      form.hidden=true
      showStatus('Máy chủ này chưa bật tài khoản. Bạn vẫn có thể đọc truyện.')
      return
    }
    if(me.email){
      if(!account){
        location.replace(next||'/tai-khoan')
        return
      }
      get('tabs').hidden=true
      form.hidden=true
      get('profile').hidden=false
      get('guestLink').parentElement.hidden=true
      title.textContent='Tài khoản · Thong Thả'
      title.classList.remove('sr')
      get('activeEmail').textContent=me.email
      return
    }
    if(token)sessionStorage.removeItem('session')
    if(account){location.replace('/dang-nhap'+suffix);return}
    get('tabs').hidden=false
    form.hidden=false
    button.disabled=false
    googleButton(me.clientId)
  }catch{
    showStatus('Chưa kết nối được máy chủ tài khoản. Hãy tải lại trang.')
  }
}
get('logoutBtn').onclick=async ()=>{
  get('logoutBtn').disabled=true
  try{
    await api('logout',{},sessionToken())
    sessionStorage.removeItem('session')
    location.replace('/dang-nhap')
  }catch{
    showStatus('Chưa đăng xuất được. Hãy thử lại.')
    get('logoutBtn').disabled=false
  }
}
const video=get('ambient')
const motion=get('motionBtn')
const reduced=window.matchMedia('(prefers-reduced-motion: reduce)')
let manualPause=false
function updateMotion(){
  if(reduced.matches){video.pause();motion.hidden=true;return}
  if(!video.getAttribute('src'))video.src='/account/ambient.mp4'
  if(!manualPause)video.play().then(()=>{motion.hidden=false;motion.textContent='Tạm dừng nền'}).catch(()=>{motion.hidden=true})
}
motion.onclick=()=>{
  manualPause=!manualPause
  if(manualPause){video.pause();motion.textContent='Phát nền'}
  else updateMotion()
}
reduced.addEventListener('change',updateMotion)
updateMotion()
init()
