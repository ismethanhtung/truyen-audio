import {json} from './api.js'

const origin=document.documentElement.dataset.api || ''
const demo=origin==='demo'
export async function getBooks(){
  const books=await json(demo?'/stories.json':origin+'/api/books')
  if(!Array.isArray(books))throw Error('Danh mục không hợp lệ')
  return books
}
export function total(book){return book.total ?? book.chapters?.length ?? 0}
export function audioCount(book){return book.audioCount ?? book.chapters?.filter(c=>c.audio).length ?? 0}
export function genreOf(book){
  return book.genre || (book.id===2?'Tiên hiệp':book.id<=4?'Truyện ngắn':'Chưa phân loại')
}
export function coverUrl(book){
  if(book.hasCover && !demo)return origin+'/api/books/'+book.id+'/cover'
  return book.id===2?'/kiem.png':''
}
