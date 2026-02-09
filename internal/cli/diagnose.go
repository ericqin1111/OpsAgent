package cli

import (
	"fmt"
	"strings"

	dockerclient "github.com/docker/docker/client"
	"github.com/ericqin1111/OpsAgent/internal/docker"
	"github.com/ericqin1111/OpsAgent/internal/engine"
	"github.com/ericqin1111/OpsAgent/internal/output"
	"github.com/spf13/cobra"
)

func newDiagnoseCommand(format *string) *cobra.Command {
	return &cobra.Command{
		Use:   "diagnose",
		Short: "Run diagnosis pipeline (probe -> rule -> output)",
		RunE: func(cmd *cobra.Command, args []string) error {
			cli, err := dockerclient.NewClientWithOpts(dockerclient.FromEnv, dockerclient.WithAPIVersionNegotiation())
			if err != nil {
				return fmt.Errorf("init docker client: %w", err)
			}
			defer cli.Close()

			scenario := docker.NewDockerDomain(cli)
			diagnosis := engine.Run(cmd.Context(), scenario)

			switch strings.ToLower(strings.TrimSpace(*format)) {
			case "", "text":
				fmt.Print(output.RenderText(diagnosis))
				return nil
			case "json":
				return fmt.Errorf("json format is reserved but not implemented in this iteration")
			default:
				return fmt.Errorf("unsupported format: %s", *format)
			}
		},
	}
}
