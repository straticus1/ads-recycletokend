package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/yourusername/ads-recycletokend/internal/config"
)

var setupCmd = &cobra.Command{
	Use:   "setup",
	Short: "Interactive setup wizard",
	Long:  `Run an interactive setup wizard to configure ADS RecycleTokenD.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("ADS RecycleTokenD Setup Wizard")
		fmt.Println("================================\n")

		reader := bufio.NewReader(os.Stdin)

		cfg := config.DefaultConfig()

		fmt.Print("HTTP Port [8765]: ")
		port, _ := reader.ReadString('\n')
		port = strings.TrimSpace(port)
		if port != "" {
			fmt.Sscanf(port, "%d", &cfg.HTTPPort)
		}

		fmt.Print("\nAdd a token configuration? (y/n) [y]: ")
		addToken, _ := reader.ReadString('\n')
		addToken = strings.TrimSpace(addToken)

		if addToken == "" || strings.ToLower(addToken) == "y" {
			for {
				token := config.TokenConfig{
					Enabled: true,
					Config:  make(map[string]interface{}),
				}

				fmt.Print("\nToken name: ")
				token.Name, _ = reader.ReadString('\n')
				token.Name = strings.TrimSpace(token.Name)

				fmt.Print("Provider (oci/docker/aws/gcp/azure/cloudflare) [oci]: ")
				token.Provider, _ = reader.ReadString('\n')
				token.Provider = strings.TrimSpace(token.Provider)
				if token.Provider == "" {
					token.Provider = "oci"
				}

				switch token.Provider {
				case "oci":
					fmt.Print("OCI Profile [DEFAULT]: ")
					profile, _ := reader.ReadString('\n')
					profile = strings.TrimSpace(profile)
					if profile == "" {
						profile = "DEFAULT"
					}
					token.Config["profile"] = profile

					fmt.Print("OCI Region (optional): ")
					region, _ := reader.ReadString('\n')
					region = strings.TrimSpace(region)
					if region != "" {
						token.Config["region"] = region
					}

				case "docker":
					fmt.Print("Registry (e.g., us-ashburn-1.ocir.io): ")
					registry, _ := reader.ReadString('\n')
					token.Config["registry"] = strings.TrimSpace(registry)

					fmt.Print("OCI Profile [DEFAULT]: ")
					profile, _ := reader.ReadString('\n')
					profile = strings.TrimSpace(profile)
					if profile == "" {
						profile = "DEFAULT"
					}
					token.Config["profile"] = profile

				case "aws":
					fmt.Print("AWS Profile [default]: ")
					profile, _ := reader.ReadString('\n')
					profile = strings.TrimSpace(profile)
					if profile == "" {
						profile = "default"
					}
					token.Config["profile"] = profile

					fmt.Print("AWS Region [us-east-1]: ")
					region, _ := reader.ReadString('\n')
					region = strings.TrimSpace(region)
					if region == "" {
						region = "us-east-1"
					}
					token.Config["region"] = region

				case "gcp":
					fmt.Print("GCP Project (optional): ")
					project, _ := reader.ReadString('\n')
					project = strings.TrimSpace(project)
					if project != "" {
						token.Config["project"] = project
					}

				case "azure":
					fmt.Print("Azure Subscription (optional): ")
					subscription, _ := reader.ReadString('\n')
					subscription = strings.TrimSpace(subscription)
					if subscription != "" {
						token.Config["subscription"] = subscription
					}

				case "cloudflare":
					fmt.Print("Cloudflare API Token: ")
					apiToken, _ := reader.ReadString('\n')
					token.Config["api_token"] = strings.TrimSpace(apiToken)
				}

				cfg.Tokens = append(cfg.Tokens, token)

				fmt.Print("\nAdd another token? (y/n) [n]: ")
				another, _ := reader.ReadString('\n')
				another = strings.TrimSpace(another)
				if strings.ToLower(another) != "y" {
					break
				}
			}
		}

		configPath := config.GetConfigPath()
		fmt.Printf("\nSaving configuration to: %s\n", configPath)

		if err := cfg.Save(configPath); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}

		fmt.Println("\nSetup complete!")
		fmt.Println("\nYou can now start the daemon with:")
		fmt.Println("  ads-recycletokend daemon start -d")
		fmt.Println("\nOr run in foreground:")
		fmt.Println("  ads-recycletokend daemon start -f")

		return nil
	},
}
