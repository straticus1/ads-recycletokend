package aws

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"time"

	"github.com/yourusername/ads-recycletokend/pkg/provider"
)

type AWSProvider struct{}

func init() {
	provider.Register("aws", &AWSProvider{})
}

func (p *AWSProvider) Name() string {
	return "aws"
}

func (p *AWSProvider) ValidateConfig(config map[string]interface{}) error {
	if _, ok := config["profile"]; !ok {
		config["profile"] = "default"
	}
	return nil
}

func (p *AWSProvider) CheckToken(config map[string]interface{}) (*provider.TokenInfo, error) {
	profile := getStringOrDefault(config, "profile", "default")
	region := getStringOrDefault(config, "region", "us-east-1")

	cmd := exec.Command("aws", "sts", "get-caller-identity",
		"--profile", profile,
		"--region", region,
		"--output", "json")

	output, err := cmd.CombinedOutput()
	if err != nil {
		return &provider.TokenInfo{
			Valid:     false,
			ExpiresAt: time.Now(),
		}, fmt.Errorf("failed to check AWS credentials: %w", err)
	}

	var identity map[string]interface{}
	if err := json.Unmarshal(output, &identity); err != nil {
		return nil, fmt.Errorf("failed to parse AWS identity: %w", err)
	}

	expiresAt := time.Now().Add(12 * time.Hour)

	return &provider.TokenInfo{
		Valid:     true,
		ExpiresAt: expiresAt,
		Metadata: map[string]interface{}{
			"account":  identity["Account"],
			"user_id":  identity["UserId"],
			"arn":      identity["Arn"],
			"profile":  profile,
			"region":   region,
		},
	}, nil
}

func (p *AWSProvider) RefreshToken(config map[string]interface{}) error {
	profile := getStringOrDefault(config, "profile", "default")

	cmd := exec.Command("aws", "sso", "login", "--profile", profile)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to refresh AWS SSO token: %w", err)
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
