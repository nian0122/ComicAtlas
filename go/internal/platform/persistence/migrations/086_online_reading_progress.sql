-- 在线试读进度按来源作品与章节键保存；同一章节键在不同来源下互不覆盖。
CREATE TABLE online_reading_progress (
 source_id TEXT NOT NULL CHECK(length(source_id) BETWEEN 1 AND 64),
 work_key TEXT NOT NULL CHECK(length(work_key) BETWEEN 1 AND 200),
 chapter_key TEXT NOT NULL CHECK(length(chapter_key) BETWEEN 1 AND 200),
 page_number INTEGER NOT NULL CHECK(page_number BETWEEN 1 AND 1000000),
 updated_at TEXT NOT NULL,
 PRIMARY KEY(source_id,work_key,chapter_key)
);
