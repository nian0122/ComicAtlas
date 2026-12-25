// Package cloudstreamhost 管理每个已安装插件的独立 JVM 宿主进程及 v1 HTTP 协议调用。
package cloudstreamhost

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"comicatlas.local/backend/internal/modules/anime/application/ports"
	"comicatlas.local/backend/internal/modules/anime/domain"
	"comicatlas.local/backend/internal/platform/process"
)

const (
	defaultStartTimeout   = 30 * time.Second
	defaultCallTimeout    = 60 * time.Second
	defaultStreamsTimeout = 75 * time.Second
	defaultPollInterval   = 25 * time.Millisecond
	maxHostResponseBytes  = 16 << 20
)

// Options 是动漫宿主 supervisor 的配置；路径必须为绝对路径。
type Options struct {
	Launcher          Launcher
	JavaPath          string
	JarPath           string
	DataDirectory     string
	Store             ports.AnimeStore
	StartTimeout      time.Duration
	CallTimeout       time.Duration
	StreamsTimeout    time.Duration
	ReadyPollInterval time.Duration
	Proxy             *url.URL
	Logger            *slog.Logger
}

// Supervisor 按插件 id 延迟启动并监管一个独立宿主进程，安装采用两阶段提交。
type Supervisor struct {
	launcher       Launcher
	javaPath       string
	jarPath        string
	dataDirectory  string
	store          ports.AnimeStore
	startTimeout   time.Duration
	callTimeout    time.Duration
	streamsTimeout time.Duration
	pollInterval   time.Duration
	proxy          *url.URL
	logger         *slog.Logger
	mu             sync.Mutex
	processes      map[string]*runningProcess
	starting       map[string]chan struct{}
	attempts       map[*launchAttempt]struct{}
	pending        map[string]map[*PreparedPlugin]struct{}
	epochs         map[string]uint64
	closed         bool
}

// NewSupervisor 创建 supervisor；未配置 JAR 时保留可构造的不可用状态。
func NewSupervisor(options Options) (*Supervisor, error) {
	if options.Launcher == nil {
		return nil, errors.New("动漫宿主缺少进程启动器")
	}
	if options.StartTimeout <= 0 {
		options.StartTimeout = defaultStartTimeout
	}
	if options.CallTimeout <= 0 {
		options.CallTimeout = defaultCallTimeout
	}
	if options.StreamsTimeout <= 0 {
		options.StreamsTimeout = defaultStreamsTimeout
	}
	if options.ReadyPollInterval <= 0 {
		options.ReadyPollInterval = defaultPollInterval
	}
	if err := process.ValidateProxy(options.Proxy); err != nil {
		return nil, errors.New("动漫宿主代理配置无效")
	}
	if options.JarPath != "" {
		if !filepath.IsAbs(options.JarPath) || options.JavaPath == "" || !filepath.IsAbs(options.JavaPath) ||
			options.DataDirectory == "" || !filepath.IsAbs(options.DataDirectory) {
			return nil, errors.New("CloudStream 宿主路径必须为绝对路径")
		}
	}
	logger := options.Logger
	if logger == nil {
		logger = slog.Default()
	}
	return &Supervisor{
		launcher: options.Launcher, javaPath: options.JavaPath, jarPath: options.JarPath,
		dataDirectory: options.DataDirectory, store: options.Store,
		startTimeout: options.StartTimeout, callTimeout: options.CallTimeout,
		streamsTimeout: options.StreamsTimeout, pollInterval: options.ReadyPollInterval, logger: logger,
		proxy:     options.Proxy,
		processes: map[string]*runningProcess{}, starting: map[string]chan struct{}{},
		attempts: map[*launchAttempt]struct{}{}, pending: map[string]map[*PreparedPlugin]struct{}{}, epochs: map[string]uint64{},
	}, nil
}

// Configured 表示是否配置了宿主 JAR。
func (supervisor *Supervisor) Configured() bool {
	return supervisor != nil && supervisor.jarPath != ""
}

var (
	_ ports.CloudStreamHostStatus     = (*Supervisor)(nil)
	_ ports.CloudStreamProviderLister = (*Supervisor)(nil)
)

