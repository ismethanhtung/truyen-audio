// Character chart read from the regular typeface in the public reader.
// Reject unknown editions and characters rather than writing damaged text.
const glyphs=Array.from(`
D在主特家军然表场4 要只v和6别还g现儿
岁此象月3出战工相o 男直失世F都平文什V
O将真T那当会立些u 是十张学气大爱两命全
后东性通被1它乐接而 感车山公了常以何可话
先pi叫轻M士w着变 尔快l个说少色里安花
远7难师放t报认面道 S克地度I好机U民写
把万同水新没书电吃像 斯5为y白几日教看但
第加候作上拉住有法r 事应位利你声身国问马
女他Y比父xAHNs X边美对所金活回意到
z从j知又内因点Q三 定8Rb正或夫向德听
更得告并本q过记L让 打f人就者去原满体做
经K走如孩cG给使物 最笑部员等受k行一条
果动光门头见往自解成 处天能于名其发总母的
死手入路进心来h时力 多开已许d至由很界n
小与Z想代么分生口再 妈望次西风种带J实情
才这E我神格长觉间年 眼无不亲关结0友信下
却重己老2音字m呢明 之前高PB目太e9起
稜她也W用方子英每理 便四数期中C外样a海
们任`.replace(/\s/g,''))
const missing=new Set([58655,58580,58358,58550,58584,58393,58650,58459,58366,58367])
const map=new Map()
for(let c=58344;c<=58715;c++)if(!missing.has(c))map.set(String.fromCharCode(c),glyphs[map.size])
export function normalize(text,font){
 return text.replace(/[\ue000-\uf8ff]/g,c=>{
   if(font!=='dc027189e0ba4cd'||!map.has(c))throw Error('Chưa nhận dạng được phông chữ '+font)
   return map.get(c)
 })
}
