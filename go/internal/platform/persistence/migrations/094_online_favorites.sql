-- 在线收藏：保存来源作品快照，不要求已下载到本地书库。
CREATE TABLE online_favorites (
 source_id TEXT NOT NULL CHECK(length(source_id) BETWEEN 1 AND 64),
 work_key TEXT NOT NULL CHECK(length(work_key) BETWEEN 1 AND 200),
 title TEXT NOT NULL CHECK(length(title) BETWEEN 1 AND 500),
 author TEXT NOT NULL DEFAULT '' CHECK(length(author) <= 200),
 cover TEXT NOT NULL DEFAULT '' CHECK(length(cover) <= 2048),
 created_at TEXT NOT NULL,
 PRIMARY KEY(source_id, work_key)
);
CREATE INDEX online_favorites_created_at ON online_favorites(created_at DESC);
