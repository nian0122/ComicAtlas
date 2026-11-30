-- 默认规则只播种一次：删除默认规则后重启不再回填。
CREATE TABLE online_source_seed (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    seeded_at TEXT NOT NULL
);
