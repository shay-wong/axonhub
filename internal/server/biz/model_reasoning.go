// 职责: 为模型卡片导入和 Codex 目录补齐提供一致的思考等级及顺序。
// 关联文件:
//   internal/server/biz/model_catalog_apply.go
//   internal/server/biz/codex_catalog.go
//   frontend/src/features/models/data/reasoning-efforts.ts
// 注意事项:
//   这里只筛选已声明的选项。目录中的模式不一定能直接作为推理请求的 effort。

package biz

import (
	"slices"

	"github.com/samber/lo"

	"github.com/looplj/axonhub/llm"
)

type modelCardReasoningLevel struct {
	Effort      string `json:"effort"`
	Description string `json:"description"`
}

var modelCardLevels = []modelCardReasoningLevel{
	{llm.ReasoningEffortNone, "No additional reasoning"},
	{llm.ReasoningEffortMinimal, "Minimal reasoning for simple tasks"},
	{llm.ReasoningEffortLow, "Fast responses with lighter reasoning"},
	{llm.ReasoningEffortMedium, "Balances speed and reasoning depth for everyday tasks"},
	{llm.ReasoningEffortHigh, "Greater reasoning depth for complex problems"},
	{llm.ReasoningEffortXHigh, "Extra high reasoning depth for complex problems"},
	{llm.ReasoningEffortMax, "Maximum reasoning depth for the hardest problems"},
	{"ultra", "Maximum reasoning with automatic task delegation"},
	{"persistent", "Keep working on long-running tasks"},
}

func modelCardReasoningLevels(modelID string, selected []string) []modelCardReasoningLevel {
	return lo.Filter(modelCardLevels, func(level modelCardReasoningLevel, _ int) bool {
		return (level.Effort != "persistent" || modelID == "gpt-6.3-astra") && slices.Contains(selected, level.Effort)
	})
}
