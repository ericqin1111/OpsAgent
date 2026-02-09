package docker

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/ericqin1111/OpsAgent/internal/core"
)

const containerStateEvidenceType = "docker.container.state"

// DockerClient 抽象 Docker SDK，便于后续替换与测试。
type DockerClient interface {
	ContainerList(ctx context.Context, options container.ListOptions) ([]types.Container, error)
	ContainerInspect(ctx context.Context, containerID string) (types.ContainerJSON, error)
}

// ContainerStateProbe 采集容器状态证据。
type ContainerStateProbe struct {
	client DockerClient
}

func NewContainerStateProbe(cli DockerClient) *ContainerStateProbe {
	return &ContainerStateProbe{client: cli}
}

func (p *ContainerStateProbe) Name() string {
	return "docker.container_state"
}

func (p *ContainerStateProbe) EvidenceType() string {
	return containerStateEvidenceType
}

func (p *ContainerStateProbe) Collect(ctx context.Context) ([]core.Evidence, error) {
	containers, err := p.client.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return nil, fmt.Errorf("list containers: %w", err)
	}

	evidences := make([]core.Evidence, 0, len(containers))	
	now := time.Now()
	for _, c := range containers {
		containerName := pickContainerName(c)

		inspect, inspectErr := p.client.ContainerInspect(ctx, c.ID)
		if inspectErr != nil {
			evidences = append(evidences, core.Evidence{
				Type:      containerStateEvidenceType,
				Timestamp: now,
				Source:    "docker inspect " + c.ID,
				Data: map[string]any{
					"id":            c.ID,
					"name":          containerName,
					"image":         c.Image,
					"status":        c.State,
					"inspect_error": inspectErr.Error(),
				},
			})
			continue
		}

		state := inspect.State
		health := ""
		startedAt := ""
		exitCode := int64(0)
		restartCount := int64(inspect.RestartCount)
		status := c.State
		if state != nil {
			if state.Health != nil {
				health = state.Health.Status
			}
			startedAt = state.StartedAt
			exitCode = int64(state.ExitCode)
			if state.Status != "" {
				status = state.Status
			}
		}

		evidences = append(evidences, core.Evidence{
			Type:      containerStateEvidenceType,
			Timestamp: now,
			Source:    "docker inspect " + c.ID,
			Data: map[string]any{
				"id":            c.ID,
				"name":          containerName,
				"image":         c.Image,
				"status":        status,
				"exit_code":     exitCode,
				"restart_count": restartCount,
				"health_status": health,
				"started_at":    startedAt,
			},
		})
	}

	return evidences, nil
}

func pickContainerName(c types.Container) string {
	if len(c.Names) == 0 {
		return c.ID
	}
	return strings.TrimPrefix(c.Names[0], "/")
}
