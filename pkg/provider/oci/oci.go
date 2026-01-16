package oci

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/oracle/oci-go-sdk/v65/common"
	"github.com/oracle/oci-go-sdk/v65/identity"
	"github.com/yourusername/ads-recycletokend/pkg/provider"
)

type OCIProvider struct{}

func init() {
	provider.Register("oci", &OCIProvider{})
}

func (p *OCIProvider) Name() string {
	return "oci"
}

func (p *OCIProvider) ValidateConfig(config map[string]interface{}) error {
	if _, ok := config["profile"]; !ok {
		config["profile"] = "DEFAULT"
	}
	return nil
}

func (p *OCIProvider) CheckToken(config map[string]interface{}) (*provider.TokenInfo, error) {
	profile := getStringOrDefault(config, "profile", "DEFAULT")
	region := getStringOrDefault(config, "region", "")

	configProvider, err := p.getConfigProvider(profile, region)
	if err != nil {
		return nil, fmt.Errorf("failed to load OCI config: %w", err)
	}

	ctx := context.Background()
	identityClient, err := identity.NewIdentityClientWithConfigurationProvider(configProvider)
	if err != nil {
		return nil, fmt.Errorf("failed to create identity client: %w", err)
	}

	userID, err := configProvider.UserOCID()
	if err != nil {
		return nil, fmt.Errorf("failed to get user OCID: %w", err)
	}

	req := identity.GetUserRequest{UserId: &userID}
	resp, err := identityClient.GetUser(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("token validation failed: %w", err)
	}

	if resp.HTTPResponse() == nil {
		return nil, fmt.Errorf("invalid response")
	}

	// Try to get actual token expiration (primary: session token file, fallback: JWT parsing)
	expiresAt := p.getTokenExpiration(profile)

	return &provider.TokenInfo{
		Valid:     true,
		ExpiresAt: expiresAt,
		Metadata: map[string]interface{}{
			"user_id": userID,
			"profile": profile,
			"region":  region,
		},
	}, nil
}

func (p *OCIProvider) RefreshToken(config map[string]interface{}) error {
	profile := getStringOrDefault(config, "profile", "DEFAULT")

	cmd := exec.Command("oci", "session", "refresh", "--profile", profile)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to refresh session: %w (output: %s)", err, string(output))
	}

	return nil
}

// Detect discovers OCI profiles from ~/.oci/config
func (p *OCIProvider) Detect() []provider.DetectedToken {
	configPath := filepath.Join(os.Getenv("HOME"), ".oci", "config")
	file, err := os.Open(configPath)
	if err != nil {
		return nil
	}
	defer file.Close()

	var detected []provider.DetectedToken
	scanner := bufio.NewScanner(file)
	var currentProfile string
	var currentRegion string

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Check for profile header
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			// Save previous profile if exists
			if currentProfile != "" {
				detected = append(detected, provider.DetectedToken{
					Name:     fmt.Sprintf("oci-%s", strings.ToLower(currentProfile)),
					Provider: "oci",
					Config: map[string]interface{}{
						"profile": currentProfile,
						"region":  currentRegion,
					},
				})
			}
			currentProfile = strings.TrimPrefix(strings.TrimSuffix(line, "]"), "[")
			currentRegion = ""
			continue
		}

		// Extract region if in a profile
		if currentProfile != "" && strings.HasPrefix(line, "region") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				currentRegion = strings.TrimSpace(parts[1])
			}
		}
	}

	// Don't forget the last profile
	if currentProfile != "" {
		detected = append(detected, provider.DetectedToken{
			Name:     fmt.Sprintf("oci-%s", strings.ToLower(currentProfile)),
			Provider: "oci",
			Config: map[string]interface{}{
				"profile": currentProfile,
				"region":  currentRegion,
			},
		})
	}

	return detected
}

func (p *OCIProvider) getConfigProvider(profile, region string) (common.ConfigurationProvider, error) {
	configPath := filepath.Join(os.Getenv("HOME"), ".oci", "config")
	baseProvider, err := common.ConfigurationProviderFromFileWithProfile(configPath, profile, "")
	if err != nil {
		return nil, err
	}

	return baseProvider, nil
}

