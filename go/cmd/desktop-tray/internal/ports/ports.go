// Package ports 负责桌面托盘选择本地端口并探测后端就绪状态。
package ports

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"time"

	"comicatlas.local/desktop-tray/internal/config"
)

const (
	listenNetwork    = "tcp"
	clientTimeout    = 2 * time.Second
	pollInterval     = 150 * time.Millisecond
	maxResponseBytes = 1 << 20
	readyStatus      = "ready"
	healthReadyPath  = "/health/ready"
	minAllowedPort   = 1
	maxAllowedPort   = 65535
)

// Select 选择阅读与管理端口。strict 为 true 时只使用配置端口，任一不可用即失败；
// 否则从配置端口对开始，两端口同时 +2 递延，保持偏移量。
func Select(readingPort, managementPort int, readingBind, managementBind string, strict bool, attempts int) (int, int, error) {
	return selectPorts(readingPort, managementPort, readingBind, managementBind, strict, attempts, net.Listen)
}

// selectPorts 是 Select 的可注入实现，便于测试确定性控制监听结果。
func selectPorts(readingPort, managementPort int, readingBind, managementBind string, strict bool, attempts int, listen func(network, address string) (net.Listener, error)) (int, int, error) {
	if readingPort < minAllowedPort || readingPort > maxAllowedPort {
		return 0, 0, fmt.Errorf("阅读端口 %d 超出范围 %d..%d", readingPort, minAllowedPort, maxAllowedPort)
	}
	if managementPort < minAllowedPort || managementPort > maxAllowedPort {
		return 0, 0, fmt.Errorf("管理端口 %d 超出范围 %d..%d", managementPort, minAllowedPort, maxAllowedPort)
	}
	if readingPort == managementPort {
		return 0, 0, fmt.Errorf("阅读端口与管理端口不能相同")
	}
	if err := config.ValidateBind("阅读端", readingBind); err != nil {
		return 0, 0, err
	}
	if err := config.ValidateBind("管理端", managementBind); err != nil {
		return 0, 0, err
	}
	if attempts < 1 {
		return 0, 0, fmt.Errorf("尝试次数 %d 必须大于 0", attempts)
	}

	if strict {
		if err := probePort(listen, readingBind, readingPort); err != nil {
			return 0, 0, fmt.Errorf("阅读端口 %d 在 %s 上不可用: %w", readingPort, readingBind, err)
		}
		if err := probePort(listen, managementBind, managementPort); err != nil {
			return 0, 0, fmt.Errorf("管理端口 %d 在 %s 上不可用: %w", managementPort, managementBind, err)
		}
		return readingPort, managementPort, nil
	}

	var lastErr error
	for index := 0; index < attempts; index++ {
		reading := readingPort + 2*index
		management := managementPort + 2*index
		if reading > maxAllowedPort || management > maxAllowedPort {
			break
		}
		if err := probePort(listen, readingBind, reading); err != nil {
			lastErr = err
			continue
		}
		if err := probePort(listen, managementBind, management); err != nil {
			lastErr = err
			continue
		}
		return reading, management, nil
	}
	return 0, 0, fmt.Errorf("从 %d/%d 起尝试 %d 对端口均不可用: %w", readingPort, managementPort, attempts, lastErr)
}

func probePort(listen func(network, address string) (net.Listener, error), host string, port int) error {
	listener, err := listen(listenNetwork, net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		return err
	}
	return listener.Close()
}

// WaitReady 轮询管理端口的 /health/ready，直到后端返回就绪、超时或上下文取消。
func WaitReady(ctx context.Context, managementBind string, managementPort int, timeout time.Duration) error {
	if err := config.ValidateBind("管理端", managementBind); err != nil {
		return err
	}
	if managementPort < minAllowedPort || managementPort > maxAllowedPort {
		return fmt.Errorf("管理端口 %d 超出范围 %d..%d", managementPort, minAllowedPort, maxAllowedPort)
	}
	if timeout <= 0 {
		return fmt.Errorf("等待超时 %s 必须大于 0", timeout)
	}

	client := &http.Client{
		Timeout:   clientTimeout,
		Transport: &http.Transport{Proxy: nil},
	}
	url := "http://" + net.JoinHostPort(config.ConnectHost(managementBind), strconv.Itoa(managementPort)) + healthReadyPath
	deadline := time.Now().Add(timeout)

	var lastErr error
	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			if lastErr == nil {
				lastErr = context.DeadlineExceeded
			}
			return fmt.Errorf("等待后端就绪超时: %w", lastErr)
		}
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("等待后端就绪被取消: %w", err)
		}

		attemptTimeout := clientTimeout
		if remaining < attemptTimeout {
			attemptTimeout = remaining
		}
		attemptCtx, cancel := context.WithTimeout(ctx, attemptTimeout)
		err := probeReady(attemptCtx, client, url)
		cancel()
		if err == nil {
			return nil
		}
		lastErr = err

		if ctxErr := ctx.Err(); ctxErr != nil {
			return fmt.Errorf("等待后端就绪被取消: %w", ctxErr)
		}
		remaining = time.Until(deadline)
		if remaining <= 0 {
			return fmt.Errorf("等待后端就绪超时: %w", lastErr)
		}
		wait := pollInterval
		if remaining < wait {
			wait = remaining
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return fmt.Errorf("等待后端就绪被取消: %w", ctx.Err())
		case <-timer.C:
		}
	}
}

// probeReady 发起一次健康检查请求，仅在后端返回 200 且状态为 ready 时视为成功。
func probeReady(ctx context.Context, client *http.Client, url string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("构造健康检查请求失败: %w", err)
	}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("请求健康检查失败: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes))
	if err != nil {
		return fmt.Errorf("读取健康检查响应失败: %w", err)
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("健康检查返回状态 %d", response.StatusCode)
	}

	var envelope struct {
		Data struct {
			Status string `json:"status"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return fmt.Errorf("解析健康检查响应失败: %w", err)
	}
	if envelope.Data.Status != readyStatus {
		return fmt.Errorf("后端状态未就绪: %q", envelope.Data.Status)
	}
	return nil
}
