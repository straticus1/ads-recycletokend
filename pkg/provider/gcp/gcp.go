package gcp

import (
	"fmt"
	"os/exec"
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

func getStringOrDefault(config map[string]interface{}, key, defaultValue string) string {
	if val, ok := config[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return defaultValue
}
