package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	exportapp "comicatlas.local/backend/internal/modules/exporting/application"
	exportfiles "comicatlas.local/backend/internal/modules/exporting/infrastructure/filesystem"
	exportsqlite "comicatlas.local/backend/internal/modules/exporting/infrastructure/sqlite"
	ingestionapp "comicatlas.local/backend/internal/modules/ingestion/application"
	ingestionsqlite "comicatlas.local/backend/internal/modules/ingestion/infrastructure/sqlite"
	jobsapp "comicatlas.local/backend/internal/modules/jobs/application"
	jobsdomain "comicatlas.local/backend/internal/modules/jobs/domain"
	jobssqlite "comicatlas.local/backend/internal/modules/jobs/infrastructure/sqlite"
	libraryapp "comicatlas.local/backend/internal/modules/library/application"
	librarysqlite "comicatlas.local/backend/internal/modules/library/infrastructure/sqlite"
	lifecycleapp "comicatlas.local/backend/internal/modules/lifecycle/application"
	lifecyclefiles "comicatlas.local/backend/internal/modules/lifecycle/infrastructure/filesystem"
	lifecyclesqlite "comicatlas.local/backend/internal/modules/lifecycle/infrastructure/sqlite"
	maintenanceapp "comicatlas.local/backend/internal/modules/maintenance/application"
	maintenancesqlite "comicatlas.local/backend/internal/modules/maintenance/infrastructure/sqlite"
	mediaapp "comicatlas.local/backend/internal/modules/media/application"
	mediaffmpeg "comicatlas.local/backend/internal/modules/media/infrastructure/ffmpeg"
	mediafiles "comicatlas.local/backend/internal/modules/media/infrastructure/filesystem"
	mediaimaging "comicatlas.local/backend/internal/modules/media/infrastructure/imaging"
	mediasqlite "comicatlas.local/backend/internal/modules/media/infrastructure/sqlite"
	mediatools "comicatlas.local/backend/internal/modules/media/infrastructure/tools"
	readingapp "comicatlas.local/backend/internal/modules/reading/application"
	readingsqlite "comicatlas.local/backend/internal/modules/reading/infrastructure/sqlite"
	recoveryapp "comicatlas.local/backend/internal/modules/recovery/application"
	recoveryfiles "comicatlas.local/backend/internal/modules/recovery/infrastructure/filesystem"
	recoverysqlite "comicatlas.local/backend/internal/modules/recovery/infrastructure/sqlite"
	schedulerapp "comicatlas.local/backend/internal/modules/scheduler/application"
	schedulersqlite "comicatlas.local/backend/internal/modules/scheduler/infrastructure/sqlite"
	settingsapp "comicatlas.local/backend/internal/modules/settings/application"
	settingssqlite "comicatlas.local/backend/internal/modules/settings/infrastructure/sqlite"
	sourcesapp "comicatlas.local/backend/internal/modules/sources/application"
	sourcesbootstrap "comicatlas.local/backend/internal/modules/sources/bootstrap"
	sourcesqlite "comicatlas.local/backend/internal/modules/sources/infrastructure/sqlite"
	storageapp "comicatlas.local/backend/internal/modules/storage/application"
	storagefiles "comicatlas.local/backend/internal/modules/storage/infrastructure/filesystem"
	storagesqlite "comicatlas.local/backend/internal/modules/storage/infrastructure/sqlite"
	"comicatlas.local/backend/internal/platform/config"
	"comicatlas.local/backend/internal/platform/imagecache"
	"comicatlas.local/backend/internal/platform/persistence"
	"comicatlas.local/backend/internal/platform/process"
	"comicatlas.local/backend/internal/platform/webserve"
	"comicatlas.local/backend/internal/transport/httpapi"
)

