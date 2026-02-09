package docker

import (
	"github.com/ericqin1111/OpsAgent/internal/core"
)

// NewDockerDomain 组装 Docker 诊断场景。
func NewDockerDomain(cli DockerClient) core.Scenario {
	return core.Scenario{
		Name:        "docker.container.health",
		Description: "采集容器状态并输出最小健康诊断",
		Probes: []core.Probe{
			NewContainerStateProbe(cli),
		},
		Rules: []core.Rule{
			NewContainerHealthRule(),
		},
	}
}
