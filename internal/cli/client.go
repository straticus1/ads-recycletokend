package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/spf13/cobra"
)

var clientCmd = &cobra.Command{
	Use:   "client",
	Short: "Client commands to interact with the daemon",
	Long:  `Send commands to the running ADS RecycleTokenD daemon via HTTP API.`,
}

var clientListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List all monitored tokens",
	RunE: func(cmd *cobra.Command, args []string) error {
		url := fmt.Sprintf("http://%s:%d/list", cfg.HTTPHost, cfg.HTTPPort)
		resp, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("failed to connect to daemon: %w", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		var result map[string]interface{}
		if err := json.Unmarshal(body, &result); err != nil {
			return err
		}

		prettyJSON, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(prettyJSON))

		return nil
	},
}

var clientStatusCmd = &cobra.Command{
	Use:   "status <token-name>",
	Short: "Get status of a specific token",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		tokenName := args[0]
		url := fmt.Sprintf("http://%s:%d/status?name=%s", cfg.HTTPHost, cfg.HTTPPort, tokenName)

		resp, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("failed to connect to daemon: %w", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("error: %s", string(body))
		}

		var result map[string]interface{}
		if err := json.Unmarshal(body, &result); err != nil {
			return err
		}

		prettyJSON, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(prettyJSON))

		return nil
	},
}

var clientRefreshCmd = &cobra.Command{
	Use:   "refresh <token-name>",
	Short: "Force refresh a specific token",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		tokenName := args[0]
		url := fmt.Sprintf("http://%s:%d/refresh?name=%s", cfg.HTTPHost, cfg.HTTPPort, tokenName)

		resp, err := http.Post(url, "application/json", nil)
		if err != nil {
			return fmt.Errorf("failed to connect to daemon: %w", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("error: %s", string(body))
		}

		fmt.Printf("Token %s refresh initiated\n", tokenName)
		return nil
	},
}

var clientHealthCmd = &cobra.Command{
	Use:   "health",
	Short: "Check daemon health",
	RunE: func(cmd *cobra.Command, args []string) error {
		url := fmt.Sprintf("http://%s:%d/health", cfg.HTTPHost, cfg.HTTPPort)
		resp, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("daemon is not responding: %w", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		fmt.Println(string(body))
		return nil
	},
}

func init() {
	clientCmd.AddCommand(clientListCmd)
	clientCmd.AddCommand(clientStatusCmd)
	clientCmd.AddCommand(clientRefreshCmd)
	clientCmd.AddCommand(clientHealthCmd)
}
