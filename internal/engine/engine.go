package engine

import (
	"context"
	"fmt"
	"time"

	"github.com/ericqin1111/OpsAgent/internal/core"
)

// Run 顺序执行 scenario：先采集 evidence，再执行规则判定。
func Run(ctx context.Context, scenario core.Scenario) core.Diagnosis {
	diagnosis := core.Diagnosis{
		Scenario:  scenario.Name,
		Timestamp: time.Now(),
		Evidences: make([]core.Evidence, 0),
		Findings:  make([]core.Finding, 0),
	}

	for _, probe := range scenario.Probes {
		evidences, err := probe.Collect(ctx)
		if err != nil {
			diagnosis.Findings = append(diagnosis.Findings, core.Finding{
				Severity:    core.SeverityWarning,
				Summary:     fmt.Sprintf("Probe %s 执行失败", probe.Name()),
				EvidenceRef: []string{probe.EvidenceType()},
				Detail:      err.Error(),
				Suggestion:  "检查 Docker daemon 是否可访问，并确认当前用户具备访问权限。",
				Verify:      "docker ps",
			})
			continue
		}
		diagnosis.Evidences = append(diagnosis.Evidences, evidences...)
	}

	for _, rule := range scenario.Rules {
		findings := rule.Evaluate(diagnosis.Evidences)
		diagnosis.Findings = append(diagnosis.Findings, findings...)
	}

	return diagnosis
}
