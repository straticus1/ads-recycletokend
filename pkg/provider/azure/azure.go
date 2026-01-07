package azure

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"time"

	"github.com/yourusername/ads-recycletokend/pkg/provider"
)

type AzureProvider struct{}

func init() {
	provider.Register("azure", &AzureProvider{})
}

func (p *AzureProvider) Name() string {
	return "azure"
}

func (p *AzureProvider) ValidateConfig(config map[string]interface{}) error {
	return nil
}

func (p *AzureProvider) CheckToken(config map[string]interface{}) (*provider.TokenInfo, error) {
	subscription := getStringOrDefault(config, "subscription", "")

	args := []string{"account", "show", "--output", "json"}
	if subscription != "" {
		args = append(args, "--subscription", subscription)
	}

	cmd := exec.Command("az", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &provider.TokenInfo{
			Valid:     false,
			ExpiresAt: time.Now(),
		}, fmt.Errorf("failed to check Azure token: %w (output: %s)", err, string(output))
	}

	var account map[string]interface{}
	if err := json.Unmarshal(output, &account); err != nil {
		return nil, fmt.Errorf("failed to parse Azure account: %w", err)
	}

	tokenCmd := exec.Command("az", "account", "get-access-token", "--output", "json")
	tokenOutput, err := tokenCmd.CombinedOutput()
	if err != nil {
		return &provider.TokenInfo{
			Valid:     false,
			ExpiresAt: time.Now(),
		}, nil
	}

	var tokenInfo map[string]interface{}
	if err := json.Unmarshal(tokenOutput, &tokenInfo); err != nil {
		return nil, fmt.Errorf("failed to parse Azure token: %w", err)
	}

	expiresAtStr, _ := tokenInfo["expiresOn"].(string)
	expiresAt, err := time.Parse(time.RFC3339, expiresAtStr)
	if err != nil {
		expiresAt = time.Now().Add(1 * time.Hour)
	}

	return &provider.TokenInfo{
		Valid:     true,
		ExpiresAt: expiresAt,
		Metadata: map[string]interface{}{
			"subscription_id":   account["id"],
			"subscription_name": account["name"],
			"tenant_id":         account["tenantId"],
			"user":              account["user"],
		},
	}, nil
}

func (p *AzureProvider) RefreshToken(config map[string]interface{}) error {
	tenant := getStringOrDefault(config, "tenant", "")

	args := []string{"login"}
	if tenant != "" {
		args = append(args, "--tenant", tenant)
	}

	cmd := exec.Command("az", args...)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to refresh Azure token: %w", err)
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
