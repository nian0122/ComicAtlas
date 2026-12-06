-- 扩展仓库改为用户添加；安装记录保留名称、图标与来源仓库。
ALTER TABLE mihon_repository ADD COLUMN name TEXT NOT NULL DEFAULT '';
ALTER TABLE mihon_repository ADD COLUMN added_at TEXT NOT NULL DEFAULT '';
DELETE FROM mihon_repository;
ALTER TABLE mihon_extensions ADD COLUMN name TEXT NOT NULL DEFAULT '';
ALTER TABLE mihon_extensions ADD COLUMN icon_url TEXT NOT NULL DEFAULT '';
ALTER TABLE mihon_extensions ADD COLUMN repository_url TEXT NOT NULL DEFAULT '';
