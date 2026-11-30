-- 在线书源管理元数据：分组、排序与隐藏；隐藏只影响发现入口。
CREATE TABLE online_source_meta (
 source_id TEXT PRIMARY KEY NOT NULL CHECK(length(source_id) BETWEEN 1 AND 64),
 group_name TEXT NOT NULL DEFAULT '',
 sort_order INTEGER NOT NULL DEFAULT 0,
 hidden INTEGER NOT NULL DEFAULT 0 CHECK(hidden IN (0,1)),
 updated_at TEXT NOT NULL
);