// HostStatus 返回本地宿主配置与生命周期状态，不启动任何插件进程。
func (supervisor *Supervisor) HostStatus() domain.HostStatus {
	if !supervisor.Configured() {
		return domain.HostStatus{State: domain.HostStateNotConfigured, Error: "动漫宿主未配置"}
	}
	supervisor.mu.Lock()
	closed := supervisor.closed
	supervisor.mu.Unlock()
	if closed {
		return domain.HostStatus{State: domain.HostStateUnavailable, Error: "动漫宿主不可用"}
	}
	return domain.HostStatus{State: domain.HostStateReady}
}

// Start 校验 host 配置；插件进程按需懒启动。
func (supervisor *Supervisor) Start(context.Context) error {
	if !supervisor.Configured() {
		return domain.NewError(domain.ErrHostUnavailable, "动漫宿主未配置", errors.New("CloudStream 宿主 JAR 未配置"))
	}
	return nil
}

// Healthy 校验宿主配置并确保所有已安装插件可启动且健康。
func (supervisor *Supervisor) Healthy(ctx context.Context) bool {
	if !supervisor.Configured() {
		return false
	}
	_, err := supervisor.Providers(ctx)
	return err == nil
}

func (supervisor *Supervisor) logCleanup(pluginID string, err error) {
	if err != nil {
		supervisor.logger.Warn("动漫宿主进程清理失败", "pluginId", pluginID, "error", err)
	}
}

// Close 取消所有启动中的候选并停止全部插件进程。
func (supervisor *Supervisor) Close() error {
	supervisor.mu.Lock()
	if supervisor.closed {
		supervisor.mu.Unlock()
		return nil
	}
	supervisor.closed = true
	processes := make([]*runningProcess, 0, len(supervisor.processes))
	for _, process := range supervisor.processes {
		processes = append(processes, process)
	}
	supervisor.processes = map[string]*runningProcess{}
	attempts := make([]*launchAttempt, 0, len(supervisor.attempts))
	for attempt := range supervisor.attempts {
		attempts = append(attempts, attempt)
	}
	candidates := make([]*PreparedPlugin, 0)
	for pluginID, set := range supervisor.pending {
		for candidate := range set {
			candidate.state = candidateAborted
			candidates = append(candidates, candidate)
		}
		delete(supervisor.pending, pluginID)
	}
	supervisor.mu.Unlock()
	var cleanupErrs []error
	for _, candidate := range candidates {
		if err := candidate.running.stop(); err != nil {
			supervisor.logCleanup(candidate.plugin.ID, err)
			cleanupErrs = append(cleanupErrs, err)
		}
	}
	for _, attempt := range attempts {
		if err := attempt.cancelLaunch(); err != nil {
			supervisor.logCleanup(attempt.pluginID, err)
			cleanupErrs = append(cleanupErrs, err)
		}
	}
	for _, attempt := range attempts {
		<-attempt.done
	}
	for _, process := range processes {
		if err := process.stop(); err != nil {
			supervisor.logCleanup(process.plugin.ID, err)
			cleanupErrs = append(cleanupErrs, err)
		}
	}
	return errors.Join(cleanupErrs...)
}

// Providers 聚合所有已安装插件的提供商；每个插件进程按需启动。
func (supervisor *Supervisor) Providers(ctx context.Context) ([]domain.Provider, error) {
	if !supervisor.Configured() {
		return nil, domain.NewError(domain.ErrHostUnavailable, "动漫宿主未配置", errors.New("CloudStream 宿主 JAR 未配置"))
	}
	result := make([]domain.Provider, 0)
	if supervisor.store == nil {
		return result, nil
	}
	plugins, err := supervisor.store.ListPlugins(ctx)
	if err != nil {
		return nil, err
	}
	for _, plugin := range plugins {
		if err = ctx.Err(); err != nil {
			return nil, domain.NewError(domain.ErrHostUnavailable, "", err)
		}
		running, ensureErr := supervisor.ensurePlugin(ctx, plugin)
		if ensureErr != nil {
			return nil, ensureErr
		}
		result = append(result, running.providers...)
	}
	return result, nil
}

