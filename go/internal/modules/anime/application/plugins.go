package application

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"comicatlas.local/backend/internal/modules/anime/domain"
)

// ListPlugins 返回已安装插件与来源。
func (service *Service) ListPlugins(ctx context.Context) ([]domain.Plugin, error) {
	return service.store.ListPlugins(ctx)
}

// RemovePlugin 停止宿主进程并删除插件记录与不再被引用的包文件。
func (service *Service) RemovePlugin(ctx context.Context, id string) error {
	finishRemoving := service.markRemoving(id)
	unlock := service.lockPlugin(id)
	defer unlock()
	defer finishRemoving()
	plugin, err := service.store.GetPlugin(ctx, id)
	if err != nil {
		return err
	}
	if service.pluginHost != nil {
		if err = service.pluginHost.StopPlugin(ctx, id); err != nil {
			return err
		}
	}
	if err = service.store.RemovePlugin(ctx, id); err != nil {
		return err
	}
	service.cleanupPackage(id, plugin.PackagePath)
	return nil
}

const cleanupTimeout = 5 * time.Second

// cleanupPackage 总是使用独立有界后台上下文清理不再引用的包，并记录失败原因，避免取消任务漏清理。
func (service *Service) cleanupPackage(pluginID, storedPath string) {
	cleanupCtx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
	defer cancel()
	if err := service.removePackageIfUnused(cleanupCtx, storedPath); err != nil {
		service.logger.Warn("动漫插件包清理失败", "pluginId", pluginID, "error", err)
	}
}

// resolveStoredPluginPath 把数据库中的相对包路径解析为 plugins 目录内的绝对路径。
func resolveStoredPluginPath(dataDirectory, storedPath string) (string, error) {
	if strings.TrimSpace(storedPath) == "" {
		return "", errors.New("插件包路径为空")
	}
	target := storedPath
	if !filepath.IsAbs(target) {
		target = filepath.Join(dataDirectory, filepath.FromSlash(target))
	}
	target = filepath.Clean(target)
	pluginRoot := filepath.Join(filepath.Clean(dataDirectory), "plugins")
	relative, err := filepath.Rel(pluginRoot, target)
	if err != nil || relative == "." || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", errors.New("插件包必须位于数据目录的 plugins 子目录")
	}
	return target, nil
}

// removePackageIfUnused 仅在没有任何插件记录引用该包时删除文件。
func (service *Service) removePackageIfUnused(ctx context.Context, storedPath string) error {
	if strings.TrimSpace(storedPath) == "" {
		return nil
	}
	target, err := resolveStoredPluginPath(service.dataDirectory, storedPath)
	if err != nil {
		return err
	}
	plugins, err := service.store.ListPlugins(ctx)
	if err != nil {
		return err
	}
	for _, plugin := range plugins {
		referenced, resolveErr := resolveStoredPluginPath(service.dataDirectory, plugin.PackagePath)
		if resolveErr == nil && referenced == target {
			return nil
		}
	}
	if err = os.Remove(target); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
