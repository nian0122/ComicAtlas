package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"time"

	"comicatlas.local/desktop-tray/internal/app"
	"comicatlas.local/desktop-tray/internal/backend"
	"comicatlas.local/desktop-tray/internal/backup"
	"comicatlas.local/desktop-tray/internal/config"
	"comicatlas.local/desktop-tray/internal/console"
	"comicatlas.local/desktop-tray/internal/control"
	"comicatlas.local/desktop-tray/internal/tray"
)

// version 可在构建时通过 -ldflags "-X main.version=..." 覆盖。
var version = "0.0.0-dev"

const controlTimeout = 3 * time.Second

func main() {
	// 命令行模式复用父控制台；常驻启动不附加控制台，避免出现终端窗口。
	if len(os.Args) > 1 && os.Args[1] != "--autostart" && console.AttachParent() {
		console.BindStdio()
	}
	if len(os.Args) == 1 {
		runApp(false)
		return
	}
	if os.Args[1] == "--backup-sqlite" {
		runBackupSQLite(os.Args[2:])
		return
	}
	if len(os.Args) != 2 {
		notImplemented()
		return
	}

	switch os.Args[1] {
	case "--version":
		fmt.Println(version)
	case "--status":
		runControl("status", printState)
	case "--open":
		runControl("open", func(control.State) {
			fmt.Println("已打开 ComicAtlas")
		})
	case "--stop":
		runControl("stop", func(control.State) {
			fmt.Println("已停止 ComicAtlas")
		})
	case "--autostart":
		runApp(true)
	default:
		notImplemented()
	}
}

// runApp 组装配置根、后端工厂、打开器和托盘后进入应用编排。
func runApp(autostart bool) {
	configRoot, err := config.ConfigRoot()
	if err != nil {
		fail(err)
	}
	configPath := filepath.Join(configRoot, "config.json")

	installDir, err := executableDir()
	if err != nil {
		fail(err)
	}

	writeTrayLog(configRoot, "托盘启动，版本 "+version)
	if tray.NoTrayFallback() {
		writeTrayLog(configRoot, "未检测到桌面托盘环境（DISPLAY/WAYLAND_DISPLAY 为空），进入无托盘模式")
	}
	sourceProxy := config.SourceProxy()
	if sourceProxy != nil {
		writeTrayLog(configRoot, "书源代理："+sourceProxy.String())
	} else {
		writeTrayLog(configRoot, "书源代理：未配置，直连")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	icon := trayIconPNG
	if runtime.GOOS == "windows" {
		icon = trayIconICO
	}

	if err := app.Run(ctx, app.Options{
		ConfigPath:     configPath,
		InstallDir:     installDir,
		Version:        version,
		Autostart:      autostart,
		SourceProxy:    sourceProxy,
		BackendFactory: newBackendFactory(installDir, configRoot),
		Opener:         commandOpener{},
		Tray:           tray.New(icon),
	}); err != nil {
		fail(err)
	}
}

// processBackend 把 backend.Start 适配为 app.Backend。
type processBackend struct {
	installDir string
	configRoot string
	cfg        config.Config

	mu      sync.Mutex
	process *backend.Process
}

// newBackendFactory 返回生产后端工厂。
func newBackendFactory(installDir, configRoot string) app.BackendFactory {
	return func(cfg config.Config) (app.Backend, error) {
		return &processBackend{installDir: installDir, configRoot: configRoot, cfg: cfg}, nil
	}
}

// Start 启动 comicatlas 子进程并为本次运行创建日志。
func (p *processBackend) Start() error {
	logPath := filepath.Join(p.configRoot, "logs", "backend-"+time.Now().Format("20060102-150405.000")+".log")
	process, err := backend.Start(backend.Options{
		BinaryPath:      filepath.Join(p.installDir, backendExecutable()),
		WorkDir:         p.installDir,
		LogPath:         logPath,
		Env:             p.cfg.Env(p.installDir),
		ReadingPort:     p.cfg.ReadingPort,
		ManagementPort:  p.cfg.ManagementPort,
		ManagementBind:  p.cfg.ManagementBind,
		ShutdownTimeout: 15 * time.Second,
	})
	if err != nil {
		return err
	}
	p.mu.Lock()
	p.process = process
	p.mu.Unlock()
	return nil
}

// WaitReady 等待后端子进程健康检查通过。
func (p *processBackend) WaitReady(ctx context.Context) error {
	p.mu.Lock()
	process := p.process
	p.mu.Unlock()
	if process == nil {
		return fmt.Errorf("后端尚未启动")
	}
	return process.WaitReady(ctx)
}

// Stop 停止后端子进程；未启动时返回 nil。
func (p *processBackend) Stop(ctx context.Context) error {
	p.mu.Lock()
	process := p.process
	p.mu.Unlock()
	if process == nil {
		return nil
	}

	err := process.Stop(ctx)
	p.mu.Lock()
	if p.process == process {
		p.process = nil
	}
	p.mu.Unlock()
	return err
}

// PID 返回后端子进程号。
func (p *processBackend) PID() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.process == nil {
		return 0
	}
	return p.process.PID()
}

// backendExecutable 返回后端文件名。
func backendExecutable() string {
	if runtime.GOOS == "windows" {
		return "comicatlas.exe"
	}
	return "comicatlas"
}