// PluginProviders 启动指定插件进程并返回其提供商列表。
func (supervisor *Supervisor) PluginProviders(ctx context.Context, plugin domain.Plugin) ([]domain.Provider, error) {
	running, err := supervisor.ensurePlugin(ctx, plugin)
	if err != nil {
		return nil, err
	}
	return append([]domain.Provider(nil), running.providers...), nil
}

// PreparePlugin 启动加载新包的独立候选进程并核对健康与提供商，不替换旧进程。
// 调用方必须先完成持久化，再调用返回候选的 Commit；任何失败路径都调用 Abort。
func (supervisor *Supervisor) PreparePlugin(ctx context.Context, plugin domain.Plugin) (ports.PluginCandidate, error) {
	if !supervisor.Configured() {
		return nil, domain.NewError(domain.ErrHostUnavailable, "动漫宿主未配置", errors.New("CloudStream 宿主 JAR 未配置"))
	}
	supervisor.mu.Lock()
	if supervisor.closed {
		supervisor.mu.Unlock()
		return nil, domain.NewError(domain.ErrHostUnavailable, "", errors.New("动漫宿主已关闭"))
	}
	epoch := supervisor.epochs[plugin.ID]
	supervisor.mu.Unlock()
	running, attempt, err := supervisor.launch(ctx, plugin, epoch)
	if err != nil {
		return nil, err
	}
	supervisor.mu.Lock()
	if supervisor.closed || supervisor.epochs[plugin.ID] != epoch {
		supervisor.mu.Unlock()
		if stopErr := running.stop(); stopErr != nil {
			supervisor.logCleanup(plugin.ID, stopErr)
		}
		supervisor.finishAttempt(attempt)
		return nil, domain.NewError(domain.ErrHostUnavailable, "", errors.New("动漫宿主已停止"))
	}
	candidate := &PreparedPlugin{supervisor: supervisor, plugin: plugin, running: running, epoch: epoch, state: candidatePrepared}
	if supervisor.pending[plugin.ID] == nil {
		supervisor.pending[plugin.ID] = map[*PreparedPlugin]struct{}{}
	}
	supervisor.pending[plugin.ID][candidate] = struct{}{}
	supervisor.mu.Unlock()
	supervisor.finishAttempt(attempt)
	return candidate, nil
}

// InstallPlugin 是 Prepare+Commit 的便捷封装；失败时中止候选，不触碰旧进程。
func (supervisor *Supervisor) InstallPlugin(ctx context.Context, plugin domain.Plugin) ([]domain.Provider, error) {
	candidate, err := supervisor.PreparePlugin(ctx, plugin)
	if err != nil {
		return nil, err
	}
	if err = candidate.Commit(ctx); err != nil {
		_ = candidate.Abort()
		return nil, err
	}
	return candidate.Providers(), nil
}

type candidateState int

const (
	candidatePrepared candidateState = iota
	candidateCommitted
	candidateAborted
)

// PreparedPlugin 是已通过健康校验但尚未发布的候选插件进程。
type PreparedPlugin struct {
	supervisor *Supervisor
	plugin     domain.Plugin
	running    *runningProcess
	epoch      uint64
	state      candidateState
}

func (candidate *PreparedPlugin) Providers() []domain.Provider {
	return append([]domain.Provider(nil), candidate.running.providers...)
}

