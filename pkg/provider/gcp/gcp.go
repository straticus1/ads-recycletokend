package gcp

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/yourusername/ads-recycletokend/pkg/provider"
)

type GCPProvider struct{}

func init() {
	provider.Register("gcp", &GCPProvider{})
}

func (p *GCPProvider) Name() string {
	return "gcp"
}

func (p *GCPProvider) ValidateConfig(config map[string]interface{}) error {
	return nil
}

func (p *GCPProvider) CheckToken(config map[string]interface{}) (*provider.TokenInfo, error) {
	project := getStringOrDefault(config, "project", "")

	args := []string{"auth", "print-access-token"}
	if project != "" {
		args = append(args, "--project", project)
	}

	cmd := exec.Command("gcloud", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &provider.TokenInfo{
			Valid:     false,
			ExpiresAt: time.Now(),
		}, fmt.Errorf("failed to check GCP token: %w (output: %s)", err, string(output))
	}

	token := strings.TrimSpace(string(output))
	if token == "" {
		return &provider.TokenInfo{
			Valid:     false,
			ExpiresAt: time.Now(),
		}, nil
	}

	accountCmd := exec.Command("gcloud", "config", "get-value", "account")
	accountOutput, _ := accountCmd.CombinedOutput()
	account := strings.TrimSpace(string(accountOutput))

	expiresAt := time.Now().Add(1 * time.Hour)

	return &provider.TokenInfo{
		Valid:     true,
		ExpiresAt: expiresAt,
		Metadata: map[string]interface{}{
			"account": account,
			"project": project,
		},
	}, nil
}

func (p *GCPProvider) RefreshToken(config map[string]interface{}) error {
	account := getStringOrDefault(config, "account", "")

	args := []string{"auth", "login"}
	if account != "" {
		args = append(args, account)
	}

	cmd := exec.Command("gcloud", args...)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to refresh GCP token: %w", err)
	}

	return nil
}

// Detect discovers GCP credentials from ~/.config/gcloud/ directory
func (p *GCPProvider) Detect() []provider.DetectedToken {
	var detected []provider.DetectedToken

	// Get gcloud config directory (defaults to ~/.config/gcloud)
	configDir := os.Getenv("CLOUDSDK_CONFIG")
	if configDir == "" {
		configDir = filepath.Join(os.Getenv("HOME"), ".config", "gcloud")
	}

	// Check for application_default_credentials.json (ADC)
	adcPath := filepath.Join(configDir, "application_default_credentials.json")
	if _, err := os.Stat(adcPath); err == nil {
		detected = append(detected, provider.DetectedToken{
			Name:     "gcp-adc",
			Provider: "gcp",
			Config: map[string]interface{}{
				"source": "application_default_credentials",
			},
		})
	}

	// Check for configurations in configurations/ directory
	configsDir := filepath.Join(configDir, "configurations")
	entries, err := os.ReadDir(configsDir)
	if err == nil {
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasPrefix(entry.Name(), "config_") {
				configName := strings.TrimPrefix(entry.Name(), "config_")
				config := p.parseGcloudConfig(filepath.Join(configsDir, entry.Name()))

				detected = append(detected, provider.DetectedToken{
					Name:     fmt.Sprintf("gcp-%s", configName),
					Provider: "gcp",
					Config: map[string]interface{}{
						"configuration": configName,
						"project":       config["project"],
						"account":       config["account"],
					},
				})
			}
		}
	}

	return detected
}

// parseGcloudConfig parses a gcloud configuration file
func (p *GCPProvider) parseGcloudConfig(path string) map[string]string {
	result := make(map[string]string)

	data, err := os.ReadFile(path)
	if err != nil {
		return result
	}

	// Simple INI-style parsing
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "project") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				result["project"] = strings.TrimSpace(parts[1])
			}
		}
		if strings.HasPrefix(line, "account") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				result["account"] = strings.TrimSpace(parts[1])
			}
		}
	}

	return result
}

// Alternative detection using credentials.db (SQLite) - requires database/sql
// For simplicity, we also try to parse any JSON credentials files
func (p *GCPProvider) detectFromCredentialsDB(configDir string) []provider.DetectedToken {
	var detected []provider.DetectedToken

	// Check if credentials.db exists (we won't parse SQLite, but note its presence)
	credDBPath := filepath.Join(configDir, "credentials.db")
	if _, err := os.Stat(credDBPath); err == nil {
		// credentials.db exists - the user has authenticated accounts
		// We can try to get account list via gcloud command if available
		cmd := exec.Command("gcloud", "auth", "list", "--format=json")
		output, err := cmd.Output()
		if err == nil {
			var accounts []struct {
				Account string `json:"account"`
				Status  string `json:"status"`
			}
			if json.Unmarshal(output, &accounts) == nil {
				for _, acc := range accounts {
					if acc.Status == "ACTIVE" {
						detected = append(detected, provider.DetectedToken{
							Name:     fmt.Sprintf("gcp-%s", strings.ReplaceAll(acc.Account, "@", "-at-")),
							Provider: "gcp",
							Config: map[string]interface{}{
								"account": acc.Account,
							},
						})
					}
				}
			}
		}
	}

	return detected
}

func getStringOrDefault(config map[string]interface{}, key, defaultValue string) string {
	if val, ok := config[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return defaultValue
}
