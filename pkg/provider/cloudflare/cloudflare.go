package cloudflare

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/yourusername/ads-recycletokend/pkg/provider"
)

type CloudflareProvider struct{}

func init() {
	provider.Register("cloudflare", &CloudflareProvider{})
}

func (p *CloudflareProvider) Name() string {
	return "cloudflare"
}

func (p *CloudflareProvider) ValidateConfig(config map[string]interface{}) error {
	if _, ok := config["api_token"]; !ok {
		if token := os.Getenv("CLOUDFLARE_API_TOKEN"); token == "" {
			return fmt.Errorf("api_token or CLOUDFLARE_API_TOKEN required")
		}
	}
	return nil
}

func (p *CloudflareProvider) CheckToken(config map[string]interface{}) (*provider.TokenInfo, error) {
	apiToken := getStringOrDefault(config, "api_token", os.Getenv("CLOUDFLARE_API_TOKEN"))
	if apiToken == "" {
		return nil, fmt.Errorf("api_token is required")
	}

	req, err := http.NewRequest("GET", "https://api.cloudflare.com/client/v4/user/tokens/verify", nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+apiToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return &provider.TokenInfo{
			Valid:     false,
			ExpiresAt: time.Now(),
		}, fmt.Errorf("failed to verify Cloudflare token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	success, _ := result["success"].(bool)
	if !success {
		return &provider.TokenInfo{
			Valid:     false,
			ExpiresAt: time.Now(),
		}, nil
	}

	resultData, _ := result["result"].(map[string]interface{})
	status, _ := resultData["status"].(string)

	expiresAt := time.Now().Add(365 * 24 * time.Hour)
	if expiresAtStr, ok := resultData["expires_on"].(string); ok && expiresAtStr != "" {
		if t, err := time.Parse(time.RFC3339, expiresAtStr); err == nil {
			expiresAt = t
		}
	}

	return &provider.TokenInfo{
		Valid:     status == "active",
		ExpiresAt: expiresAt,
		Metadata: map[string]interface{}{
			"status":  status,
			"id":      resultData["id"],
			"name":    resultData["name"],
		},
	}, nil
}

func (p *CloudflareProvider) RefreshToken(config map[string]interface{}) error {
	return fmt.Errorf("Cloudflare API tokens cannot be automatically refreshed; please generate a new token manually")
}

func getStringOrDefault(config map[string]interface{}, key, defaultValue string) string {
	if val, ok := config[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return defaultValue
}
