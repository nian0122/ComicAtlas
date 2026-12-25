package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"comicatlas.local/backend/internal/modules/anime/domain"
)

// SubmitInstall 重新读取实时目录确认条目与版本，再受理安装任务。
func (service *Service) SubmitInstall(ctx context.Context, pluginID string) (string, error) {
	entry, err := service.findCatalogEntry(ctx, pluginID)
	if err != nil {
		return "", err
	}
	if service.tasks == nil {
		return "", domain.NewError(domain.ErrHostUnavailable, "动漫插件安装任务未配置", errors.New("安装任务队列未配置"))
	}
	return service.tasks.SubmitInstall(ctx, entry.ID, entry.Version)
}

// Install 执行插件安装/更新：确认目录、下载校验、宿主加载成功后写入数据库并替换旧包。
func (service *Service) Install(ctx context.Context, pluginID, version string) error {
	generation, err := service.beginInstall(pluginID)
	if err != nil {
		return err
	}
	unlock := service.lockPlugin(pluginID)
	defer unlock()
	if !service.installStillValid(pluginID, generation) {
		return service.uninstalledError()
	}
	if service.pluginHost == nil || !service.pluginHost.Configured() {
		return domain.NewError(domain.ErrHostUnavailable, "动漫宿主未配置", errors.New("CloudStream 宿主未配置"))
	}
	entry, err := service.findCatalogEntry(ctx, pluginID)
	if err != nil {
		return err
	}
	if strings.TrimSpace(version) == "" || entry.Version != version {
		return domain.NewError(domain.ErrCatalogInvalid, "插件版本已更新，请重新发起安装", nil)
	}
	if service.packages == nil {
		return domain.NewError(domain.ErrDownloadRestricted, "", errors.New("插件包下载器未配置"))
	}
	tempPath, digest, err := service.packages.Download(ctx, entry.URL, service.maxPackageBytes)
	if err != nil {
		return err
	}
	removeTemp := true
	defer func() {
		if removeTemp {
			_ = os.Remove(tempPath)
		}
	}()
	if err = domain.VerifyPackageHash(entry.FileHash, digest); err != nil {
		return err
	}
	digest = strings.ToLower(digest)
	if len(digest) != 64 {
		return domain.NewError(domain.ErrPackageHash, "", errors.New("插件包摘要格式无效"))
	}
	if _, err = hex.DecodeString(digest); err != nil {
		return domain.NewError(domain.ErrPackageHash, "", err)
	}
	pluginsDirectory := filepath.Join(service.dataDirectory, "plugins")
	if err = os.MkdirAll(pluginsDirectory, 0o750); err != nil {
		return err
	}
	relativePath := "plugins/" + digest + ".cs3"
	targetPath := filepath.Join(pluginsDirectory, digest+".cs3")
	if err = persistPackage(tempPath, targetPath); err != nil {
		return err
	}
	removeTemp = false
	if !service.installStillValid(pluginID, generation) {
		service.cleanupPackage(pluginID, relativePath)
		return service.uninstalledError()
	}
	old, oldErr := service.store.GetPlugin(ctx, pluginID)
	existed := oldErr == nil
	if oldErr != nil && !errors.Is(oldErr, domain.ErrPluginNotFound) {
		service.cleanupPackage(pluginID, relativePath)
		return oldErr
	}
	now := service.timestamp()
	installedAt := now
	if existed && old.InstalledAt != "" {
		installedAt = old.InstalledAt
	}
	candidate := domain.Plugin{
		ID: entry.ID, RepositoryID: entry.RepositoryID, Name: entry.Name, Version: entry.Version,
		Language: entry.Language, IconURL: entry.IconURL, PackageSHA256: digest, PackagePath: relativePath,
		InstalledAt: installedAt, UpdatedAt: now,
	}
	if !service.installStillValid(pluginID, generation) {
		service.cleanupPackage(pluginID, relativePath)
		return service.uninstalledError()
	}
	prepared, err := service.pluginHost.PreparePlugin(ctx, candidate)
	if err != nil {
		service.cleanupPackage(pluginID, relativePath)
		return err
	}
	providers := prepared.Providers()
	if len(providers) == 0 {
		_ = prepared.Abort()
		service.cleanupPackage(pluginID, relativePath)
		return domain.NewError(domain.ErrPluginLoad, "", errors.New("插件未提供可用提供商"))
	}
	sources := make([]domain.Source, 0, len(providers))
	for _, provider := range providers {
		if strings.TrimSpace(provider.ID) == "" {
			_ = prepared.Abort()
			service.cleanupPackage(pluginID, relativePath)
			return domain.NewError(domain.ErrPluginLoad, "", errors.New("插件提供商元数据无效"))
		}
		sourceDigest := sha256.Sum256([]byte(entry.ID + "\x00" + provider.ID))
		sources = append(sources, domain.Source{
			ID: hex.EncodeToString(sourceDigest[:]), PluginID: entry.ID, ProviderKey: provider.ID,
			Name: provider.Name, Language: provider.Lang, IconURL: entry.IconURL,
		})
	}
	candidate.Sources = sources
	if !service.installStillValid(pluginID, generation) {
		_ = prepared.Abort()
		service.cleanupPackage(pluginID, relativePath)
		return service.uninstalledError()
	}
	if err = service.store.SavePlugin(ctx, candidate); err != nil {
		_ = prepared.Abort()
		service.cleanupPackage(pluginID, relativePath)
		return err
	}
	if err = prepared.Commit(ctx); err != nil {
		service.rollbackPluginRecord(pluginID, old, existed)
		_ = prepared.Abort()
		service.cleanupPackage(pluginID, relativePath)
		return err
	}
	if existed && old.PackagePath != "" && old.PackagePath != relativePath {
		service.cleanupPackage(pluginID, old.PackagePath)
	}
	return nil
}

func (service *Service) rollbackPluginRecord(pluginID string, old domain.Plugin, existed bool) {
	cleanupCtx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
	defer cancel()
	var err error
	if existed {
		err = service.store.SavePlugin(cleanupCtx, old)
	} else {
		err = service.store.RemovePlugin(cleanupCtx, pluginID)
		if errors.Is(err, domain.ErrPluginNotFound) {
			err = nil
		}
	}
	if err != nil {
		service.logger.Warn("动漫插件安装回滚失败", "pluginId", pluginID, "error", err)
	}
}

// persistPackage 把临时包转为内容寻址的最终文件；同摘要文件已存在时复用并删除临时包。
func persistPackage(source, target string) error {
	if info, err := os.Stat(target); err == nil {
		if info.IsDir() {
			return errors.New("插件包目标路径不是普通文件")
		}
		return os.Remove(source)
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.Rename(source, target); err == nil {
		return nil
	}
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	temporary, err := os.CreateTemp(filepath.Dir(target), ".package-*.tmp")
	if err != nil {
		return err
	}
	temporaryName := temporary.Name()
	cleanup := true
	defer func() {
		_ = temporary.Close()
		if cleanup {
			_ = os.Remove(temporaryName)
		}
	}()
	if _, err = io.Copy(temporary, input); err != nil {
		return err
	}
	if err = temporary.Close(); err != nil {
		return err
	}
	if err = os.Rename(temporaryName, target); err != nil {
		return err
	}
	cleanup = false
	_ = os.Remove(source)
	return nil
}
