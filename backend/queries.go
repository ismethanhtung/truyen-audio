package main

var sections = map[string]string{
	"all":      "Tất cả thể loại",
	"dushi":    "Đô thị",
	"yanqing":  "Ngôn tình",
	"xuanhuan": "Huyền huyễn",
	"wuxia":    "Võ hiệp, tiên hiệp",
	"wangyou":  "Võng du",
	"junshi":   "Quân sự, lịch sử",
	"kehuan":   "Khoa học viễn tưởng",
	"tongren":  "Đồng nhân",
	"danmei":   "Đam mỹ, đồng nhân",
	"wenxue":   "Văn học",
	"qita":     "Khác",
}

const countSQL = `WITH sizes AS (
    SELECT cover_url, CASE
      WHEN REGEXP_LIKE(size_label,'^[0-9]+([.][0-9]+)?[[:space:]]*(GB|MB|KB|B)$','c')
      THEN CAST(TRIM(LEFT(size_label,CHAR_LENGTH(size_label)-CHAR_LENGTH(unit))) AS DECIMAL(40,8)) *
        CASE unit
          WHEN 'GB' THEN 1000 WHEN 'MB' THEN 1 WHEN 'KB' THEN 0.001 WHEN 'B' THEN 0.000001
        END
    END AS size_mb
    FROM (SELECT cover_url, UPPER(TRIM(file_size)) size_label,
      REGEXP_SUBSTR(UPPER(TRIM(file_size)),'[A-Z]+$') unit FROM source_catalog) source_sizes
  )
  SELECT COUNT(*) n, COUNT(NULLIF(cover_url,'')) covers, COUNT(size_mb) sized,
    SUM(size_mb) AS txt_mb FROM sizes`
