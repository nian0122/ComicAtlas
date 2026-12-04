-- Komiic 内置适配器已移除；清理其启停归属与分组元数据。
DELETE FROM online_builtin_sources WHERE source_id = 'komiic';
DELETE FROM online_source_meta WHERE source_id = 'komiic';
