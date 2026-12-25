-- 动漫插件使用独立存储；安装任务复用并行下载 lane，同插件只允许一个活跃安装任务。
CREATE TABLE anime_repositories (
 id TEXT PRIMARY KEY NOT NULL,
 url TEXT NOT NULL UNIQUE,
 name TEXT NOT NULL,
 icon_url TEXT,
 added_at TEXT NOT NULL
);
CREATE TABLE anime_plugins (
 id TEXT PRIMARY KEY NOT NULL,
 repository_id TEXT,
 name TEXT NOT NULL,
 version TEXT,
 language TEXT,
 package_sha256 TEXT NOT NULL,
 package_path TEXT NOT NULL,
 icon_url TEXT,
 installed_at TEXT NOT NULL,
 updated_at TEXT NOT NULL,
 FOREIGN KEY(repository_id) REFERENCES anime_repositories(id) ON DELETE SET NULL
);
CREATE TABLE anime_plugin_sources (
 id TEXT PRIMARY KEY NOT NULL,
 plugin_id TEXT NOT NULL,
 provider_key TEXT NOT NULL,
 name TEXT NOT NULL,
 language TEXT,
 icon_url TEXT,
 UNIQUE(plugin_id,provider_key),
 FOREIGN KEY(plugin_id) REFERENCES anime_plugins(id) ON DELETE CASCADE
);

