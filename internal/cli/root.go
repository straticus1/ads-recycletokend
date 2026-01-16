package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yourusername/ads-recycletokend/internal/config"
)

var (
	cfgFile string
	cfg     *config.Config
)

var rootCmd = &cobra.Command{
	Use:   "ads-recycletokend",
	Short: "ADS RecycleTokenD - Automatic cloud token refresh",
	Long: `ADS RecycleTokenD monitors and automatically refreshes cloud authentication
tokens and credentials across multiple providers before they expire.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if cfgFile == "" {
			cfgFile = config.GetConfigPath()
		}

		var err error
		cfg, err = config.Load(cfgFile)
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		return nil
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "", "config file (default: ~/.ads-recycletokend/config.json)")
	rootCmd.AddCommand(daemonCmd)
	rootCmd.AddCommand(clientCmd)
	rootCmd.AddCommand(setupCmd)
	rootCmd.AddCommand(detectCmd)
}
