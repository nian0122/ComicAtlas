-- 在线章节状态：已读与书签只属于来源作品，不要求已下载到本地。
CREATE TABLE online_chapter_states (
 source_id TEXT NOT NULL CHECK(length(source_id) BETWEEN 1 AND 64),
 work_key TEXT NOT NULL CHECK(length(work_key) BETWEEN 1 AND 200),
 chapter_key TEXT NOT NULL CHECK(length(chapter_key) BETWEEN 1 AND 200),
 read_at TEXT NOT NULL DEFAULT '',
 bookmarked_at TEXT NOT NULL DEFAULT '',
 PRIMARY KEY(source_id,work_key,chapter_key)
);
CREATE INDEX online_chapter_states_work ON online_chapter_states(source_id,work_key);
