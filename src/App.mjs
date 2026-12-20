// URL contracts shared by the HTTP server and static build.
// AdminPanel is deliberately served only by the authenticated admin handler.
export const pages = {
  '/': 'index.html',
  '/dang-nhap': 'account/index.html',
  '/dang-ky': 'account/index.html',
  '/tai-khoan': 'account/index.html',
  '/tu-truyen': 'shelf/index.html',
  '/thu-vien': 'thu-vien/index.html',
  '/bang-xep-hang': 'bang-xep-hang/index.html',
  '/tim-kiem': 'tim-kiem/index.html',
  '/truyen/:id': 'novel/index.html',
  '/truyen/:id/chuong/:seq': 'novel/reader.html'
}
export const legacyCatalogRoutes = {"/fanqie/library.html": "/thu-vien", "/fanqie/rank.html": "/bang-xep-hang", "/fanqie/search.html": "/tim-kiem"}
export const mounts = [['public',''],['src/legacy',''],
  ['src/constants/home.js','fanqie/data.js'],
  ['src/lib/catalog.js','shared/catalog.js'],
  ['src/lib/api.js','shared/api.js'],
  ['src/legacy/legacy-shelf.js','shared/legacy-shelf.js']
]
function component(name, prefix, files) {
  for (const file of files.split(' ')) mounts.push(['src/components/'+name+'/'+file,prefix+file])
}
component('LandingPage','','index.html')
component('LandingPage','fanqie/','app.js styles.css')
component('Auth','account/','index.html account.css account.js')
component('ShelfView','shelf/','index.html shelf.css shelf.js')
component('Topbar','shared/','topbar.css topbar.js')
component('BookView','novel/','index.html book.js book.css')
component('ReaderView','novel/','reader.html reader.js reader.css')
mounts.push(['src/components/LibraryView/library.html','thu-vien/index.html'])
component('LibraryView','fanqie/','library.js library.css')
mounts.push(['src/components/LeaderboardView/rank.html','bang-xep-hang/index.html'])
component('LeaderboardView','fanqie/','rank.js rank.css')
mounts.push(['src/components/SearchView/search.html','tim-kiem/index.html'])
component('SearchView','fanqie/','search.js search.css')

const sources = new Map(mounts.filter(([,url])=>url).map(([source,url])=>[url,source]))
export function sourcePath(name) {
  if (sources.has(name)) return sources.get(name)
  if (/^(?:app\.js|home\.js|style\.css|css\/|test\/.*\.(?:html|js|css))/.test(name)) return 'src/legacy/'+name
  return 'public/'+name
}
