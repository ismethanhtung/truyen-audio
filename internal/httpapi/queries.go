package httpapi

var sections = map[string]string{"all": "Tất cả thể loại", "dushi": "Đô thị", "yanqing": "Ngôn tình", "xuanhuan": "Huyền huyễn", "wuxia": "Võ hiệp, tiên hiệp", "wangyou": "Võng du", "junshi": "Quân sự, lịch sử", "kehuan": "Khoa học viễn tưởng", "danmei": "Đam mỹ, đồng nhân", "wenxue": "Văn học", "qita": "Khác"}

const dataset = `WITH library AS (
  SELECT s.id, NULL AS source_key, s.id AS source_number,
    s.title COLLATE utf8mb4_0900_ai_ci AS title, s.author COLLATE utf8mb4_0900_ai_ci AS author,
    COALESCE(m.original_title,'') COLLATE utf8mb4_0900_ai_ci AS originalTitle,
    COALESCE(m.genre,CASE WHEN s.id=2 THEN 'Tiên hiệp' WHEN s.id<=4 THEN 'Truyện ngắn' ELSE 'Chưa phân loại' END) COLLATE utf8mb4_0900_ai_ci AS genre,
    COALESCE(m.description,'') COLLATE utf8mb4_0900_ai_ci AS description,
    '' AS remote_cover,(i.cover_hash IS NOT NULL OR i.cover IS NOT NULL) AS hasCover,
    COUNT(p.id) AS total,COUNT(p.active_audio) AS audioCount
  FROM stories s
  LEFT JOIN book_metadata m ON m.story=s.id
  LEFT JOIN story_imports i ON i.story=s.id
  LEFT JOIN pages p ON p.story=s.id AND p.published=1
  GROUP BY s.id
  UNION ALL
  SELECT NULL,c.source_id,c.source_number,c.title,c.author,c.original_title,
    (CASE c.section WHEN 'dushi' THEN 'Đô thị' WHEN 'yanqing' THEN 'Ngôn tình' WHEN 'xuanhuan' THEN 'Huyền huyễn' WHEN 'wuxia' THEN 'Võ hiệp, tiên hiệp' WHEN 'wangyou' THEN 'Võng du' WHEN 'junshi' THEN 'Quân sự, lịch sử' WHEN 'kehuan' THEN 'Khoa học viễn tưởng' WHEN 'danmei' THEN 'Đam mỹ, đồng nhân' WHEN 'wenxue' THEN 'Văn học' WHEN 'qita' THEN 'Khác' ELSE 'Chưa phân loại' END) COLLATE utf8mb4_0900_ai_ci,'',c.cover_url,0,0,0
  FROM studio_source_catalog c
  WHERE NOT EXISTS (
    SELECT 1 FROM txt80_sources t JOIN stories s ON s.id=t.story
    WHERE t.source_id=c.source_id COLLATE utf8mb4_0900_as_cs
  )
)`
const countSQL = `WITH sizes AS (
    SELECT cover_url,CASE
      WHEN REGEXP_LIKE(size_label,'^[0-9]+([.][0-9]+)?[[:space:]]*(GB|MB|KB|B)$','c')
      THEN CAST(TRIM(LEFT(size_label,CHAR_LENGTH(size_label)-CHAR_LENGTH(unit))) AS DECIMAL(40,8)) *
        CASE unit
          WHEN 'GB' THEN 1000 WHEN 'MB' THEN 1 WHEN 'KB' THEN 0.001 WHEN 'B' THEN 0.000001
        END
    END AS size_mb
    FROM (SELECT cover_url,UPPER(TRIM(file_size)) size_label,
      REGEXP_SUBSTR(UPPER(TRIM(file_size)),'[A-Z]+$') unit FROM studio_source_catalog) source_sizes
  )
  SELECT COUNT(*) n,COUNT(NULLIF(cover_url,'')) covers,COUNT(size_mb) sized,
    SUM(size_mb) AS txt_mb FROM sizes`
