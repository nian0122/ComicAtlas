-- 在线来源映射：同一来源作品只对应一本本地作品，来源章节键唯一对应本地章节。
CREATE TABLE online_work_map (
 source_id TEXT NOT NULL CHECK(length(source_id) BETWEEN 1 AND 64),
 work_key TEXT NOT NULL CHECK(length(work_key) BETWEEN 1 AND 200),
 comic_id TEXT NOT NULL REFERENCES comics(id) ON DELETE CASCADE,
 created_at TEXT NOT NULL,
 PRIMARY KEY(source_id,work_key)
);
CREATE TABLE online_chapter_map (
 source_id TEXT NOT NULL CHECK(length(source_id) BETWEEN 1 AND 64),
 work_key TEXT NOT NULL CHECK(length(work_key) BETWEEN 1 AND 200),
 chapter_key TEXT NOT NULL CHECK(length(chapter_key) BETWEEN 1 AND 200),
 comic_id TEXT NOT NULL REFERENCES comics(id) ON DELETE CASCADE,
 chapter_id TEXT NOT NULL UNIQUE REFERENCES chapters(id) ON DELETE CASCADE,
 created_at TEXT NOT NULL,
 PRIMARY KEY(source_id,work_key,chapter_key)
);