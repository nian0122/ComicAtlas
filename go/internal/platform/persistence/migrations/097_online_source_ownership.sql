CREATE TABLE online_builtin_sources (
    source_id TEXT PRIMARY KEY,
    enabled INTEGER NOT NULL CHECK (enabled IN (0, 1))
);
INSERT INTO online_builtin_sources(source_id, enabled) VALUES ('komiic', 1);

-- 已卸载扩展的作品引用仍属于原包，来源归属需独立于安装记录保留。
CREATE TABLE mihon_source_owners (
    source_id TEXT PRIMARY KEY NOT NULL,
    package_name TEXT NOT NULL
);
INSERT INTO mihon_source_owners(source_id, package_name)
SELECT source_id, package_name FROM mihon_sources;
