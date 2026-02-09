package cli

import "github.com/spf13/cobra"

func Execute() error {
	return newRootCommand().Execute()
}

func newRootCommand() *cobra.Command {
	var format string

	cmd := &cobra.Command{
		Use:   "opsagent",
		Short: "A scenario-first diagnosis agent for containerized workloads",
	}

	cmd.PersistentFlags().StringVar(&format, "format", "text", "output format (text/json)")
	cmd.AddCommand(newDiagnoseCommand(&format))

	return cmd
}
