package output

import (
	"fmt"
	"strings"
	"time"

	"github.com/ericqin1111/OpsAgent/internal/core"
)

// RenderText 生成文本格式诊断报告。
func RenderText(diagnosis core.Diagnosis) string {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("=== 诊断报告: %s ===\n", diagnosis.Scenario))
	builder.WriteString(fmt.Sprintf("时间: %s\n\n", diagnosis.Timestamp.Format(time.DateTime)))

	if len(diagnosis.Findings) == 0 {
		builder.WriteString("未发现异常，所有容器运行正常。\n")
		return builder.String()
	}

	critical := 0
	warning := 0
	info := 0

	for _, finding := range diagnosis.Findings {
		level := strings.ToUpper(string(finding.Severity))
		builder.WriteString(fmt.Sprintf("[%s] %s\n", level, finding.Summary))
		if len(finding.EvidenceRef) > 0 {
			builder.WriteString(fmt.Sprintf("  证据: %s\n", strings.Join(finding.EvidenceRef, ", ")))
		}
		if finding.Detail != "" {
			builder.WriteString(fmt.Sprintf("  详情: %s\n", finding.Detail))
		}
		if finding.Suggestion != "" {
			builder.WriteString(fmt.Sprintf("  建议: %s\n", finding.Suggestion))
		}
		if finding.Verify != "" {
			builder.WriteString(fmt.Sprintf("  验证: %s\n", finding.Verify))
		}
		builder.WriteString("\n")

		switch finding.Severity {
		case core.SeverityCritical:
			critical++
		case core.SeverityWarning:
			warning++
		default:
			info++
		}
	}

	builder.WriteString(fmt.Sprintf("--- 共发现 %d 个问题 (%d critical, %d warning, %d info) ---\n", len(diagnosis.Findings), critical, warning, info))
	return builder.String()
}
