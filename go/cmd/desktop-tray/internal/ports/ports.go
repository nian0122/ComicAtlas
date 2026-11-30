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
)

const (
	listenNetwork    = "tcp"
	listenHost       = "127.0.0.1"
	clientTimeout    = 2 * time.Second
	pollInterval     = 150 * time.Millisecond
	maxResponseBytes = 1 << 20
	readyStatus      = "ready"
	healthReadyPath  = "/health/ready"
	minAllowedPort   = 1
	maxAllowedPort   = 65535
)

// ChoosePair 依次尝试从 start 开始的两两相邻端口对，返回第一对可同时绑定的端口。
// 每个端口都绑定在 127.0.0.1 上，返回前会释放监听。
func ChoosePair(start, attempts int) (reading, management int, err error) {
	return choosePair(start, attempts, net.Listen)
}

// choosePair 是 ChoosePair 的可注入实现，便于测试确定性控制监听结果。
func choosePair(start, attempts int, listen func(network, address string) (net.Listener, error)) (reading, management int, err error) {
	if start < minAllowedPort || start > maxAllowedPort {
		return 0, 0, fmt.Errorf("起始端口 %d 超出范围 %d..%d", start, minAllowedPort, maxAllowedPort)
	}
	if attempts < 1 {
		return 0, 0, fmt.Errorf("尝试次数 %d 必须大于 0", attempts)
	}
	lastPort := start + 2*attempts - 1
	if lastPort > maxAllowedPort {
		return 0, 0, fmt.Errorf("端口范围 %d..%d 超出上限 %d", start, lastPort, maxAllowedPort)
	}

	var lastErr error
	for index := 0; index < attempts; index++ {
		reading = start + 2*index
		management = reading + 1

		readingListener, err := listen(listenNetwork, net.JoinHostPort(listenHost, strconv.Itoa(reading)))
		if err != nil {
			lastErr = err
			continue
		}
		managementListener, err := listen(listenNetwork, net.JoinHostPort(listenHost, strconv.Itoa(management)))
		if err != nil {
			readingListener.Close()
			lastErr = err
			continue
		}
		readingListener.Close()
		managementListener.Close()
		return reading, management, nil
	}
	return 0, 0, fmt.Errorf("从 %d 起尝试 %d 对端口均不可用: %w", start, attempts, lastErr)
}

// WaitReady 轮询管理端口的 /health/ready，直到后端返回就绪、超时或上下文取消。
func WaitReady(ctx context.Context, managementPort int, timeout time.Duration) error {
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
	url := "http://" + net.JoinHostPort(listenHost, strconv.Itoa(managementPort)) + healthReadyPath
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
