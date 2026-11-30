package domain

// EngineTaskTypes 返回主任务引擎领取的类型；批次父任务与 AI 分析由各自执行器领取。
// 与 SQLite 领取查询的范围一致，启动时据此确认每种任务都已装配处理器。
func EngineTaskTypes() []string {
	engine := make([]string, 0, len(taskTypes))
	for _, kind := range taskTypes {
		switch kind {
		case "command_batch", "import_batch", "ai_analysis":
			continue
		}
		engine = append(engine, kind)
	}
	return engine
}