// Commit 发布候选进程并停止同 id 旧进程；被 StopPlugin/Close 中止后提交失败。
func (candidate *PreparedPlugin) Commit(context.Context) error {
	supervisor := candidate.supervisor
	supervisor.mu.Lock()
	if candidate.state != candidatePrepared {
		supervisor.mu.Unlock()
		return domain.NewError(domain.ErrHostUnavailable, "", errors.New("候选插件进程已失效"))
	}
	if supervisor.closed || supervisor.epochs[candidate.plugin.ID] != candidate.epoch {
		supervisor.mu.Unlock()
		_ = candidate.Abort()
		return domain.NewError(domain.ErrHostUnavailable, "", errors.New("动漫宿主已停止"))
	}
	if candidate.running.isDone() {
		candidate.state = candidateAborted
		if supervisor.pending[candidate.plugin.ID] != nil {
			delete(supervisor.pending[candidate.plugin.ID], candidate)
		}
		supervisor.mu.Unlock()
		if err := candidate.running.stop(); err != nil {
			supervisor.logCleanup(candidate.plugin.ID, err)
		}
		return domain.NewError(domain.ErrHostUnavailable, "", errors.New("候选插件进程已退出"))
	}
	candidate.state = candidateCommitted
	if supervisor.pending[candidate.plugin.ID] != nil {
		delete(supervisor.pending[candidate.plugin.ID], candidate)
	}
	old := supervisor.processes[candidate.plugin.ID]
	supervisor.processes[candidate.plugin.ID] = candidate.running
	supervisor.mu.Unlock()
	if old != nil && old != candidate.running {
		if err := old.stop(); err != nil {
			supervisor.logCleanup(candidate.plugin.ID, err)
		}
	}
	return nil
}

// Abort 停止并丢弃候选进程，不影响旧进程；幂等。
func (candidate *PreparedPlugin) Abort() error {
	supervisor := candidate.supervisor
	supervisor.mu.Lock()
	if candidate.state != candidatePrepared {
		supervisor.mu.Unlock()
		return nil
	}
	candidate.state = candidateAborted
	if supervisor.pending[candidate.plugin.ID] != nil {
		delete(supervisor.pending[candidate.plugin.ID], candidate)
	}
	supervisor.mu.Unlock()
	if err := candidate.running.stop(); err != nil {
		supervisor.logCleanup(candidate.plugin.ID, err)
		return err
	}
	return nil
}

// StopPlugin 停止并移除指定插件的旧进程、待提交候选及启动中的进程；插件不存在时幂等成功。
func (supervisor *Supervisor) StopPlugin(ctx context.Context, pluginID string) error {
	_ = ctx
	supervisor.mu.Lock()
	supervisor.epochs[pluginID]++
	old := supervisor.processes[pluginID]
	delete(supervisor.processes, pluginID)
	attempts := make([]*launchAttempt, 0)
	for attempt := range supervisor.attempts {
		if attempt.pluginID == pluginID {
			attempts = append(attempts, attempt)
		}
	}
	candidates := make([]*PreparedPlugin, 0)
	for candidate := range supervisor.pending[pluginID] {
		candidate.state = candidateAborted
		candidates = append(candidates, candidate)
		delete(supervisor.pending[pluginID], candidate)
	}
	supervisor.mu.Unlock()
	var cleanupErrs []error
	for _, candidate := range candidates {
		if err := candidate.running.stop(); err != nil {
			supervisor.logCleanup(pluginID, err)
			cleanupErrs = append(cleanupErrs, err)
		}
	}
	for _, attempt := range attempts {
		if err := attempt.cancelLaunch(); err != nil {
			supervisor.logCleanup(pluginID, err)
			cleanupErrs = append(cleanupErrs, err)
		}
	}
	for _, attempt := range attempts {
		<-attempt.done
	}
	if old != nil {
		if err := old.stop(); err != nil {
			supervisor.logCleanup(pluginID, err)
			cleanupErrs = append(cleanupErrs, err)
		}
	}
	return errors.Join(cleanupErrs...)
}

