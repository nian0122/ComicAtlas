package main

import (
	"context"
	"fmt"

	jobsapp "comicatlas.local/backend/internal/modules/jobs/application"
	jobsports "comicatlas.local/backend/internal/modules/jobs/application/ports"
	jobsdomain "comicatlas.local/backend/internal/modules/jobs/domain"
)

// validateTaskDispatch 确认引擎会领取的每种任务都有处理器；缺少时拒绝启动，
// 避免任务入队后才以未分类失败。
func validateTaskDispatch(handlers map[string]jobsapp.Handler) error {
	for _, kind := range jobsdomain.EngineTaskTypes() {
		if handlers[kind] == nil {
			return fmt.Errorf("任务类型缺少处理器: %s", kind)
		}
	}
	return nil
}

// 只分派启动时明确组装的任务；AI 与批次父任务由各自工作线程/协调器处理。
func routeTasks(handlers map[string]jobsapp.Handler) jobsapp.Handler {
	return func(ctx context.Context, task jobsdomain.Task) (jobsports.Completion, error) {
		handler := handlers[task.Type]
		if handler == nil {
			return jobsports.Completion{}, fmt.Errorf("任务类型未注册处理器: %w", jobsdomain.ErrValidation)
		}
		return handler(ctx, task)
	}
}
