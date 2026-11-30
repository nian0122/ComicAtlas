package application

import (
	jobsports "comicatlas.local/backend/internal/modules/jobs/application/ports"
	"comicatlas.local/backend/internal/platform/persistence"
)

// NoopCompletion 用于无需在同一事务内写业务数据的任务：提交空动作，只更新任务状态。
func NoopCompletion() jobsports.Completion {
	return jobsports.Completion{Persist: persistence.NoopAction()}
}
