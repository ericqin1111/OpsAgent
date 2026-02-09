package docker

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ericqin1111/OpsAgent/internal/core"
)

// ContainerHealthRule 根据容器状态生成最小健康告警。
type ContainerHealthRule struct{}

func NewContainerHealthRule() *ContainerHealthRule {
	return &ContainerHealthRule{}
}

func (r *ContainerHealthRule) Name() string {
	return "docker.container_health"
}

func (r *ContainerHealthRule) RequiredEvidence() []string {
	return []string{containerStateEvidenceType}
}

func (r *ContainerHealthRule) Evaluate(evidences []core.Evidence) []core.Finding {
	findings := make([]core.Finding, 0)

	for _, evidence := range evidences {
		if evidence.Type != containerStateEvidenceType {
			continue
		}

		containerName := getString(evidence.Data, "name")
		status := strings.ToLower(getString(evidence.Data, "status"))
		exitCode := getInt64(evidence.Data, "exit_code")
		restartCount := getInt64(evidence.Data, "restart_count")
		health := strings.ToLower(getString(evidence.Data, "health_status"))

		if status == "dead" {
			findings = append(findings, buildCriticalFinding(
				fmt.Sprintf("容器 %s 已处于 dead 状态", containerName),
				"容器生命周期已终止，通常代表底层运行异常或资源故障。",
				fmt.Sprintf("docker inspect %s && docker logs %s --tail 50", containerName, containerName),
			))
		}

		if status == "exited" && exitCode != 0 {
			findings = append(findings, buildCriticalFinding(
				fmt.Sprintf("容器 %s 异常退出 (exit code: %d)", containerName, exitCode),
				"容器进程退出码非 0，代表应用或依赖启动失败。",
				fmt.Sprintf("docker logs %s --tail 100", containerName),
			))
		}

		if status == "restarting" || restartCount > 3 {
			findings = append(findings, buildCriticalFinding(
				fmt.Sprintf("容器 %s 出现重启风暴 (restart count: %d)", containerName, restartCount),
				"频繁重启会掩盖根因并放大系统不稳定性。",
				fmt.Sprintf("docker inspect %s --format '{{.RestartCount}}'", containerName),
			))
		}

		if health == "unhealthy" {
			findings = append(findings, core.Finding{
				Severity:    core.SeverityWarning,
				Summary:     fmt.Sprintf("容器 %s 健康检查失败 (unhealthy)", containerName),
				EvidenceRef: []string{containerStateEvidenceType},
				Detail:      "容器进程可能仍在运行，但健康探针已判定不可用。",
				Suggestion:  fmt.Sprintf("docker inspect %s --format '{{json .State.Health}}'", containerName),
				Verify:      fmt.Sprintf("docker inspect %s --format '{{.State.Health.Status}}'", containerName),
			})
		}
	}

	return findings
}

func buildCriticalFinding(summary, detail, verifyCmd string) core.Finding {
	return core.Finding{
		Severity:    core.SeverityCritical,
		Summary:     summary,
		EvidenceRef: []string{containerStateEvidenceType},
		Detail:      detail,
		Suggestion:  "优先排查退出前日志、镜像启动命令与依赖可达性。",
		Verify:      verifyCmd,
	}
}

func getString(data map[string]any, key string) string {
	v, ok := data[key]
	if !ok || v == nil {
		return ""
	}
	s, ok := v.(string)
	if ok {
		return s
	}
	return fmt.Sprintf("%v", v)
}

func getInt64(data map[string]any, key string) int64 {
	v, ok := data[key]
	if !ok || v == nil {
		return 0
	}
	switch value := v.(type) {
	case int:
		return int64(value)
	case int32:
		return int64(value)
	case int64:
		return value
	case float64:
		return int64(value)
	case string:
		n, err := strconv.ParseInt(value, 10, 64)
		if err == nil {
			return n
		}
	}
	return 0
}
