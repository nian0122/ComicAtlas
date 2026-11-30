-- 扩展来源的稳定引用：不透明键到扩展原始定位的持久映射。
CREATE TABLE mihon_work_refs(
  source_id TEXT NOT NULL,
  work_key TEXT NOT NULL,
  raw_key TEXT NOT NULL,
  created_at TEXT NOT NULL,
  PRIMARY KEY(source_id, work_key),
  UNIQUE(source_id, raw_key)
);
CREATE TABLE mihon_chapter_refs(
  source_id TEXT NOT NULL,
  work_key TEXT NOT NULL,
  chapter_key TEXT NOT NULL,
  raw_key TEXT NOT NULL,
  created_at TEXT NOT NULL,
  PRIMARY KEY(source_id, work_key, chapter_key),
  UNIQUE(source_id, work_key, raw_key)
);
