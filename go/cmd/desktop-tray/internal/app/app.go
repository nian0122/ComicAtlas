// Package app 编排托盘、控制服务与后端子进程的生命周期。
package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"comicatlas.local/desktop-tray/internal/config"
	"comicatlas.local/desktop-tray/internal/control"
	"comicatlas.local/desktop-tray/internal/ports"
	trayactions "comicatlas.local/desktop-tray/internal/tray/actions"
)

const (
	// portAttempts 是端口冲突时连续尝试的端口对数量。
	portAttempts = 20
	// statusTimeout 是探测已有实例控制服务的超时。
	statusTimeout = 2 * time.Second
	// backendStopTimeout 是退出时等待后端优雅停止的最长时间。
	backendStopTimeout = 20 * time.Second
	// backendReadyTimeout 是重启后等待后端就绪的最长时间。
	backendReadyTimeout = 180 * time.Second
)

// Backend 是托盘监管的后端子进程，Start 负责真正启动。
type Backend interface {
	Start() error
	WaitReady(ctx context.Context) error
	Stop(ctx context.Context) error
	PID() int
}

// BackendFactory 根据配置构造尚未启动的后端适配器。
type BackendFactory func(config.Config) (Backend, error)

// Opener 负责在系统默认程序中打开目标。
type Opener interface {
	Open(target string) error
}

// Tray 是系统托盘；Run 在当前 goroutine 阻塞，Quit 请求退出。
type Tray interface {
	Run(onReady, onExit func())
	Quit()
}

// Actions 是托盘菜单触发的动作。
type Actions = trayactions.Actions

// actionSetter 由需要注入菜单回调的托盘实现。
type actionSetter interface {
	SetActions(Actions)
}

// Options 是 Run 的依赖注入集合。
type Options struct {
	ConfigPath     string
	InstallDir     string
	Version        string
	Autostart      bool
	SourceProxy    *url.URL
	BackendFactory BackendFactory
	Opener         Opener
	Tray           Tray
}

// Run 加载配置、选择端口、启动控制服务与后端，然后进入托盘事件循环。
func Run(ctx context.Context, opts Options) error {
	if err := opts.validate(); err != nil {
		return err
	}

	configRoot := filepath.Dir(opts.ConfigPath)
	cfg, err := config.Load(opts.ConfigPath)
	if err != nil {
		return err
	}
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("配置无效：%w", err)
	}
	cfg.Proxy = opts.SourceProxy
	if err := os.MkdirAll(configRoot, 0o750); err != nil {
		return fmt.Errorf("创建配置根 %s 失败：%w", configRoot, err)
	}
	if err := os.MkdirAll(cfg.DataRoot, 0o750); err != nil {
		return fmt.Errorf("创建数据根 %s 失败：%w", cfg.DataRoot, err)
	}
	if err := os.MkdirAll(filepath.Join(configRoot, "logs"), 0o750); err != nil {
		return fmt.Errorf("创建日志目录失败：%w", err)
	}

	runner := &runner{
		opts:       opts,
		cfg:        cfg,
		configRoot: configRoot,
		statePath:  filepath.Join(configRoot, "runtime", "tray.json"),
	}

	handled, err := runner.openExisting(ctx)
	if err != nil {
		return err
	}
	if handled {
		return nil
	}

	readingPort, managementPort, err := ports.Select(cfg.ReadingPort, cfg.ManagementPort, cfg.ReadingBind, cfg.ManagementBind, cfg.StrictPorts, portAttempts)
	if err != nil {
		return err
	}
	cfg.ReadingPort = readingPort
	cfg.ManagementPort = managementPort
	if !cfg.StrictPorts {
		if err := cfg.Save(opts.ConfigPath); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(cfg.DataRoot, 0o750); err != nil {
		return fmt.Errorf("创建数据根 %s 失败：%w", cfg.DataRoot, err)
	}
	runner.cfg = cfg
	runner.readingPort = readingPort
	runner.managementPort = managementPort

	runCtx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()
	runner.runCtx = runCtx
	runner.stopCh = make(chan struct{}, 1)
	doneCh := make(chan struct{})
	defer close(doneCh)

	server := control.NewServer(control.Handlers{
		Open: func() {
			_ = runner.openReading()
		},
		Stop: runner.signalStop,
		Status: func() control.State {
			return runner.state()
		},
	})
	controlPort, err := server.Start()
	if err != nil {
		return err
	}
	runner.mu.Lock()
	runner.controlPort = controlPort
	runner.mu.Unlock()

	go runner.watchStop(ctx, cancelRun, doneCh)

	backend, err := opts.BackendFactory(cfg)
	if err != nil {
		runner.shutdown(false)
		_ = server.Close()
		return fmt.Errorf("创建后端失败：%w", err)
	}
	runner.mu.Lock()
	runner.backend = backend
	runner.mu.Unlock()

	if err := runner.startBackend(backend); err != nil {
		runner.shutdown(false)
		_ = server.Close()
		return err
	}
	if runner.isStopping() {
		_ = server.Close()
		return nil
	}

	if err := backend.WaitReady(runCtx); err != nil {
		if runCtx.Err() != nil {
			runner.shutdown(true)
			_ = server.Close()
			return nil
		}
		runner.shutdown(false)
		_ = server.Close()
		return fmt.Errorf("等待后端就绪失败：%w", err)
	}

	if runCtx.Err() != nil {
		runner.shutdown(true)
		_ = server.Close()
		return nil
	}

	if !opts.Autostart && cfg.OpenBrowserOnStart {
		_ = runner.openReading()
	}

	runner.setActions()
	opts.Tray.Run(func() {}, func() {})

	runner.shutdown(true)
	if err := server.Close(); err != nil {
		return err
	}
	return nil
}

