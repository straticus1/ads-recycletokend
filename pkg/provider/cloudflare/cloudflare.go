package cloudflare

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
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
	// Support both API tokens and OAuth tokens (from Wrangler)
	if _, hasAPIToken := config["api_token"]; hasAPIToken {
		return nil
	}
	if _, hasOAuthToken := config["oauth_token"]; hasOAuthToken {
		return nil
	}
	if token := os.Getenv("CLOUDFLARE_API_TOKEN"); token != "" {
		return nil
	}
	return fmt.Errorf("api_token, oauth_token, or CLOUDFLARE_API_TOKEN required")
}

func (p *CloudflareProvider) CheckToken(config map[string]interface{}) (*provider.TokenInfo, error) {
	// Check for OAuth token first (from Wrangler)
	if oauthToken := getStringOrDefault(config, "oauth_token", ""); oauthToken != "" {
		return p.checkOAuthToken(config, oauthToken)
	}

	// Fall back to API token
	apiToken := getStringOrDefault(config, "api_token", os.Getenv("CLOUDFLARE_API_TOKEN"))
	if apiToken == "" {
		return nil, fmt.Errorf("api_token or oauth_token is required")
	}

	return p.checkAPIToken(apiToken)
}

func (p *CloudflareProvider) checkOAuthToken(config map[string]interface{}, oauthToken string) (*provider.TokenInfo, error) {
	// For OAuth tokens, we verify by making a simple API call
	req, err := http.NewRequest("GET", "https://api.cloudflare.com/client/v4/user", nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+oauthToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return &provider.TokenInfo{
			Valid:     false,
			ExpiresAt: time.Now(),
		}, fmt.Errorf("failed to verify Cloudflare OAuth token: %w", err)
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

	// Parse expiration time from config (set during detection from Wrangler)
	expiresAt := time.Now().Add(24 * time.Hour) // Default 24h
	if expiresAtStr := getStringOrDefault(config, "expiration_time", ""); expiresAtStr != "" {
		if t, err := time.Parse(time.RFC3339, expiresAtStr); err == nil {
			expiresAt = t
		}
	}

	userData, _ := result["result"].(map[string]interface{})
	email, _ := userData["email"].(string)

	return &provider.TokenInfo{
		Valid:     true,
		ExpiresAt: expiresAt,
		Metadata: map[string]interface{}{
			"type":   "oauth",
			"email":  email,
			"source": getStringOrDefault(config, "source", "unknown"),
		},
	}, nil
}

func (p *CloudflareProvider) checkAPIToken(apiToken string) (*provider.TokenInfo, error) {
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
			"type":   "api_token",
			"status": status,
			"id":     resultData["id"],
			"name":   resultData["name"],
		},
	}, nil
}

func (p *CloudflareProvider) RefreshToken(config map[string]interface{}) error {
	source := getStringOrDefault(config, "source", "")

	// For Wrangler OAuth tokens, we can try to use wrangler to refresh
	if source == "wrangler" {
		// Wrangler handles token refresh automatically when you run commands
		// We'll just validate that the token is still valid
		return fmt.Errorf("wrangler OAuth tokens are managed by wrangler; run 'wrangler login' to refresh")
	}

	return fmt.Errorf("Cloudflare API tokens cannot be automatically refreshed; please generate a new token manually")
}

// Detect discovers Cloudflare/Wrangler tokens from environment and config files
func (p *CloudflareProvider) Detect() []provider.DetectedToken {
	var detected []provider.DetectedToken

	// Check CLOUDFLARE_API_TOKEN environment variable
	if token := os.Getenv("CLOUDFLARE_API_TOKEN"); token != "" {
		detected = append(detected, provider.DetectedToken{
			Name:     "cloudflare-env",
			Provider: "cloudflare",
			Config: map[string]interface{}{
				"api_token": token,
				"source":    "environment",
			},
		})
	}

	// Check Wrangler config at ~/.wrangler/config/default.toml
	wranglerConfig := filepath.Join(os.Getenv("HOME"), ".wrangler", "config", "default.toml")
	if token, expiry := p.parseWranglerConfig(wranglerConfig); token != "" {
		detected = append(detected, provider.DetectedToken{
			Name:     "cloudflare-wrangler",
			Provider: "cloudflare",
			Config: map[string]interface{}{
				"oauth_token":     token,
				"expiration_time": expiry,
				"source":          "wrangler",
			},
		})
	}

	return detected
}

// parseWranglerConfig reads the Wrangler TOML config and extracts oauth_token
func (p *CloudflareProvider) parseWranglerConfig(path string) (string, string) {
	file, err := os.Open(path)
	if err != nil {
		return "", ""
	}
	defer file.Close()

	var oauthToken, expirationTime string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if strings.HasPrefix(line, "oauth_token") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				oauthToken = strings.Trim(strings.TrimSpace(parts[1]), "\"")
			}
		}
		if strings.HasPrefix(line, "expiration_time") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				expirationTime = strings.Trim(strings.TrimSpace(parts[1]), "\"")
			}
		}
	}

	return oauthToken, expirationTime
}

func getStringOrDefault(config map[string]interface{}, key, defaultValue string) string {
	if val, ok := config[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return defaultValue
}