func runServer(configuration config.Config) error {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: configuration.LogLevel}))
	slog.SetDefault(logger)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// 大型库升级时的整库外键检查在 Windows 绑定挂载上可能超过 10 秒，启动窗口需留足余量。
	startup, cancel := context.WithTimeout(ctx, 2*time.Minute)
	database, err := persistence.Open(startup, configuration.DataDirectory, configuration.BusyTimeout)
	cancel()
	if err != nil {
		return err
	}
	defer database.Close()
	if err = persistence.RejectRetiredSharedCatalog(ctx, database); err != nil {
		return err
	}
	books := libraryapp.New(librarysqlite.New(database))
	queue := jobsapp.NewStore(jobssqlite.New(database))
	mihonSettings, hostClient, err := mihonOptions(configuration, database, queue)
	if err != nil {
		return err
	}
	if hostClient != nil {
		defer hostClient.Close()
	}
	var imageStore imagecache.Store
	if configuration.OnlineImageCacheBytes > 0 {
		pageCache, cacheErr := imagecache.NewDiskCache(filepath.Join(configuration.MediaDirectory, "online-cache"), imagecache.Options{
			MaxBytes:      configuration.OnlineImageCacheBytes,
			MaxEntryBytes: configuration.DownloadImageMaxBytes,
			TTL:           configuration.OnlineImageCacheTTL,
		})
		if cacheErr != nil {
			logger.Warn("在线图片缓存初始化失败，将直接回源", "error", cacheErr)
		} else {
			defer pageCache.Close()
			imageStore = pageCache
		}
	}
	animeRuntime, err := animeOptions(configuration, database, queue, imageStore)
	if err != nil {
		return err
	}
	if animeRuntime != nil {
		defer animeRuntime.Close()
	}
	sourceService, sourceRules, extensions, err := sourcesbootstrap.New(sourcesqlite.NewRules(database), sourcesbootstrap.Options{
		MihonOptions:  mihonSettings,
		ImageMaxBytes: configuration.DownloadImageMaxBytes,
		ImageTimeout:  configuration.DownloadImageTimeout,
	})
	if err != nil {
		return err
	}
	favoriteTracking := sourcesqlite.NewTracking(database)
	onlineFavorites := sourcesapp.NewFavorites(sourcesqlite.NewFavorites(database), favoriteTracking, sourceService)
	onlineChapterStates := sourcesapp.NewChapterStates(sourcesqlite.NewChapterStates(database), sourceService)
	if extensions != nil {
		// 宿主冷启动后逐包加载扩展需要数十秒；放到后台恢复，避免监听入口被阻塞。
		// 宿主不可用不阻止服务启动：状态随后在管理页展示，失败只记录日志。
		logger.Info("开始后台恢复扩展来源")
		go func() {
			restoreContext, stopRestore := context.WithTimeout(ctx, 5*time.Minute)
			defer stopRestore()
			if restoreErr := extensions.Restore(restoreContext); restoreErr != nil {
				if ctx.Err() == nil {
					logger.Warn("扩展来源恢复未完成", "error", restoreErr)
				}
				return
			}
			logger.Info("扩展来源已恢复")
		}()
	}
	runner, err := process.New(configuration.ImageConcurrency+1, 64<<10)
	if err != nil {
		return err
	}
	video := mediaapp.New(mediaffmpeg.New(runner, configuration.FFprobePath))
	directories, err := ingestionapp.New(configuration.ImportDirectory, configuration.MediaDirectory, queue, books, video)
	if err != nil {
		return err
	}
	defer directories.Close()
	if err = directories.SetHostRoot(configuration.ImportHostRoot); err != nil {
		return fmt.Errorf("IMPORT_HOST_ROOT 必须为有效的宿主机绝对路径: %w", err)
	}
	lifecycleFiles, err := lifecyclefiles.New(configuration.MediaDirectory)
	if err != nil {
		return err
	}
	defer lifecycleFiles.Close()
	images := mediaapp.NewImages(mediaimaging.New(runner, configuration.CwebpPath, configuration.DjpegPath, configuration.ImagePixels, configuration.ImageScratchDirectory, configuration.ImageConcurrency), configuration.ImageConcurrency)
	// 媒体暂存清扫和图片解码工作区清扫各自计时：前者包含有界的空壳目录清扫，
	// 用掉共享预算时不应让后者误报超时而阻止启动。
	cleanupContext, stopCleanup := context.WithTimeout(ctx, 3*time.Second)
	err = mediafiles.CleanStartup(cleanupContext, configuration.MediaDirectory)
	stopCleanup()
	if err == nil {
		scratchContext, stopScratch := context.WithTimeout(ctx, 3*time.Second)
		err = mediaimaging.CleanScratch(scratchContext, configuration.ImageScratchDirectory)
		stopScratch()
	}
	if err == nil {
		onlineContext, stopOnline := context.WithTimeout(ctx, 3*time.Second)
		err = mediafiles.CleanOnlineStaging(onlineContext, configuration.MediaDirectory, configuration.DownloadStagingTTL)
		stopOnline()
	}
	if err != nil {
		return fmt.Errorf("媒体临时工作区启动清理失败: %w", err)
	}
	analysis, err := startAnalysis(ctx, database, configuration, images, logger)
	if err != nil {
		return err
	}
	defer analysis.Close()
	lqFiles, err := mediafiles.New(configuration.MediaDirectory, images, configuration.ImageScratchDirectory)
	if err != nil {
		return err
	}
	defer lqFiles.Close()
	coverService := mediaapp.NewCovers(mediasqlite.New(database), lqFiles, mediaffmpeg.NewFrameExtractor(runner, configuration.FFmpegPath))
	directories.SetCoverGenerator(coverService)
	lifecycleRepository := lifecyclesqlite.New(database, librarysqlite.NormalizeStructure, librarysqlite.NormalizeMedia)
	lifecycle := lifecycleapp.New(lifecycleRepository, lifecycleFiles, queue, configuration.TrashRetentionDays)
	trashCovers := lifecycleapp.NewCovers(lifecycleRepository, lifecyclefiles.NewCoverReader(lifecycleFiles))
	uploads := mediaapp.NewUploads(mediasqlite.New(database), lqFiles)
	lq := mediaapp.NewLQ(mediasqlite.New(database), lqFiles, queue, configuration.ImageConcurrency)
	hq := mediaapp.NewHQ(mediasqlite.New(database), lqFiles, queue)
	videoProbe := mediaffmpeg.New(runner, configuration.FFprobePath)
	encoderMode, err := mediaffmpeg.ParseEncoderMode(configuration.TranscodeEncoder)
	if err != nil {
		return err
	}
	uploadPublishing := mediaapp.NewUploadPublishing(uploads, mediasqlite.New(database), mediafiles.NewUploadPublisher(lqFiles, videoProbe), queue)
	transcode := mediaapp.NewTranscode(mediasqlite.New(database), mediafiles.NewVideo(lqFiles, mediaffmpeg.NewEncoder(runner, configuration.FFmpegPath, videoProbe, encoderMode, configuration.TranscodeNVENCQuality, logger), videoProbe), queue)
	storageScanner, err := storagefiles.New(configuration.MediaDirectory)
	if err != nil {
		return err
	}
	defer storageScanner.Close()
	storage := storageapp.New(storagesqlite.New(database), storageScanner, queue, storagefiles.NewCapacity(configuration.MediaDirectory))
	metadataFiles := storagefiles.NewMetadata(storageScanner, video)
	metadata := storageapp.NewMetadata(storagesqlite.New(database), metadataFiles, books, queue)
	sidecars := storageapp.NewSidecars(storagesqlite.New(database), metadataFiles, books, queue)
	maintenance := maintenanceapp.New(maintenancesqlite.New(database), books, queue, maintenanceapp.NewDispatcher(maintenanceapp.CommandServices{LQ: lq, Metadata: metadata, Transcode: transcode, HQ: hq, Trash: lifecycle, Restore: lifecycle, Purge: lifecycle}))
	scans := ingestionapp.NewScans(ingestionsqlite.NewScans(database), directories, queue)
	onlineRepository := ingestionsqlite.NewOnline(database)
	onlineImports := ingestionapp.NewOnlineImports(onlineRepository)
	onlineDownloads := ingestionapp.NewOnlineDownloads(onlineImports, queue, onlineRepository.OnlineAdmission)
	onlineUpdates := sourcesapp.NewUpdates(favoriteTracking, sourceService, newOnlineDownloadQueue(onlineDownloads))
	onlineDownloader, err := ingestionapp.NewOnlineDownloader(configuration.MediaDirectory, onlineImports, onlineRepository, sourceService, books, coverService, queue, ingestionapp.OnlineDownloadOptions{
		PageConcurrency: configuration.DownloadPageConcurrency,
		StagingTTL:      configuration.DownloadStagingTTL,
		MaxPageBytes:    configuration.DownloadImageMaxBytes,
	})
	if err != nil {
		return err
	}
	defer onlineDownloader.Close()
	exportStorage, err := exportfiles.New(configuration.MediaDirectory, configuration.ExportDirectory)
	if err != nil {
		return err
	}
	defer exportStorage.Close()
	exportRepository := exportsqlite.New(database)
	exports := exportapp.New(exportRepository, exportStorage, queue)
	directoryMoves := exportapp.NewDirectoryMoves(exportapp.NewDirectoryPlanner(exportRepository, exportStorage), exportRepository, exportStorage, queue)
	recoveryFiles, err := recoveryfiles.New(configuration.MediaDirectory)
	if err != nil {
		return err
	}
	defer recoveryFiles.Close()
	recovery := recoveryapp.New(recoverysqlite.New(database), recoveryfiles.NewVideo(recoveryFiles, mediaapp.NewOpenedInspector(videoProbe)), queue)
	repair := recoveryapp.NewRepair(recoverysqlite.New(database), recoveryfiles.NewVideo(recoveryFiles, mediaapp.NewOpenedInspector(videoProbe)), queue)
	handlers := map[string]jobsapp.Handler{
		"directory_import":    directories.Run,
		"archive_import":      directories.Run,
		"recovery_repair":     repair.Run,
		"disk_recovery":       recovery.Run,
		"directory_move":      directoryMoves.Run,
		"metadata_batch":      maintenance.Run,
		"metadata_sync":       sidecars.Run,
		"lifecycle_audit":     lifecycle.RunAudit,
		"lifecycle":           lifecycle.Run,
		"metadata_refresh":    metadata.Run,
		"media_upload":        uploadPublishing.Run,
		"video_transcode":     transcode.Run,
		"archive_export":      exports.Run,
		"directory_scan":      scans.Run,
		"hq_release":          hq.Run,
		"storage_refresh":     storage.Run,
		"image_lq":            lq.Run,
		"online_download":     onlineDownloader.Run,
		"mihon_install":       mihonInstallHandler(extensions),
		"cloudstream_install": cloudstreamInstallHandler(animeRuntime.Service),
	}
	if err = validateTaskDispatch(handlers); err != nil {
		return err
	}
	downloadHandlers := map[string]jobsapp.Handler{
		"online_download":     handlers["online_download"],
		"mihon_install":       handlers["mihon_install"],
		"cloudstream_install": handlers["cloudstream_install"],
	}
	delete(handlers, "online_download")
	delete(handlers, "mihon_install")
	delete(handlers, "cloudstream_install")
	onJobError := func(err error) {
		logger.Warn("后台任务执行或状态提交失败", "diagnostic", err, "completionStage", jobsdomain.CompletionStage(err), "storageClass", persistence.FailureClass(err))
	}
	engine, err := jobsapp.Start(ctx, queue, routeTasks(handlers), onJobError)
	if err != nil {
		return err
	}
	defer engine.Close()
	downloadEngine, err := jobsapp.StartDownload(ctx, queue, routeTasks(downloadHandlers), onJobError, configuration.DownloadConcurrency)
	if err != nil {
		return err
	}
	defer downloadEngine.Close()
	importBatches := ingestionapp.NewImportBatchCoordinator(scans, engine.Cancel, engine.Wake)
	commandContext, stopCommands := context.WithCancel(ctx)
	commandsDone := make(chan struct{})
	go func() {
		defer close(commandsDone)
		maintenanceapp.NewCoordinator(maintenance, engine.Cancel, engine.Wake).Maintain(commandContext, func(error) { logger.Warn("批量资源协调暂未完成，请检查父任务状态") })
	}()
	defer func() { stopCommands(); <-commandsDone }()
	importBatchContext, stopImportBatches := context.WithCancel(ctx)
	importBatchesDone := make(chan struct{})
	go func() {
		defer close(importBatchesDone)
		importBatches.Maintain(importBatchContext, func(error) { logger.Warn("批量导入协调暂未完成，将自动重试") })
	}()
	defer func() { stopImportBatches(); <-importBatchesDone }()
	sidecarContext, stopSidecars := context.WithCancel(ctx)
	sidecarsDone := make(chan struct{})
	go func() {
		defer close(sidecarsDone)
		sidecars.Maintain(sidecarContext, engine.Wake, func(error) { logger.Warn("自动侧车调度暂未完成，将自动重试") })
	}()
	defer func() { stopSidecars(); <-sidecarsDone }()
	scheduler := schedulerapp.New(schedulersqlite.New(database))
	for _, job := range []schedulerapp.Job{
		{
			ID:              "storage-metrics",
			Title:           "存储占用统计",
			Description:     "重算有变更的漫画占用指标；不扫描媒体卷，实际占用请在存储统计页扫描。",
			Unit:            "部漫画",
			DefaultInterval: 4 * time.Hour,
			DefaultEnabled:  true,
			Timeout:         5 * time.Minute,
			RunAtStartup:    true,
			Run:             storage.RefreshAllMetrics,
			ShouldRun:       storagesqlite.New(database).MetricsDirty,
		},
		{
			ID:              "online-favorites-update",
			Title:           "收藏更新检查",
			Description:     "检查收藏作品的新章节；对开启自动下载的作品，把新章节按顺序加入下载队列。",
			Unit:            "部收藏",
			DefaultInterval: 24 * time.Hour,
			DefaultEnabled:  false,
			Timeout:         30 * time.Minute,
			RunAtStartup:    false,
			Run:             onlineUpdates.Check,
		},
		{
			ID:              "anime-favorites-update",
			Title:           "动漫收藏更新检查",
			Description:     "检查动漫收藏的新增剧集并更新新剧集标记；不自动下载或播放。",
			Unit:            "部收藏",
			DefaultInterval: 24 * time.Hour,
			DefaultEnabled:  false,
			Timeout:         30 * time.Minute,
			RunAtStartup:    false,
			Run:             animeRuntime.Service.CheckFavorites,
		},
		{
			ID:              "storage-scan",
			Title:           "媒体卷扫描",
			Description:     "投递一次媒体卷实际占用扫描。已有扫描时跳过，扫描进度与最终结果见任务中心。",
			Unit:            "个扫描任务",
			DefaultInterval: 7 * 24 * time.Hour,
			Timeout:         5 * time.Second,
			Run: func(ctx context.Context) (int, error) {
				count, err := storage.ScheduleRefresh(ctx)
				if count > 0 {
					engine.Wake()
				}
				return count, err
			},
		},
		{
			ID:              "upload-cleanup",
			Title:           "上传残留清理",
			Description:     "回收过期或已取消上传会话中待清理的文件。",
			Unit:            "个会话",
			DefaultInterval: time.Minute,
			DefaultEnabled:  true,
			Timeout:         30 * time.Second,
			RunAtStartup:    true,
			Run:             uploads.CleanupPending,
		},
		{
			ID:              "export-cleanup",
			Title:           "取消导出清理",
			Description:     "回收已取消且未进入发布阶段的归档导出暂存目录。",
			Unit:            "个目录",
			DefaultInterval: 15 * time.Minute,
			DefaultEnabled:  true,
			Timeout:         30 * time.Second,
			RunAtStartup:    true,
			Run:             exports.CleanupCancelled,
		},
	} {
		if err = scheduler.Register(job); err != nil {
			return err
		}
	}
	if configuration.SQLiteBackupDirectory != "" {
		snapshots, snapshotErr := persistence.NewOnlineSnapshots(configuration.DataDirectory, configuration.SQLiteBackupDirectory, 7)
		if snapshotErr != nil {
			return snapshotErr
		}
		if err = scheduler.Register(schedulerapp.Job{
			ID:              "sqlite-backup",
			Title:           "数据库快照备份",
			Description:     "启动时与每 24 小时用 SQLite 在线备份 API 生成独立数据库快照，保留最近 7 份；不包含媒体。",
			Unit:            "份快照",
			DefaultInterval: 24 * time.Hour,
			DefaultEnabled:  true,
			Timeout:         10 * time.Minute,
			RunAtStartup:    true,
			Run:             snapshots.Run,
		}); err != nil {
			return err
		}
	}
	if err = scheduler.Start(ctx, func(err error) {
		logger.Warn("定时器调度失败", "error", err)
	}); err != nil {
		return err
	}
	defer scheduler.Close()
	engine.ObserveCompletion(func() { maintenance.WakeCommands(); importBatches.Wake(); scheduler.Notify("storage-metrics") })
	var onlinePages *sourcesapp.PageImages
	var onlineCovers *sourcesapp.CoverImages
	if imageStore != nil {
		onlinePages = sourcesapp.NewPageImages(sourceService, imageStore)
		onlineCovers = sourcesapp.NewCoverImages(sourceService, imageStore)
	}
	application := &httpapi.Application{UploadPublishing: uploadPublishing, Uploads: uploads, Transcode: transcode, Exports: exports, Scans: scans, HQ: hq, Storage: storage, Scheduler: scheduler, Library: books, Jobs: engine, DownloadJobs: downloadEngine, Directory: directories, LQ: lq, ToolCapabilities: mediaapp.NewCapabilities(mediatools.NewCapabilityReader(runner, configuration.FFmpegPath, configuration.FFprobePath, configuration.CwebpPath, configuration.DjpegPath)), Reading: readingapp.New(readingsqlite.New(database)), Settings: settingsapp.New(settingssqlite.New(database)), Sources: sourceService, OnlinePages: onlinePages, OnlineCovers: onlineCovers, OnlineFavorites: onlineFavorites, OnlineChapterStates: onlineChapterStates, OnlineImports: onlineImports, OnlineDownloads: onlineDownloads, OnlineReading: ingestionapp.NewOnlineReading(onlineImports, books), SourceRules: sourceRules, Extensions: extensions, Anime: animeRuntime.Service}
	application.Covers = coverService
	application.Analysis = analysis.service
	application.AnalysisJobs = analysis.engine
	application.AnalysisStore = analysis.store
	application.Metadata = metadata
	application.Recovery = recovery
	application.RecoveryRepair = repair
	application.Sidecars = sidecars
	application.Maintenance = maintenance
	application.Lifecycle = lifecycle
	application.TrashCovers = trashCovers
	application.DirectoryMoves = directoryMoves
	managementHandler := webserve.Wrap(webserve.Management, httpapi.New(database, logger, application))
	readingHandler := webserve.Wrap(webserve.Reading, httpapi.NewReading(database, logger, application))
	endpoints, err := listenServers(configuration.HTTPAddress, configuration.ReadingHTTPAddress, managementHandler, readingHandler)
	if err != nil {
		return err
	}
	return serveServers(ctx, endpoints, configuration.ShutdownTimeout, logger)
}
