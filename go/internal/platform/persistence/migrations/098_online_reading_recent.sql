-- 在线阅读历史投影：每个来源作品一行，供 /history 与本地历史并集排序。
CREATE TABLE online_reading_recent (
 source_id TEXT NOT NULL CHECK(length(source_id) BETWEEN 1 AND 64),
 work_key TEXT NOT NULL CHECK(length(work_key) BETWEEN 1 AND 200),
 title TEXT NOT NULL DEFAULT '' CHECK(length(title) <= 500),
 cover TEXT NOT NULL DEFAULT '' CHECK(length(cover) <= 2048),
 chapter_key TEXT NOT NULL CHECK(length(chapter_key) BETWEEN 1 AND 200),
 chapter_title TEXT NOT NULL DEFAULT '' CHECK(length(chapter_title) <= 500),
 page_number INTEGER NOT NULL CHECK(page_number BETWEEN 1 AND 1000000),
 updated_at TEXT NOT NULL,
 PRIMARY KEY(source_id,work_key)
);
CREATE INDEX online_reading_recent_updated_at ON online_reading_recent(updated_at DESC);

INSERT INTO online_reading_recent(source_id,work_key,title,cover,chapter_key,chapter_title,page_number,updated_at)
SELECT p.source_id,p.work_key,COALESCE(f.title,''),COALESCE(f.cover,''),p.chapter_key,'',p.page_number,p.updated_at
FROM online_reading_progress p
LEFT JOIN online_favorites f ON f.source_id=p.source_id AND f.work_key=p.work_key
WHERE p.chapter_key=(
  SELECT p2.chapter_key
  FROM online_reading_progress p2
  WHERE p2.source_id=p.source_id AND p2.work_key=p.work_key
  ORDER BY p2.updated_at DESC,p2.chapter_key DESC
  LIMIT 1
);