func (supervisor *Supervisor) ensurePlugin(ctx context.Context, plugin domain.Plugin) (*runningProcess, error) {
	if !supervisor.Configured() {
		return nil, domain.NewError(domain.ErrHostUnavailable, "动漫宿主未配置", errors.New("CloudStream 宿主 JAR 未配置"))
	}
	packagePath, err := supervisor.resolvePackage(plugin)
	if err != nil {
		return nil, domain.NewError(domain.ErrPluginLoad, "", err)
	}
	supervisor.mu.Lock()
	expectedEpoch := supervisor.epochs[plugin.ID]
	supervisor.mu.Unlock()
	for {
		supervisor.mu.Lock()
		if supervisor.closed {
			supervisor.mu.Unlock()
			return nil, domain.NewError(domain.ErrHostUnavailable, "", errors.New("动漫宿主已关闭"))
		}
		if supervisor.epochs[plugin.ID] != expectedEpoch {
			supervisor.mu.Unlock()
			return nil, domain.NewError(domain.ErrHostUnavailable, "", errors.New("动漫宿主已停止"))
		}
		if current := supervisor.processes[plugin.ID]; current != nil && current.packagePath == packagePath && !current.isDone() {
			supervisor.mu.Unlock()
			return current, nil
		}
		if wait, ok := supervisor.starting[plugin.ID]; ok {
			supervisor.mu.Unlock()
			select {
			case <-wait:
				continue
			case <-ctx.Done():
				return nil, domain.NewError(domain.ErrHostUnavailable, "", ctx.Err())
			}
		}
		wait := make(chan struct{})
		supervisor.starting[plugin.ID] = wait
		supervisor.mu.Unlock()
		running, attempt, launchErr := supervisor.launch(ctx, plugin, expectedEpoch)
		supervisor.mu.Lock()
		delete(supervisor.starting, plugin.ID)
		var toStop *runningProcess
		var result *runningProcess
		if launchErr == nil && (supervisor.closed || supervisor.epochs[plugin.ID] != expectedEpoch) {
			launchErr = domain.NewError(domain.ErrHostUnavailable, "", errors.New("动漫宿主已停止"))
			toStop = running
		}
		var old *runningProcess
		if launchErr == nil {
			if current := supervisor.processes[plugin.ID]; current != nil && !current.isDone() {
				// 已提交的新进程或其他存活映射优先；基于旧快照的重复启动不得覆盖并停止它。
				toStop = running
				result = current
			} else {
				old = current
				supervisor.processes[plugin.ID] = running
				result = running
			}
		}
		supervisor.mu.Unlock()
		close(wait)
		if toStop != nil {
			if err := toStop.stop(); err != nil {
				supervisor.logCleanup(plugin.ID, err)
			}
		}
		if launchErr == nil {
			supervisor.finishAttempt(attempt)
		}
		if old != nil && old != running {
			if err := old.stop(); err != nil {
				supervisor.logCleanup(plugin.ID, err)
			}
		}
		if launchErr != nil {
			return nil, launchErr
		}
		return result, nil
	}
}

func (supervisor *Supervisor) resolvePackage(plugin domain.Plugin) (string, error) {
	if strings.TrimSpace(plugin.ID) == "" {
		return "", errors.New("插件 id 无效")
	}
	if plugin.PackagePath == "" {
		return "", errors.New("插件包路径为空")
	}
	target := plugin.PackagePath
	if !filepath.IsAbs(target) {
		target = filepath.Join(supervisor.dataDirectory, filepath.FromSlash(target))
	}
	target = filepath.Clean(target)
	pluginRoot := filepath.Join(filepath.Clean(supervisor.dataDirectory), "plugins")
	relative, err := filepath.Rel(pluginRoot, target)
	if err != nil || relative == "." || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", errors.New("插件包必须位于数据目录的 plugins 子目录")
	}
	return target, nil
}

type launchAttempt struct {
	pluginID string
	epoch    uint64
	ctx      context.Context
	cancel   context.CancelFunc
	done     chan struct{}
	mu       sync.Mutex
	running  *runningProcess
	canceled bool
}

func (attempt *launchAttempt) setRunning(running *runningProcess) {
	attempt.mu.Lock()
	attempt.running = running
	canceled := attempt.canceled
	attempt.mu.Unlock()
	if canceled {
		_ = running.stop()
	}
}

func (attempt *launchAttempt) cancelLaunch() error {
	attempt.mu.Lock()
	attempt.canceled = true
	running := attempt.running
	attempt.mu.Unlock()
	attempt.cancel()
	if running != nil {
		return running.stop()
	}
	return nil
}

func (supervisor *Supervisor) finishAttempt(attempt *launchAttempt) {
	supervisor.mu.Lock()
	delete(supervisor.attempts, attempt)
	supervisor.mu.Unlock()
	attempt.cancel()
	close(attempt.done)
}