CREATE TABLE tasks_next (
 id TEXT PRIMARY KEY NOT NULL, type TEXT NOT NULL CHECK(type IN ('directory_import','archive_import','image_lq','storage_refresh','hq_release','directory_scan','archive_export','video_transcode','media_upload','metadata_refresh','lifecycle','lifecycle_audit','metadata_sync','metadata_batch','command_batch','directory_move','directory_preflight','disk_recovery','recovery_repair','ai_analysis','import_batch','online_download','mihon_install','cloudstream_install')),
 source_path TEXT NOT NULL, title TEXT NOT NULL, comic_id TEXT NOT NULL,
 status TEXT NOT NULL CHECK(status IN ('queued','running','cancelling','cancelled','succeeded','failed')),
 stage TEXT NOT NULL, attempt INTEGER NOT NULL DEFAULT 0, total_count INTEGER, completed_count INTEGER NOT NULL DEFAULT 0,
 error_code TEXT, manifest TEXT, idempotency_key TEXT UNIQUE, request_key TEXT NOT NULL,
 created_at TEXT NOT NULL, started_at TEXT, finished_at TEXT,
 title_explicit INTEGER NOT NULL DEFAULT 1 CHECK(title_explicit IN (0,1)),
 target_type TEXT NOT NULL DEFAULT '', target_id TEXT NOT NULL DEFAULT '', request_json TEXT,
 CHECK ((type IN ('directory_import','archive_import') AND source_path<>'' AND target_type='' AND target_id='' AND (request_json IS NULL OR (json_valid(request_json) AND json_type(request_json)='object')))
 OR (type IN ('image_lq','hq_release') AND source_path='' AND target_type IN ('comic','chapter') AND target_id<>'' AND request_json IS NOT NULL AND json_valid(request_json) AND json_type(request_json)='object')
 OR (type IN('storage_refresh','disk_recovery') AND source_path='' AND comic_id='' AND target_type='storage' AND target_id='media' AND request_json='{}')
 OR (type='directory_scan' AND source_path='' AND comic_id='' AND target_type='import_root' AND target_id<>'' AND request_json IS NOT NULL AND json_valid(request_json) AND json_type(request_json)='object')
 OR (type='lifecycle_audit' AND source_path='' AND target_type='trash_entry' AND comic_id<>'' AND target_id<>'' AND request_json='{}')
 OR (type='lifecycle' AND source_path='' AND target_type IN ('comic','chapter','media') AND comic_id<>'' AND target_id<>'' AND request_json IS NOT NULL AND json_valid(request_json) AND json_type(request_json)='object')
 OR (type='metadata_refresh' AND source_path='' AND target_type='comic' AND comic_id=target_id AND comic_id<>'' AND request_json='{}')
 OR (type='metadata_sync' AND source_path='' AND target_type='comic' AND comic_id=target_id AND comic_id<>'' AND request_json='{}')
 OR (type='metadata_batch' AND source_path='' AND comic_id='' AND target_type='batch_preview' AND target_id<>'' AND request_json='{}')
 OR (type='command_batch' AND source_path='' AND comic_id='' AND target_type IN('image_lq','metadata_refresh','video_transcode','hq_release','comic_trash','chapter_trash','media_trash','trash_restore','trash_purge') AND target_id<>'' AND request_json='{}')
 OR (type='media_upload' AND source_path='' AND target_type='upload_session' AND comic_id<>'' AND target_id<>'' AND request_json='{}')
 OR (type='video_transcode' AND source_path='' AND target_type IN ('comic','chapter','media') AND target_id<>'' AND comic_id<>'' AND request_json='{}')
 OR (type IN('directory_move','directory_preflight') AND source_path='' AND comic_id='' AND target_type='directory_preview' AND target_id<>'' AND request_json='{}')
 OR (type='ai_analysis' AND source_path='' AND target_type='comic' AND comic_id=target_id AND comic_id<>'' AND request_json IS NOT NULL AND json_valid(request_json) AND json_type(request_json)='object')
 OR (type='recovery_repair' AND source_path='' AND target_type='comic' AND comic_id=target_id AND comic_id<>'' AND request_json IS NOT NULL AND json_valid(request_json) AND json_type(request_json)='object' AND json_type(request_json,'$.version') IS 'integer' AND json_extract(request_json,'$.version')>0 AND json_type(request_json,'$.structureVersion') IS 'integer' AND json_extract(request_json,'$.structureVersion')>0)
 OR (type='archive_export' AND source_path='' AND target_type='comic' AND comic_id=target_id AND comic_id<>'' AND request_json IS NOT NULL AND json_valid(request_json) AND json_type(request_json)='object')
 OR (type='import_batch' AND source_path='' AND comic_id='' AND target_type='import_batch' AND target_id<>'' AND request_json='{}')
 OR (type='online_download' AND source_path='' AND comic_id='' AND target_type='online_chapter' AND target_id<>'' AND request_json IS NOT NULL AND json_valid(request_json) AND json_type(request_json)='object'
     AND json_type(request_json,'$.sourceId') IS 'text' AND json_type(request_json,'$.workKey') IS 'text' AND json_type(request_json,'$.chapterKey') IS 'text')
 OR (type='mihon_install' AND source_path='' AND comic_id='' AND target_type='mihon_package' AND target_id<>'' AND request_json IS NOT NULL AND json_valid(request_json) AND json_type(request_json)='object'
     AND json_type(request_json,'$.packageName') IS 'text' AND json_type(request_json,'$.versionCode') IS 'integer')
 OR (type='cloudstream_install' AND source_path='' AND comic_id='' AND target_type='cloudstream_plugin' AND target_id<>'' AND request_json IS NOT NULL AND json_valid(request_json) AND json_type(request_json)='object'
     AND json_type(request_json,'$.pluginId') IS 'text'))
);
INSERT INTO tasks_next SELECT * FROM tasks;
DROP TRIGGER recovery_result_insert;
DROP TRIGGER recovery_result_update;
DROP TRIGGER ai_result_guard;
DROP TABLE tasks;
ALTER TABLE tasks_next RENAME TO tasks;
CREATE INDEX tasks_queue ON tasks(status,created_at,id);
CREATE INDEX tasks_recent ON tasks(created_at DESC,id DESC);
CREATE INDEX tasks_type_recent ON tasks(type,created_at DESC,id DESC);
CREATE INDEX tasks_active_comic ON tasks(comic_id,type) WHERE status IN ('queued','running','cancelling');
CREATE UNIQUE INDEX tasks_active_source ON tasks(source_path) WHERE type IN ('directory_import','archive_import') AND status IN ('queued','running','cancelling');
CREATE UNIQUE INDEX tasks_active_target ON tasks(type,target_type,target_id) WHERE type IN ('image_lq','storage_refresh','hq_release','directory_scan','archive_export','video_transcode','media_upload','metadata_refresh','lifecycle','lifecycle_audit','metadata_sync','metadata_batch','command_batch','directory_move','directory_preflight','disk_recovery','recovery_repair','ai_analysis','online_download','mihon_install','cloudstream_install') AND status IN ('queued','running','cancelling');
CREATE UNIQUE INDEX tasks_active_import_batch ON tasks(type,target_id) WHERE type='import_batch' AND status IN ('queued','running','cancelling');
CREATE TRIGGER task_events_after_insert AFTER INSERT ON tasks BEGIN
    INSERT INTO task_events(task_id,event_type,status,stage,attempt,total_count,completed_count,error_code,occurred_at)
    VALUES(NEW.id,'created',NEW.status,NEW.stage,NEW.attempt,NEW.total_count,NEW.completed_count,NEW.error_code,NEW.created_at);