// startBackend 在停止请求之前启动后端并写入状态。
func (r *runner) startBackend(backend Backend) error {
	r.opMu.Lock()
	defer r.opMu.Unlock()

	if r.stopping {
		return nil
	}
	if err := backend.Start(); err != nil {
		return fmt.Errorf("启动后端失败：%w", err)
	}
	return r.writeState()
}

// isStopping 报告停止流程是否已经开始。
func (r *runner) isStopping() bool {
	r.opMu.Lock()
	defer r.opMu.Unlock()
	return r.stopping
}

// validate 检查必需依赖，避免运行到一半才发现缺失。
func (o Options) validate() error {
	if strings.TrimSpace(o.ConfigPath) == "" {
		return fmt.Errorf("配置路径不能为空")
	}
	if strings.TrimSpace(o.InstallDir) == "" {
		return fmt.Errorf("安装目录不能为空")
	}
	if o.BackendFactory == nil {
		return fmt.Errorf("后端工厂不能为空")
	}
	if o.Opener == nil {
		return fmt.Errorf("打开器不能为空")
	}
	if o.Tray == nil {
		return fmt.Errorf("托盘不能为空")
	}
	return nil
}

// runner 保存一次运行期间的可变状态。
type runner struct {
	opts       Options
	cfg        config.Config
	configRoot string
	statePath  string
	runCtx     context.Context

	readingPort    int
	managementPort int
	controlPort    int

	mu       sync.Mutex
	backend  Backend
	stopCh   chan struct{}
	opMu     sync.Mutex
	stopping bool

	shutdownOnce sync.Once
}

// openExisting 在已有实例可用时打开其阅读页并报告已处理。
func (r *runner) openExisting(ctx context.Context) (bool, error) {
	state, err := control.ReadState(r.statePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		_ = control.RemoveState(r.statePath)
		return false, nil
	}

	probeCtx, cancel := context.WithTimeout(ctx, statusTimeout)
	defer cancel()
	if _, err := control.Do(probeCtx, state.ControlPort, "status"); err != nil {
		if ctx.Err() == nil {
			_ = control.RemoveState(r.statePath)
		}
		return false, nil
	}

	if err := r.opts.Opener.Open(readingURL(state.ReadingPort)); err != nil {
		return true, err
	}
	return true, nil
}