func (supervisor *Supervisor) launch(ctx context.Context, plugin domain.Plugin, epoch uint64) (*runningProcess, *launchAttempt, error) {
	packagePath, err := supervisor.resolvePackage(plugin)
	if err != nil {
		return nil, nil, domain.NewError(domain.ErrPluginLoad, "", err)
	}
	token, err := randomToken()
	if err != nil {
		return nil, nil, domain.NewError(domain.ErrHostUnavailable, "", err)
	}
	tmpDirectory := filepath.Join(supervisor.dataDirectory, "tmp")
	if err = os.MkdirAll(tmpDirectory, 0o750); err != nil {
		return nil, nil, domain.NewError(domain.ErrHostUnavailable, "", err)
	}
	readyFile := filepath.Join(tmpDirectory, "ready-"+shortDigest(plugin.ID)+"-"+token[:12]+".json")
	_ = os.Remove(readyFile)
	request := LaunchRequest{
		Name: "cloudstream-host-" + shortID(plugin.ID), JavaPath: supervisor.javaPath, JarPath: supervisor.jarPath,
		DataDirectory: supervisor.dataDirectory, PackagePath: packagePath, PluginID: plugin.ID, Token: token, ReadyFile: readyFile,
		Proxy: supervisor.proxy,
	}
	baseCtx, cancel := context.WithCancel(ctx)
	attempt := &launchAttempt{pluginID: plugin.ID, epoch: epoch, ctx: baseCtx, cancel: cancel, done: make(chan struct{})}
	supervisor.mu.Lock()
	if supervisor.closed || supervisor.epochs[plugin.ID] != epoch {
		supervisor.mu.Unlock()
		cancel()
		return nil, nil, domain.NewError(domain.ErrHostUnavailable, "", errors.New("动漫宿主已停止"))
	}
	supervisor.attempts[attempt] = struct{}{}
	supervisor.mu.Unlock()
	var running *runningProcess
	finished := false
	defer func() {
		if !finished {
			supervisor.finishAttempt(attempt)
		}
	}()
	stopRunning := func() {
		if stopErr := running.stop(); stopErr != nil {
			supervisor.logCleanup(plugin.ID, stopErr)
		}
	}
	process, err := supervisor.launcher.Start(request)
	if err != nil {
		_ = os.Remove(readyFile)
		if baseCtx.Err() != nil {
			return nil, nil, domain.NewError(domain.ErrHostUnavailable, "", baseCtx.Err())
		}
		return nil, nil, domain.NewError(domain.ErrHostUnavailable, "", err)
	}
	running = newRunningProcess(supervisor, plugin, packagePath, process, token, readyFile)
	attempt.setRunning(running)
	if baseCtx.Err() != nil {
		stopRunning()
		return nil, nil, domain.NewError(domain.ErrHostUnavailable, "", baseCtx.Err())
	}
	startCtx, startCancel := context.WithTimeout(baseCtx, supervisor.startTimeout)
	defer startCancel()
	ready, err := supervisor.waitReady(startCtx, running)
	if err != nil {
		stopRunning()
		if baseCtx.Err() != nil {
			return nil, nil, domain.NewError(domain.ErrHostUnavailable, "", baseCtx.Err())
		}
		return nil, nil, err
	}
	running.baseURL = "http://127.0.0.1:" + strconv.Itoa(ready.Port)
	health, err := running.health(startCtx)
	if err != nil {
		mapped := supervisor.launchCallError(startCtx, running, err)
		stopRunning()
		if baseCtx.Err() != nil {
			return nil, nil, domain.NewError(domain.ErrHostUnavailable, "", baseCtx.Err())
		}
		return nil, nil, mapped
	}
	// 宿主协议 v3 起 /v1/home 按分区返回 tabs/items，旧版本客户端与宿主不可混用。
	if health.Protocol != 3 {
		stopRunning()
		if baseCtx.Err() != nil {
			return nil, nil, domain.NewError(domain.ErrHostUnavailable, "", baseCtx.Err())
		}
		return nil, nil, domain.NewError(domain.ErrPluginLoad, "动漫宿主协议不兼容", errors.New("宿主协议版本不受支持"))
	}
	if health.Status != "ok" || health.Runtime != "cloudstream" || health.PluginID != plugin.ID {
		stopRunning()
		if baseCtx.Err() != nil {
			return nil, nil, domain.NewError(domain.ErrHostUnavailable, "", baseCtx.Err())
		}
		return nil, nil, domain.NewError(domain.ErrPluginLoad, "", errors.New("宿主健康检查与协议不一致"))
	}
	providers, err := running.listProviders(startCtx)
	if err != nil {
		stopRunning()
		if baseCtx.Err() != nil {
			return nil, nil, domain.NewError(domain.ErrHostUnavailable, "", baseCtx.Err())
		}
		if startCtx.Err() != nil {
			return nil, nil, domain.NewError(domain.ErrHostUnavailable, "", startCtx.Err())
		}
		return nil, nil, domain.NewError(domain.ErrPluginLoad, "", err)
	}
	if len(providers) == 0 || len(providers) != ready.ProviderCount || len(providers) != len(health.Providers) {
		stopRunning()
		if baseCtx.Err() != nil {
			return nil, nil, domain.NewError(domain.ErrHostUnavailable, "", baseCtx.Err())
		}
		return nil, nil, domain.NewError(domain.ErrPluginLoad, "", errors.New("插件未提供一致的可用提供商"))
	}
	seen := make(map[string]bool, len(providers))
	for _, provider := range providers {
		if strings.TrimSpace(provider.ID) == "" || seen[provider.ID] {
			stopRunning()
			if baseCtx.Err() != nil {
				return nil, nil, domain.NewError(domain.ErrHostUnavailable, "", baseCtx.Err())
			}
			return nil, nil, domain.NewError(domain.ErrPluginLoad, "", errors.New("插件提供商元数据无效"))
		}
		seen[provider.ID] = true
	}
	for _, provider := range health.Providers {
		if !seen[provider.ID] {
			stopRunning()
			if baseCtx.Err() != nil {
				return nil, nil, domain.NewError(domain.ErrHostUnavailable, "", baseCtx.Err())
			}
			return nil, nil, domain.NewError(domain.ErrPluginLoad, "", errors.New("健康检查提供商列表不一致"))
		}
	}
	supervisor.mu.Lock()
	stopped := supervisor.closed || supervisor.epochs[plugin.ID] != epoch
	supervisor.mu.Unlock()
	if stopped || baseCtx.Err() != nil {
		stopRunning()
		return nil, nil, domain.NewError(domain.ErrHostUnavailable, "", errors.New("动漫宿主已停止"))
	}
	running.providers = append([]domain.Provider(nil), providers...)
	if removeErr := os.Remove(readyFile); removeErr != nil && !os.IsNotExist(removeErr) {
		supervisor.logCleanup(plugin.ID, errors.New("清理动漫宿主 ready 文件失败"))
	}
	finished = true
	return running, attempt, nil
}