END;
CREATE TRIGGER task_events_after_update AFTER UPDATE ON tasks
WHEN OLD.status IS NOT NEW.status OR OLD.stage IS NOT NEW.stage OR OLD.attempt IS NOT NEW.attempt
  OR OLD.error_code IS NOT NEW.error_code
  OR OLD.total_count IS NOT NEW.total_count
  OR (OLD.completed_count IS NOT NEW.completed_count
      AND (NEW.completed_count / CASE WHEN NEW.total_count > 0 THEN max(1, NEW.total_count / 100) ELSE 100 END)
       != (OLD.completed_count / CASE WHEN OLD.total_count > 0 THEN max(1, OLD.total_count / 100) ELSE 100 END))
BEGIN
    INSERT INTO task_events(task_id,event_type,status,stage,attempt,total_count,completed_count,error_code,occurred_at)
    VALUES(NEW.id,
      CASE WHEN OLD.status='failed' AND NEW.status='queued' THEN 'retry_queued'
           WHEN NEW.status IS NOT OLD.status THEN 'status_changed'
           WHEN NEW.stage IS NOT OLD.stage THEN 'stage_changed'
           ELSE 'progress_updated' END,
      NEW.status,NEW.stage,NEW.attempt,NEW.total_count,NEW.completed_count,NEW.error_code,
      strftime('%Y-%m-%dT%H:%M:%f000Z','now'));
END;
CREATE TRIGGER recovery_result_insert BEFORE INSERT ON recovery_results
WHEN NOT EXISTS(SELECT 1 FROM recovery_runs r JOIN tasks t ON t.id=r.task_id WHERE r.task_id=NEW.task_id AND r.sealed=1 AND t.type='disk_recovery' AND t.status='running' AND t.attempt=NEW.task_attempt)
BEGIN SELECT RAISE(ABORT,'恢复执行已失效'); END;
CREATE TRIGGER recovery_result_update BEFORE UPDATE ON recovery_results
WHEN OLD.status<>'error' OR NEW.task_attempt<=OLD.task_attempt OR NEW.try_count<>OLD.try_count+1
 OR NOT EXISTS(SELECT 1 FROM recovery_runs r JOIN tasks t ON t.id=r.task_id WHERE r.task_id=NEW.task_id AND r.sealed=1 AND t.type='disk_recovery' AND t.status='running' AND t.attempt=NEW.task_attempt)
BEGIN SELECT RAISE(ABORT,'恢复结果不能被改写'); END;
CREATE TRIGGER ai_result_guard BEFORE UPDATE OF result_request_json,candidate_json,task_attempt,completed_at ON ai_runs
WHEN OLD.candidate_json IS NOT NULL OR NEW.candidate_json IS NULL OR NOT EXISTS(SELECT 1 FROM tasks t WHERE t.id=NEW.task_id AND t.type='ai_analysis' AND t.status='running' AND t.attempt=NEW.task_attempt)
BEGIN SELECT RAISE(ABORT,'AI 候选提交已失效'); END;
