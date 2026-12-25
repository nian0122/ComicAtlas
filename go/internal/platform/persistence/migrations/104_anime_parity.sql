-- 动漫在线对齐漫画在线：作品快照、收藏追更、观看进度与来源设置。
-- 旧 anime_plugin_sources 按注册顺序派生，协议 2 稳定 Provider ID 下直接清空缓存，由下次来源同步重建；插件记录保留。
DELETE FROM anime_plugin_sources;

CREATE TABLE anime_works (
 source_id TEXT NOT NULL CHECK(length(source_id)>0 AND length(source_id)<=200),
 work_key TEXT NOT NULL CHECK(length(work_key)=64),
 work_url TEXT NOT NULL CHECK(length(work_url)>0),
 title TEXT NOT NULL,
 poster_url TEXT,
 type TEXT,
 updated_at TEXT NOT NULL,
 PRIMARY KEY(source_id,work_key)
);

CREATE TABLE anime_favorites (
 source_id TEXT NOT NULL CHECK(length(source_id)>0 AND length(source_id)<=200),
 work_key TEXT NOT NULL CHECK(length(work_key)=64),
 source_name TEXT NOT NULL,
 created_at TEXT NOT NULL,
 updated_at TEXT NOT NULL,
 PRIMARY KEY(source_id,work_key),
 FOREIGN KEY(source_id,work_key) REFERENCES anime_works(source_id,work_key) ON DELETE CASCADE
);
CREATE INDEX anime_favorites_created ON anime_favorites(created_at DESC,source_id,work_key);

CREATE TABLE anime_favorite_tracks (
 source_id TEXT NOT NULL,
 work_key TEXT NOT NULL,
 baseline_done INTEGER NOT NULL DEFAULT 0 CHECK(baseline_done IN (0,1)),
 last_checked_at TEXT,
 last_error TEXT CHECK(last_error IS NULL OR length(last_error)<=200),
 latest_episode_key TEXT,
 latest_episode_title TEXT,
 updated_at TEXT NOT NULL,
 PRIMARY KEY(source_id,work_key),
 FOREIGN KEY(source_id,work_key) REFERENCES anime_favorites(source_id,work_key) ON DELETE CASCADE
);

CREATE TABLE anime_favorite_episodes (
 source_id TEXT NOT NULL,
 work_key TEXT NOT NULL CHECK(length(work_key)=64),
 episode_key TEXT NOT NULL CHECK(length(episode_key)=64),
 title TEXT NOT NULL DEFAULT '',
 season INTEGER,
 episode INTEGER,
 ordinal INTEGER NOT NULL CHECK(ordinal>=0),
 baseline INTEGER NOT NULL DEFAULT 0 CHECK(baseline IN (0,1)),
 is_new INTEGER NOT NULL DEFAULT 0 CHECK(is_new IN (0,1)),
 first_seen_at TEXT NOT NULL,
 PRIMARY KEY(source_id,work_key,episode_key),
 FOREIGN KEY(source_id,work_key) REFERENCES anime_favorites(source_id,work_key) ON DELETE CASCADE
);
CREATE INDEX anime_favorite_episodes_new ON anime_favorite_episodes(is_new,first_seen_at DESC,source_id,work_key,episode_key);

CREATE TABLE anime_watch_progress (
 source_id TEXT NOT NULL,
 work_key TEXT NOT NULL CHECK(length(work_key)=64),
 episode_key TEXT NOT NULL CHECK(length(episode_key)=64),
 episode_title TEXT NOT NULL DEFAULT '',
 episode_ordinal INTEGER NOT NULL DEFAULT 0 CHECK(episode_ordinal>=0),
 position_ms INTEGER NOT NULL CHECK(position_ms>=0),
 duration_ms INTEGER NOT NULL CHECK(duration_ms>=0),
 completed INTEGER NOT NULL DEFAULT 0 CHECK(completed IN (0,1)),
 updated_at TEXT NOT NULL,
 PRIMARY KEY(source_id,work_key,episode_key),
 FOREIGN KEY(source_id,work_key) REFERENCES anime_works(source_id,work_key) ON DELETE CASCADE
);
CREATE INDEX anime_watch_progress_work ON anime_watch_progress(source_id,work_key,updated_at DESC,episode_key);

CREATE TABLE anime_source_settings (
 source_id TEXT PRIMARY KEY NOT NULL CHECK(length(source_id)>0 AND length(source_id)<=200),
 enabled INTEGER NOT NULL DEFAULT 1 CHECK(enabled IN (0,1)),
 hidden INTEGER NOT NULL DEFAULT 0 CHECK(hidden IN (0,1)),
 group_name TEXT NOT NULL DEFAULT '' CHECK(length(group_name)<=40),
 sort_order INTEGER NOT NULL DEFAULT 0 CHECK(sort_order BETWEEN -1000000 AND 1000000),
 updated_at TEXT NOT NULL
);
