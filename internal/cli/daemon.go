package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yourusername/ads-recycletokend/internal/config"
	"github.com/yourusername/ads-recycletokend/internal/daemon"
	"github.com/yourusername/ads-recycletokend/pkg/provider"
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

var (
	daemonAutoDetect bool
)

var daemonStartCmd = &cobra.Command{
	Use:     "start",
	Aliases: []string{"run"},
	Short:   "Start the daemon",
	RunE: func(cmd *cobra.Command, args []string) error {
		if daemon.IsRunning(cfg.PIDFile) {
			return fmt.Errorf("daemon is already running")
		}

		// Auto-detect tokens if none configured or if --auto-detect flag is set
		if len(cfg.Tokens) == 0 || daemonAutoDetect {
			fmt.Println("Auto-detecting cloud credentials...")
			detected := provider.DetectAll()
			if len(detected) > 0 {
				// Create a map of existing token names for deduplication
				existing := make(map[string]bool)
				for _, t := range cfg.Tokens {
					existing[t.Name] = true
				}

				added := 0
				for _, dt := range detected {
					if existing[dt.Name] {
						continue
					}
					cfg.Tokens = append(cfg.Tokens, config.TokenConfig{
						Name:     dt.Name,
						Provider: dt.Provider,
						Config:   dt.Config,
						Enabled:  true,
					})
					existing[dt.Name] = true
					added++
					fmt.Printf("  Detected: [%s] %s\n", dt.Provider, dt.Name)
				}

				if added > 0 {
					// Save the updated config
					configPath := config.GetConfigPath()
					if err := cfg.Save(configPath); err != nil {
						fmt.Printf("Warning: failed to save detected tokens: %v\n", err)
					} else {
						fmt.Printf("  Saved %d new token(s) to config\n", added)
					}
				}
			} else {
				fmt.Println("  No cloud credentials detected")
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
	daemonStartCmd.Flags().BoolVar(&daemonAutoDetect, "auto-detect", false, "Auto-detect and add new cloud credentials")

	daemonCmd.AddCommand(daemonStartCmd)
	daemonCmd.AddCommand(daemonStopCmd)
	daemonCmd.AddCommand(daemonStatusCmd)
	daemonCmd.AddCommand(daemonRestartCmd)
}
