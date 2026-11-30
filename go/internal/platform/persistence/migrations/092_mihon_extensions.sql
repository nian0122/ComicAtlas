-- 扩展安装记录、来源状态与仓库签名指纹。
CREATE TABLE mihon_extensions(
  package_name TEXT PRIMARY KEY NOT NULL,
  version_name TEXT NOT NULL,
  version_code INTEGER NOT NULL,
  extension_api TEXT NOT NULL,
  signer_fingerprint TEXT NOT NULL,
  apk_sha256 TEXT NOT NULL,
  apk_path TEXT NOT NULL,
  installed_at TEXT NOT NULL
);
CREATE TABLE mihon_sources(
  source_id TEXT PRIMARY KEY NOT NULL,
  package_name TEXT NOT NULL REFERENCES mihon_extensions(package_name) ON DELETE CASCADE,
  name TEXT NOT NULL,
  language TEXT NOT NULL,
  enabled INTEGER NOT NULL DEFAULT 1 CHECK(enabled IN (0,1))
);
CREATE TABLE mihon_repository(
  repository_url TEXT PRIMARY KEY NOT NULL,
  signing_key_fingerprint TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
