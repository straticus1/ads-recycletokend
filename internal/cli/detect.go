package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yourusername/ads-recycletokend/internal/config"
	"github.com/yourusername/ads-recycletokend/pkg/provider"
)

var (
	detectSave   bool
	detectDryRun bool
)

var detectCmd = &cobra.Command{
	Use:   "detect",
	Short: "Auto-detect cloud credentials and tokens",
	Long: `Automatically detect configured cloud credentials from:
  - OCI: ~/.oci/config profiles
  - AWS: ~/.aws/config and ~/.aws/credentials profiles
  - GCP: ~/.config/gcloud configurations and ADC
  - Azure: ~/.azure/azureProfile.json subscriptions
  - Cloudflare: CLOUDFLARE_API_TOKEN env var and ~/.wrangler/config/default.toml
  - Docker: ~/.docker/config.json registries`,
	RunE: func(cmd *cobra.Command, args []string) error {
		detected := provider.DetectAll()

		if len(detected) == 0 {
			fmt.Println("No cloud credentials detected.")
			return nil
		}

		fmt.Printf("Detected %d token(s):\n\n", len(detected))

		for _, token := range detected {
			fmt.Printf("  [%s] %s\n", token.Provider, token.Name)
			for k, v := range token.Config {
				if v != nil && v != "" {
					fmt.Printf("    %s: %v\n", k, v)
				}
			}
			fmt.Println()
		}

		if detectDryRun {
			fmt.Println("Dry run mode - no changes made.")
			return nil
		}

		if detectSave {
			return saveDetectedTokens(detected)
		}

		fmt.Println("Run with --save to add these tokens to your configuration.")
		fmt.Println("Run with --dry-run to preview without saving.")

		return nil
	},
}

func saveDetectedTokens(detected []provider.DetectedToken) error {
	configPath := config.GetConfigPath()
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Create a map of existing token names for deduplication
	existing := make(map[string]bool)
	for _, t := range cfg.Tokens {
		existing[t.Name] = true
	}

	added := 0
	for _, dt := range detected {
		if existing[dt.Name] {
			fmt.Printf("  Skipping %s (already exists)\n", dt.Name)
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
		fmt.Printf("  Added %s\n", dt.Name)
	}

	if added == 0 {
		fmt.Println("No new tokens to add.")
		return nil
	}

	if err := cfg.Save(configPath); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Printf("\nSaved %d new token(s) to %s\n", added, configPath)
	fmt.Println("\nRestart the daemon to start monitoring these tokens:")
	fmt.Println("  ads-recycletokend daemon restart")

	return nil
}

func init() {
	detectCmd.Flags().BoolVar(&detectSave, "save", false, "Save detected tokens to configuration")
	detectCmd.Flags().BoolVar(&detectDryRun, "dry-run", false, "Show what would be detected without saving")
}
