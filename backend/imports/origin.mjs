export const originSql='INSERT INTO txt80_sources(source_id,url,story,content_hash,original_description,source_date,expected,received,note) VALUES(?,?,?,?,?,?,?,?,?)'
export function originArgs({key,url,hash,meta,warnings},id,size){
  return [key,url,id,hash,meta.description,meta.date,meta.expected,size,warnings.join(' · ')]
}