// watchStop 在上下文取消、停止请求或正常退出时取消启动并执行一次性清理。
func (r *runner) watchStop(ctx context.Context, cancel context.CancelFunc, done <-chan struct{}) {
	select {
	case <-ctx.Done():
	case <-r.stopCh:
	case <-done:
		return
	}
	cancel()
	r.shutdown(true)
}

// signalStop 非阻塞地请求停止，供控制服务快速返回 200。
func (r *runner) signalStop() {
	select {
	case r.stopCh <- struct{}{}:
	default:
	}
}

// shutdown 幂等地停止后端、删除状态并按需退出托盘。
func (r *runner) shutdown(quitTray bool) {
	r.shutdownOnce.Do(func() {
		r.opMu.Lock()
		r.stopping = true
		r.mu.Lock()
		backend := r.backend
		r.mu.Unlock()
		if backend != nil {
			stopCtx, cancel := context.WithTimeout(context.Background(), backendStopTimeout)
			_ = backend.Stop(stopCtx)
			cancel()
		}
		r.opMu.Unlock()

		_ = control.RemoveState(r.statePath)
		if quitTray && r.opts.Tray != nil {
			r.opts.Tray.Quit()
		}
	})
}

// state 返回控制服务对外展示的当前状态。
func (r *runner) state() control.State {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.currentState()
}

// currentState 在调用方已持锁时构造状态。
func (r *runner) currentState() control.State {
	backendPID := 0
	if r.backend != nil {
		backendPID = r.backend.PID()
	}
	return control.State{
		PID:            os.Getpid(),
		ControlPort:    r.controlPort,
		ReadingPort:    r.readingPort,
		ManagementPort: r.managementPort,
		BackendPID:     backendPID,
		Version:        r.opts.Version,
	}
}

// writeState 写入运行状态。
func (r *runner) writeState() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.writeStateLocked()
}

// writeStateLocked 在调用方已持锁时写入运行状态。
func (r *runner) writeStateLocked() error {
	return control.WriteState(r.statePath, r.currentState())
}

// setActions 在托盘支持时注入菜单回调。
func (r *runner) setActions() {
	setter, ok := r.opts.Tray.(actionSetter)
	if !ok {
		return
	}
	setter.SetActions(Actions{
		OpenApp:     func() { _ = r.openReading() },
		OpenAdmin:   func() { _ = r.opts.Opener.Open(r.managementURL()) },
		OpenDataDir: func() { _ = r.opts.Opener.Open(r.cfg.DataRoot) },
		OpenLogs:    func() { _ = r.opts.Opener.Open(filepath.Join(r.configRoot, "logs")) },
		Restart:     func() { go r.restart() },
		Quit:        r.signalStop,
	})
}

// restart 串行地停止并重新启动后端，同时刷新状态。
func (r *runner) restart() {
	r.opMu.Lock()
	defer r.opMu.Unlock()

	if r.stopping {
		return
	}
	r.mu.Lock()
	backend := r.backend
	r.mu.Unlock()
	if backend == nil {
		return
	}

	stopCtx, stopCancel := context.WithTimeout(context.Background(), backendStopTimeout)
	err := backend.Stop(stopCtx)
	stopCancel()
	if err != nil {
		return
	}
	if err := backend.Start(); err != nil {
		return
	}

	readyCtx, readyCancel := context.WithTimeout(r.runCtx, backendReadyTimeout)
	err = backend.WaitReady(readyCtx)
	readyCancel()
	if err != nil {
		return
	}

	if err := r.writeState(); err != nil {
		return
	}
	_ = r.opts.Opener.Open(readingURL(r.readingPort))
}

// openReading 打开阅读页。
func (r *runner) openReading() error {
	return r.opts.Opener.Open(readingURL(r.readingPort))
}

// managementURL 返回管理页地址；通配绑定使用回环地址访问本机。
func (r *runner) managementURL() string {
	return "http://" + net.JoinHostPort(config.ConnectHost(r.cfg.ManagementBind), strconv.Itoa(r.managementPort)) + "/manage"
}

// readingURL 由阅读端口构造回环地址。
func readingURL(port int) string {
	return "http://127.0.0.1:" + strconv.Itoa(port) + "/"
}
