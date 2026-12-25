package domain

import (
	"encoding/json"
	"strings"
)

func ValidateResourceTask(request ResourceTask, key string) error {
	validTarget := (request.Type == "image_lq" || request.Type == "hq_release") && (request.TargetType == "comic" || request.TargetType == "chapter") && request.ComicID != ""
	validTarget = validTarget || request.Type == "metadata_batch" && request.TargetType == "batch_preview" && request.ComicID == "" && request.Payload == "{}"
	validTarget = validTarget || request.Type == "command_batch" && (request.TargetType == "image_lq" || request.TargetType == "metadata_refresh" || request.TargetType == "video_transcode" || request.TargetType == "hq_release" || request.TargetType == "comic_trash" || request.TargetType == "chapter_trash" || request.TargetType == "media_trash" || request.TargetType == "trash_restore" || request.TargetType == "trash_purge") && request.ComicID == "" && request.Payload == "{}"
	validTarget = validTarget || request.Type == "import_batch" && request.TargetType == "import_batch" && request.ComicID == "" && request.Payload == "{}"
	validTarget = validTarget || request.Type == "online_download" && request.TargetType == "online_chapter" && request.ComicID == "" && request.Payload != "{}"
	validTarget = validTarget || request.Type == "mihon_install" && request.TargetType == "mihon_package" && request.ComicID == "" && request.Payload != "{}"
	validTarget = validTarget || request.Type == "cloudstream_install" && request.TargetType == "cloudstream_plugin" && request.ComicID == "" && request.Payload != "{}"
	validTarget = validTarget || request.Type == "lifecycle" && (request.TargetType == "comic" || request.TargetType == "chapter" || request.TargetType == "media") && request.ComicID != ""
	validTarget = validTarget || request.Type == "lifecycle_audit" && request.TargetType == "trash_entry" && request.ComicID != "" && request.Payload == "{}"
	validTarget = validTarget || request.Type == "metadata_refresh" && request.TargetType == "comic" && request.TargetID == request.ComicID && request.ComicID != "" && request.Payload == "{}"
	validTarget = validTarget || request.Type == "metadata_sync" && request.TargetType == "comic" && request.TargetID == request.ComicID && request.ComicID != "" && request.Payload == "{}"
	validTarget = validTarget || request.Type == "recovery_repair" && request.TargetType == "comic" && request.TargetID == request.ComicID && request.ComicID != ""
	validTarget = validTarget || request.Type == "ai_analysis" && request.TargetType == "comic" && request.TargetID == request.ComicID && request.ComicID != ""
	validTarget = validTarget || request.Type == "media_upload" && request.TargetType == "upload_session" && request.TargetID != "" && request.ComicID != "" && request.Payload == "{}"
	validTarget = validTarget || request.Type == "video_transcode" && (request.TargetType == "comic" || request.TargetType == "chapter" || request.TargetType == "media") && request.ComicID != "" && request.Payload == "{}"
	validTarget = validTarget || request.Type == "archive_export" && request.TargetType == "comic" && request.TargetID == request.ComicID && request.ComicID != ""
	validTarget = validTarget || (request.Type == "storage_refresh" || request.Type == "disk_recovery") && request.TargetType == "storage" && request.TargetID == "media" && request.ComicID == "" && request.Payload == "{}"
	validTarget = validTarget || request.Type == "directory_scan" && request.TargetType == "import_root" && request.ComicID == ""
	validTarget = validTarget || request.Type == "directory_move" && request.TargetType == "directory_preview" && request.ComicID == "" && request.Payload == "{}"
	if !validTarget || request.SourcePath != "" || request.TargetID == "" || len(request.TargetID) > 128 || len(request.ComicID) > 128 || len(request.Title) > 500 || len(key) > 128 || len(request.Payload) > 4096 || !json.Valid([]byte(request.Payload)) {
		return ErrValidation
	}
	var payload map[string]json.RawMessage
	if json.Unmarshal([]byte(request.Payload), &payload) != nil || payload == nil {
		return ErrValidation
	}
	if request.Type == "online_download" && !validOnlineDownloadPayload(payload) {
		return ErrValidation
	}
	if request.Type == "mihon_install" && !validMihonInstallPayload(payload) {
		return ErrValidation
	}
	if request.Type == "cloudstream_install" && !validCloudStreamInstallPayload(payload, request.TargetID) {
		return ErrValidation
	}
	return nil
}

// 动漫插件安装请求体固定包含插件 id 与目标版本。
func validCloudStreamInstallPayload(payload map[string]json.RawMessage, targetID string) bool {
	if len(payload) != 2 {
		return false
	}
	var pluginID string
	for _, key := range []string{"pluginId", "version"} {
		value, exists := payload[key]
		if !exists {
			return false
		}
		var text string
		if json.Unmarshal(value, &text) != nil || strings.TrimSpace(text) == "" || len(text) > 200 {
			return false
		}
		if key == "pluginId" {
			pluginID = text
		}
	}
	return pluginID == targetID
}

// 扩展安装请求体固定包含包名与目录版本码；任务键即包名。
func validMihonInstallPayload(payload map[string]json.RawMessage) bool {
	packageName, exists := payload["packageName"]
	if !exists {
		return false
	}
	var name string
	if json.Unmarshal(packageName, &name) != nil || strings.TrimSpace(name) == "" || len(name) > 128 {
		return false
	}
	versionCode, exists := payload["versionCode"]
	if !exists {
		return false
	}
	var code int64
	return json.Unmarshal(versionCode, &code) == nil && code > 0
}

// 在线下载的来源标识放在请求体里；target_id 只保存稳定任务键。
func validOnlineDownloadPayload(payload map[string]json.RawMessage) bool {
	for _, key := range []string{"sourceId", "workKey", "chapterKey"} {
		value, exists := payload[key]
		if !exists {
			return false
		}
		var text string
		if json.Unmarshal(value, &text) != nil || strings.TrimSpace(text) == "" || len(text) > 200 {
			return false
		}
	}
	return true
}
func StartStage(kind string, hasManifest bool) string {
	if kind == "ai_analysis" {
		return "preparing"
	}
	if kind == "directory_move" || kind == "metadata_batch" || kind == "image_lq" || kind == "hq_release" || kind == "video_transcode" || kind == "media_upload" || kind == "lifecycle" {
		return "processing"
	}
	if hasManifest {
		return "publishing"
	}
	return "scanning"
}