// executableDir 返回托盘程序所在目录；Linux 上解析符号链接以定位真实安装目录。
func executableDir() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("定位程序路径失败：%w", err)
	}
	if runtime.GOOS == "linux" {
		if resolved, resolveErr := filepath.EvalSymlinks(executable); resolveErr == nil {
			executable = resolved
		}
	}
	return filepath.Dir(executable), nil
}

// commandOpener 使用系统默认程序打开目标，不等待其退出。
type commandOpener struct{}

// Open 启动系统打开命令。
func (commandOpener) Open(target string) error {
	var command *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		command = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	case "linux":
		command = exec.Command("xdg-open", target)
	default:
		return fmt.Errorf("当前平台 %s 不支持自动打开", runtime.GOOS)
	}
	if err := command.Start(); err != nil {
		return fmt.Errorf("打开 %s 失败：%w", target, err)
	}
	go func() {
		_ = command.Wait()
	}()
	return nil
}

// writeTrayLog 追加托盘日志；失败时静默，不影响启动。
func writeTrayLog(configRoot, message string) {
	directory := filepath.Join(configRoot, "logs")
	if err := os.MkdirAll(directory, 0o750); err != nil {
		return
	}
	file, err := os.OpenFile(filepath.Join(directory, "tray.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o640)
	if err != nil {
		return
	}
	defer file.Close()
	_, _ = fmt.Fprintf(file, "%s %s\n", time.Now().Format(time.RFC3339), message)
}

// runControl 读取运行状态、调用控制服务，成功时执行输出回调。
func runControl(action string, onSuccess func(control.State)) {
	statePath, err := stateFilePath()
	if err != nil {
		fail(err)
	}
	state, err := control.ReadState(statePath)
	if err != nil {
		fail(fmt.Errorf("无法读取托盘运行状态，请确认托盘已启动：%w", err))
	}

	ctx, cancel := context.WithTimeout(context.Background(), controlTimeout)
	defer cancel()
	current, err := control.Do(ctx, state.ControlPort, action)
	if err != nil {
		fail(fmt.Errorf("控制托盘失败：%w", err))
	}
	onSuccess(current)
}

// stateFilePath 返回 <配置根>/runtime/tray.json。
func stateFilePath() (string, error) {
	root, err := config.ConfigRoot()
	if err != nil {
		return "", fmt.Errorf("定位配置根失败：%w", err)
	}
	return filepath.Join(root, "runtime", "tray.json"), nil
}

// printState 输出托盘运行状态字段。
func printState(state control.State) {
	fmt.Printf("托盘 PID: %d\n", state.PID)
	fmt.Printf("控制端口: %d\n", state.ControlPort)
	fmt.Printf("阅读端口: %d\n", state.ReadingPort)
	fmt.Printf("管理端口: %d\n", state.ManagementPort)
	fmt.Printf("后端 PID: %d\n", state.BackendPID)
	fmt.Printf("版本: %s\n", state.Version)
}

// runBackupSQLite 读取配置并调用安装目录下的后端生成升级前 SQLite 快照。
func runBackupSQLite(args []string) {
	if len(args) > 1 {
		fail(fmt.Errorf("--backup-sqlite 最多接受一个目标路径"))
	}

	configRoot, err := config.ConfigRoot()
	if err != nil {
		fail(fmt.Errorf("定位配置根失败：%w", err))
	}
	configPath := filepath.Join(configRoot, "config.json")
	if _, err := os.Stat(configPath); err != nil {
		fail(fmt.Errorf("读取配置 %s 失败：%w", configPath, err))
	}
	cfg, err := config.Load(configPath)
	if err != nil {
		fail(err)
	}
	if err := cfg.Validate(); err != nil {
		fail(fmt.Errorf("配置无效：%w", err))
	}

	dataDir := filepath.Join(cfg.DataRoot, "data")
	destination := filepath.Join(cfg.DataRoot, "backups",
		fmt.Sprintf("upgrade-%s-%s.db", version, time.Now().Format("20060102-150405")))
	if len(args) == 1 {
		if !filepath.IsAbs(args[0]) {
			fail(fmt.Errorf("快照目标 %q 必须为绝对路径", args[0]))
		}
		destination = args[0]
	}

	installDir, err := executableDir()
	if err != nil {
		fail(err)
	}
	backendBinary := filepath.Join(installDir, backendExecutable())
	if err := backup.Snapshot(context.Background(), execRunner{}, backendBinary, dataDir, destination); err != nil {
		fail(err)
	}
	fmt.Printf("快照已写入 %s\n", destination)
}

// execRunner 通过系统 PATH 或绝对路径执行后端命令。
type execRunner struct{}

// Run 执行命令并把后端标准错误直接转发到当前终端。
func (execRunner) Run(ctx context.Context, name string, args ...string) error {
	command := exec.CommandContext(ctx, name, args...)
	command.SysProcAttr = console.NoWindowSysProcAttr()
	command.Stderr = os.Stderr
	return command.Run()
}

// fail 输出中文错误并以退出码 1 结束。
func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

// notImplemented 提示未知或尚未实现的参数并退出。
func notImplemented() {
	fmt.Fprintln(os.Stderr, "桌面托盘尚未实现该命令，支持 --version、--status、--open、--stop、--autostart、--backup-sqlite；无参数启动托盘")
	os.Exit(1)
}