func (supervisor *Supervisor) waitReady(ctx context.Context, running *runningProcess) (*readyInfo, error) {
	ticker := time.NewTicker(supervisor.pollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil, domain.NewError(domain.ErrHostUnavailable, "", ctx.Err())
		case <-running.done:
			return nil, domain.NewError(domain.ErrPluginLoad, "", errors.New("宿主进程在就绪前退出"))
		case <-ticker.C:
			data, err := os.ReadFile(running.readyFile)
			if err != nil {
				if os.IsNotExist(err) {
					continue
				}
				return nil, domain.NewError(domain.ErrPluginLoad, "", err)
			}
			if len(data) == 0 {
				continue
			}
			var ready readyInfo
			if err = json.Unmarshal(data, &ready); err != nil || ready.Port < 1 || ready.Port > 65535 || ready.PID < 1 || ready.ProviderCount < 0 {
				return nil, domain.NewError(domain.ErrPluginLoad, "", errors.New("ready 文件内容无效"))
			}
			return &ready, nil
		}
	}
}

func (supervisor *Supervisor) launchCallError(startCtx context.Context, running *runningProcess, err error) error {
	if startCtx.Err() != nil {
		return domain.NewError(domain.ErrHostUnavailable, "", startCtx.Err())
	}
	if errors.Is(err, errProtocol) {
		return domain.NewError(domain.ErrPluginLoad, "", err)
	}
	select {
	case <-running.done:
		return domain.NewError(domain.ErrPluginLoad, "", err)
	default:
	}
	return domain.NewError(domain.ErrHostUnavailable, "", err)
}

