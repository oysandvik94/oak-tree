package cmd

import (
	"encoding/json"
	"os/signal"
	"syscall"
	"time"

	"github.com/oysandvik94/oak-tree/internal/oaktree"
	"github.com/spf13/cobra"
)

func newSnapshotCommand() *cobra.Command {
	options := oaktree.DashboardSnapshotOptions{}
	command := &cobra.Command{
		Use:   "snapshot",
		Short: "Export the real kanban dashboard as a frozen, read-only PNG",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			paths, err := oaktree.DefaultPaths("")
			if err != nil {
				return err
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), syscall.SIGTERM, syscall.SIGINT)
			defer stop()
			result, err := oaktree.CaptureDashboardSnapshot(ctx, paths.StateDir, options)
			if err != nil {
				return err
			}
			return json.NewEncoder(cmd.OutOrStdout()).Encode(result)
		},
	}
	command.Flags().StringVar(&options.Output, "output", "", "PNG output path (parent directory must exist)")
	command.Flags().IntVar(&options.Width, "width", 1440, "image width in pixels (320–4096)")
	command.Flags().IntVar(&options.Height, "height", 1100, "image height in pixels (320–4096)")
	command.Flags().DurationVar(&options.Timeout, "timeout", 45*time.Second, "capture deadline (at most 2m)")
	command.Flags().StringVar(&options.SessionID, "session", "", "selected session ID for the native PR inspector (defaults to dashboard startup selection)")
	_ = command.MarkFlagRequired("output")
	return command
}