func getStringOrDefault(config map[string]interface{}, key, defaultValue string) string {
	if val, ok := config[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return defaultValue
}

// getTokenExpiration attempts to get the real token expiration time.
// Primary: Read session token file and parse JWT exp claim
// Fallback: Default to 1 hour (conservative estimate for session tokens)
func (p *OCIProvider) getTokenExpiration(profile string) time.Time {
	// Primary: Try to read and parse the session token file
	if exp, err := p.getExpirationFromSessionToken(profile); err == nil {
		return exp
	}

	// Fallback: Conservative default of 1 hour (OCI session tokens typically last 1 hour)
	return time.Now().Add(1 * time.Hour)
}

// getExpirationFromSessionToken reads the session token file and extracts the JWT exp claim
func (p *OCIProvider) getExpirationFromSessionToken(profile string) (time.Time, error) {
	// First, try to find security_token_file from OCI config
	tokenPath, err := p.getSecurityTokenPath(profile)
	if err != nil {
		// Fallback to default session token location
		tokenPath = filepath.Join(os.Getenv("HOME"), ".oci", "sessions", profile, "token")
	}

	// Read the token file
	tokenData, err := os.ReadFile(tokenPath)
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to read token file: %w", err)
	}

	token := strings.TrimSpace(string(tokenData))
	if token == "" {
		return time.Time{}, fmt.Errorf("token file is empty")
	}

	// Parse JWT to extract expiration
	return p.parseJWTExpiration(token)
}

// getSecurityTokenPath reads the OCI config file to find the security_token_file for a profile
func (p *OCIProvider) getSecurityTokenPath(profile string) (string, error) {
	configPath := filepath.Join(os.Getenv("HOME"), ".oci", "config")
	file, err := os.Open(configPath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	inProfile := false
	profileHeader := fmt.Sprintf("[%s]", profile)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Check for profile header
		if strings.HasPrefix(line, "[") {
			inProfile = (line == profileHeader)
			continue
		}

		// Look for security_token_file in the target profile
		if inProfile && strings.HasPrefix(line, "security_token_file") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				return strings.TrimSpace(parts[1]), nil
			}
		}
	}

	return "", fmt.Errorf("security_token_file not found for profile %s", profile)
}

// parseJWTExpiration extracts the exp claim from a JWT token without validating the signature
// (signature validation is already done by the OCI API call)
func (p *OCIProvider) parseJWTExpiration(token string) (time.Time, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return time.Time{}, fmt.Errorf("invalid JWT format")
	}

	// Decode the payload (second part)
	payload := parts[1]
	// Add padding if needed for base64 decoding
	switch len(payload) % 4 {
	case 2:
		payload += "=="
	case 3:
		payload += "="
	}

	decoded, err := base64.URLEncoding.DecodeString(payload)
	if err != nil {
		// Try standard encoding as fallback
		decoded, err = base64.StdEncoding.DecodeString(payload)
		if err != nil {
			return time.Time{}, fmt.Errorf("failed to decode JWT payload: %w", err)
		}
	}

	var claims map[string]interface{}
	if err := json.Unmarshal(decoded, &claims); err != nil {
		return time.Time{}, fmt.Errorf("failed to parse JWT claims: %w", err)
	}

	exp, ok := claims["exp"]
	if !ok {
		return time.Time{}, fmt.Errorf("exp claim not found in JWT")
	}

	// exp is typically a Unix timestamp (float64 when unmarshaled from JSON)
	var expTime time.Time
	switch v := exp.(type) {
	case float64:
		expTime = time.Unix(int64(v), 0)
	case int64:
		expTime = time.Unix(v, 0)
	case json.Number:
		n, err := v.Int64()
		if err != nil {
			return time.Time{}, fmt.Errorf("invalid exp claim format: %w", err)
		}
		expTime = time.Unix(n, 0)
	default:
		return time.Time{}, fmt.Errorf("unexpected exp claim type: %T", exp)
	}

	return expTime, nil
}
