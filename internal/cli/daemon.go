package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yourusername/ads-recycletokend/internal/daemon"
)

var (
	daemonBackground bool
	daemonForeground bool
)

var daemonCmd = &cobra.Command{
	Use:   "daemon",
	Short: "Manage the ADS RecycleTokenD daemon",
	Long:  `Start, stop, or check the status of the ADS RecycleTokenD daemon process.`,
}

var daemonStartCmd = &cobra.Command{
	Use:     "start",
	Aliases: []string{"run"},
	Short:   "Start the daemon",
	RunE: func(cmd *cobra.Command, args []string) error {
		if daemon.IsRunning(cfg.PIDFile) {
			return fmt.Errorf("daemon is already running")
		}

		d, err := daemon.New(cfg)
		if err != nil {
			return fmt.Errorf("failed to create daemon: %w", err)
		}

		background := daemonBackground || !daemonForeground

		fmt.Printf("Starting ADS RecycleTokenD daemon (background=%v)...\n", background)
		return d.Start(background)
	},
}

var daemonStopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the daemon",
	RunE: func(cmd *cobra.Command, args []string) error {
		if !daemon.IsRunning(cfg.PIDFile) {
			return fmt.Errorf("daemon is not running")
		}

		fmt.Println("Stopping ADS RecycleTokenD daemon...")
		return daemon.StopDaemon(cfg.PIDFile)
	},
}

var daemonStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check daemon status",
	RunE: func(cmd *cobra.Command, args []string) error {
		if daemon.IsRunning(cfg.PIDFile) {
			pid, _ := daemon.GetPID(cfg.PIDFile)
			fmt.Printf("ADS RecycleTokenD is running (PID: %d)\n", pid)
			return nil
		}

		fmt.Println("ADS RecycleTokenD is not running")
		return nil
	},
}

var daemonRestartCmd = &cobra.Command{
	Use:   "restart",
	Short: "Restart the daemon",
	RunE: func(cmd *cobra.Command, args []string) error {
		if daemon.IsRunning(cfg.PIDFile) {
			fmt.Println("Stopping ADS RecycleTokenD daemon...")
			if err := daemon.StopDaemon(cfg.PIDFile); err != nil {
				return err
			}
		}

		d, err := daemon.New(cfg)
		if err != nil {
			return fmt.Errorf("failed to create daemon: %w", err)
		}

		background := daemonBackground || !daemonForeground
		fmt.Printf("Starting ADS RecycleTokenD daemon (background=%v)...\n", background)
		return d.Start(background)
	},
}

func init() {
	daemonStartCmd.Flags().BoolVarP(&daemonBackground, "daemon", "d", false, "Run in background (daemon mode)")
	daemonStartCmd.Flags().BoolVarP(&daemonForeground, "foreground", "f", false, "Run in foreground")

	daemonCmd.AddCommand(daemonStartCmd)
	daemonCmd.AddCommand(daemonStopCmd)
	daemonCmd.AddCommand(daemonStatusCmd)
	daemonCmd.AddCommand(daemonRestartCmd)
}
