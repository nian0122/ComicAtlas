-- 收藏追踪：基线、新章节与自动下载开关；取消收藏时级联清理。
CREATE TABLE online_favorite_tracks (
 source_id TEXT NOT NULL CHECK(length(source_id) BETWEEN 1 AND 64),
 work_key TEXT NOT NULL CHECK(length(work_key) BETWEEN 1 AND 200),
 auto_download INTEGER NOT NULL DEFAULT 0 CHECK(auto_download IN (0,1)),
 baseline_done INTEGER NOT NULL DEFAULT 0 CHECK(baseline_done IN (0,1)),
 last_checked_at TEXT NOT NULL DEFAULT '',
 last_error TEXT NOT NULL DEFAULT '' CHECK(length(last_error) <= 200),
 latest_chapter_key TEXT NOT NULL DEFAULT '' CHECK(length(latest_chapter_key) <= 200),
 latest_chapter_title TEXT NOT NULL DEFAULT '' CHECK(length(latest_chapter_title) <= 500),
 updated_at TEXT NOT NULL,
 PRIMARY KEY(source_id, work_key),
 FOREIGN KEY(source_id, work_key) REFERENCES online_favorites(source_id, work_key) ON DELETE CASCADE
);
CREATE TABLE online_favorite_chapters (
 source_id TEXT NOT NULL,
 work_key TEXT NOT NULL,
 chapter_key TEXT NOT NULL CHECK(length(chapter_key) BETWEEN 1 AND 200),
 title TEXT NOT NULL DEFAULT '' CHECK(length(title) <= 500),
 baseline INTEGER NOT NULL DEFAULT 0 CHECK(baseline IN (0,1)),
 is_new INTEGER NOT NULL DEFAULT 0 CHECK(is_new IN (0,1)),
 auto_pending INTEGER NOT NULL DEFAULT 0 CHECK(auto_pending IN (0,1)),
 first_seen_at TEXT NOT NULL,
 PRIMARY KEY(source_id, work_key, chapter_key),
 FOREIGN KEY(source_id, work_key) REFERENCES online_favorites(source_id, work_key) ON DELETE CASCADE
);
CREATE INDEX online_favorite_chapters_new ON online_favorite_chapters(source_id, work_key, is_new);
