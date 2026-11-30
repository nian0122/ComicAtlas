package control

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const (
	listenNetwork   = "tcp"
	listenHost      = "127.0.0.1"
	clientTimeout   = 2 * time.Second
	shutdownTimeout = 2 * time.Second
)

// Handlers 是控制服务调用的回调；Status 返回当前运行状态。
type Handlers struct {
	Open   func()
	Stop   func()
	Status func() State
}

// Server 只监听 127.0.0.1 的控制服务。
type Server struct {
	handlers Handlers

	mu       sync.Mutex
	server   *http.Server
	listener net.Listener
	done     chan struct{}
	closed   bool
}

// NewServer 创建控制服务；Listen 在 Start 时进行。
func NewServer(handlers Handlers) *Server {
	return &Server{handlers: handlers}
}

// Start 绑定 127.0.0.1:0 并开始服务，返回选中的控制端口。
func (s *Server) Start() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.listener != nil {
		return 0, fmt.Errorf("控制服务已启动")
	}

	listener, err := net.Listen(listenNetwork, net.JoinHostPort(listenHost, "0"))
	if err != nil {
		return 0, fmt.Errorf("监听控制端口失败: %w", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/status", s.method(http.MethodGet, s.handleStatus))
	mux.HandleFunc("/open", s.method(http.MethodPost, s.handleOpen))
	mux.HandleFunc("/stop", s.method(http.MethodPost, s.handleStop))

	server := &http.Server{Handler: mux}
	done := make(chan struct{})
	s.listener = listener
	s.server = server
	s.done = done
	go func() {
		_ = server.Serve(listener)
		close(done)
	}()

	port := listener.Addr().(*net.TCPAddr).Port
	return port, nil
}

// Close 停止服务并等待其退出；重复调用安全。
func (s *Server) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	server := s.server
	done := s.done
	s.mu.Unlock()

	if server == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	err := server.Shutdown(ctx)
	<-done
	if err != nil {
		return fmt.Errorf("关闭控制服务失败: %w", err)
	}
	return nil
}

// handleStatus 返回当前运行状态。
func (s *Server) handleStatus(w http.ResponseWriter, _ *http.Request) {
	s.writeState(w)
}

// handleOpen 先触发打开回调，再返回当前运行状态。
func (s *Server) handleOpen(w http.ResponseWriter, _ *http.Request) {
	if s.handlers.Open != nil {
		s.handlers.Open()
	}
	s.writeState(w)
}

// handleStop 先触发停止回调，再返回当前运行状态。
func (s *Server) handleStop(w http.ResponseWriter, _ *http.Request) {
	if s.handlers.Stop != nil {
		s.handlers.Stop()
	}
	s.writeState(w)
}

// writeState 以 JSON 返回当前状态。
func (s *Server) writeState(w http.ResponseWriter) {
	state := State{}
	if s.handlers.Status != nil {
		state = s.handlers.Status()
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(state)
}

// method 仅允许指定方法，其它方法返回 405。
func (s *Server) method(allowed string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, request *http.Request) {
		if request.Method != allowed {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		next(w, request)
	}
}

// Do 向后端控制服务发送动作请求并返回其状态。
func Do(ctx context.Context, controlPort int, action string) (State, error) {
	var method, path string
	switch action {
	case "status":
		method, path = http.MethodGet, "/status"
	case "open":
		method, path = http.MethodPost, "/open"
	case "stop":
		method, path = http.MethodPost, "/stop"
	default:
		return State{}, fmt.Errorf("未知控制动作 %q", action)
	}

	client := &http.Client{
		Timeout:   clientTimeout,
		Transport: &http.Transport{Proxy: nil},
	}
	url := "http://" + net.JoinHostPort(listenHost, strconv.Itoa(controlPort)) + path
	request, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return State{}, fmt.Errorf("构造控制请求失败: %w", err)
	}

	response, err := client.Do(request)
	if err != nil {
		return State{}, fmt.Errorf("请求控制服务失败: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return State{}, fmt.Errorf("控制服务返回状态 %d", response.StatusCode)
	}

	var state State
	if err := json.NewDecoder(response.Body).Decode(&state); err != nil {
		return State{}, fmt.Errorf("解析控制响应失败: %w", err)
	}
	return state, nil
}