func (supervisor *Supervisor) processForProvider(ctx context.Context, providerID string) (*runningProcess, error) {
	if running := supervisor.findProvider(providerID); running != nil {
		return running, nil
	}
	if !supervisor.Configured() {
		return nil, domain.NewError(domain.ErrHostUnavailable, "动漫宿主未配置", errors.New("CloudStream 宿主 JAR 未配置"))
	}
	if _, err := supervisor.Providers(ctx); err != nil {
		return nil, err
	}
	if running := supervisor.findProvider(providerID); running != nil {
		return running, nil
	}
	return nil, domain.NewError(domain.ErrPluginNotFound, "", errors.New("未找到提供商"))
}

func (supervisor *Supervisor) findProvider(providerID string) *runningProcess {
	supervisor.mu.Lock()
	defer supervisor.mu.Unlock()
	for _, running := range supervisor.processes {
		if running.isDone() {
			continue
		}
		for _, provider := range running.providers {
			if provider.ID == providerID {
				return running
			}
		}
	}
	return nil
}

func (supervisor *Supervisor) stopRunning(running *runningProcess) {
	supervisor.mu.Lock()
	if supervisor.processes[running.plugin.ID] == running {
		delete(supervisor.processes, running.plugin.ID)
	}
	supervisor.mu.Unlock()
	if err := running.stop(); err != nil {
		supervisor.logCleanup(running.plugin.ID, err)
	}
}

func (supervisor *Supervisor) removeExited(running *runningProcess) {
	supervisor.mu.Lock()
	defer supervisor.mu.Unlock()
	if current := supervisor.processes[running.plugin.ID]; current == running {
		delete(supervisor.processes, running.plugin.ID)
	}
}

type runningProcess struct {
	supervisor  *Supervisor
	plugin      domain.Plugin
	packagePath string
	process     Process
	token       string
	readyFile   string
	baseURL     string
	providers   []domain.Provider
	done        chan struct{}
	waitErr     error
	stopOnce    sync.Once
	stopErr     error
	transport   *http.Transport
	client      *http.Client
}

func newRunningProcess(supervisor *Supervisor, plugin domain.Plugin, packagePath string, process Process, token, readyFile string) *runningProcess {
	transport := &http.Transport{Proxy: nil, MaxIdleConnsPerHost: 2, IdleConnTimeout: 30 * time.Second}
	running := &runningProcess{
		supervisor: supervisor, plugin: plugin, packagePath: packagePath, process: process,
		token: token, readyFile: readyFile, done: make(chan struct{}), transport: transport,
	}
	running.client = &http.Client{
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	go running.wait()
	go drain(process.Stdout())
	go drain(process.Stderr())
	return running
}

func (running *runningProcess) wait() {
	running.waitErr = running.process.Wait()
	close(running.done)
	running.supervisor.removeExited(running)
	if err := running.stop(); err != nil {
		running.supervisor.logCleanup(running.plugin.ID, err)
	}
}

func (running *runningProcess) isDone() bool {
	select {
	case <-running.done:
		return true
	default:
		return false
	}
}

func (running *runningProcess) stop() error {
	running.stopOnce.Do(func() {
		running.transport.CloseIdleConnections()
		stopErr := running.process.Stop()
		var removeErr error
		if err := os.Remove(running.readyFile); err != nil && !os.IsNotExist(err) {
			// 不记录原始路径：ready 文件名包含从随机令牌派生的前缀。
			removeErr = errors.New("清理动漫宿主 ready 文件失败")
		}
		running.stopErr = errors.Join(stopErr, removeErr)
	})
	return running.stopErr
}

func drain(reader io.Reader) {
	if reader == nil {
		return
	}
	_, _ = io.Copy(io.Discard, reader)
}

func randomToken() (string, error) {
	buffer := make([]byte, 24)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("生成动漫宿主令牌失败: %w", err)
	}
	return hex.EncodeToString(buffer), nil
}

func shortID(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

func shortDigest(id string) string {
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:4])
}
