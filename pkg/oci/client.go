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
)

type Client struct {
	profile  string
	region   string
	provider common.ConfigurationProvider
}

func NewClient(profile, region string) (*Client, error) {
	if profile == "" {
		profile = "DEFAULT"
	}

	configPath := filepath.Join(os.Getenv("HOME"), ".oci", "config")
	provider, err := common.ConfigurationProviderFromFileWithProfile(configPath, profile, "")
	if err != nil {
		return nil, fmt.Errorf("failed to load OCI config: %w", err)
	}

	// Region override is handled at the client level, not the provider
	_ = region // Store for later use if needed

	return &Client{
		profile:  profile,
		region:   region,
		provider: provider,
	}, nil
}

func (c *Client) CheckToken() (bool, time.Time, error) {
	ctx := context.Background()

	identityClient, err := identity.NewIdentityClientWithConfigurationProvider(c.provider)
	if err != nil {
		return false, time.Time{}, fmt.Errorf("failed to create identity client: %w", err)
	}

	req := identity.GetUserRequest{}
	userID, err := c.provider.UserOCID()
	if err != nil {
		return false, time.Time{}, fmt.Errorf("failed to get user OCID: %w", err)
	}
	req.UserId = &userID

	resp, err := identityClient.GetUser(ctx, req)
	if err != nil {
		return false, time.Time{}, fmt.Errorf("token validation failed: %w", err)
	}

	if resp.HTTPResponse() == nil {
		return false, time.Time{}, fmt.Errorf("invalid response")
	}

	// Get actual token expiration (primary: session token file, fallback: 1 hour default)
	expiresAt := c.getTokenExpiration()

	return true, expiresAt, nil
}

func (c *Client) RefreshToken() error {
	cmd := exec.Command("oci", "session", "refresh", "--profile", c.profile)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to refresh session: %w (output: %s)", err, string(output))
	}

	return nil
}

func (c *Client) DockerLogin(registry string) error {
	if registry == "" {
		region, err := c.provider.Region()
		if err != nil {
			return fmt.Errorf("failed to get region: %w", err)
		}
		registry = fmt.Sprintf("%s.ocir.io", region)
	}

	tenancy, err := c.provider.TenancyOCID()
	if err != nil {
		return fmt.Errorf("failed to get tenancy: %w", err)
	}

	namespace := extractNamespace(tenancy)

	tokenCmd := exec.Command("oci", "iam", "auth-token", "create",
		"--user-id", func() string { u, _ := c.provider.UserOCID(); return u }(),
		"--description", "oracletokend-docker",
		"--profile", c.profile)

	output, err := tokenCmd.CombinedOutput()
	if err != nil {
		cmd := exec.Command("oci", "session", "authenticate", "--profile", c.profile)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to authenticate: %w", err)
		}
	}

	username := fmt.Sprintf("%s/%s", namespace, func() string { u, _ := c.provider.UserOCID(); return u }())
	password := extractToken(string(output))

	loginCmd := exec.Command("docker", "login", registry, "-u", username, "--password-stdin")
	loginCmd.Stdin = strings.NewReader(password)
	if output, err := loginCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("docker login failed: %w (output: %s)", err, string(output))
	}

	return nil
}

func extractNamespace(tenancy string) string {
	parts := strings.Split(tenancy, ".")
	if len(parts) > 0 {
		return parts[0]
	}
	return tenancy
}

func extractToken(output string) string {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, "token") {
			parts := strings.Split(line, ":")
			if len(parts) > 1 {
				return strings.TrimSpace(parts[1])
			}
		}
	}
	return ""
}

// getTokenExpiration attempts to get the real token expiration time.
// Primary: Read session token file and parse JWT exp claim
// Fallback: Default to 1 hour (conservative estimate for session tokens)
func (c *Client) getTokenExpiration() time.Time {
	// Primary: Try to read and parse the session token file
	if exp, err := c.getExpirationFromSessionToken(); err == nil {
		return exp
	}

	// Fallback: Conservative default of 1 hour (OCI session tokens typically last 1 hour)
	return time.Now().Add(1 * time.Hour)
}

// getExpirationFromSessionToken reads the session token file and extracts the JWT exp claim
func (c *Client) getExpirationFromSessionToken() (time.Time, error) {
	// First, try to find security_token_file from OCI config
	tokenPath, err := c.getSecurityTokenPath()
	if err != nil {
		// Fallback to default session token location
		tokenPath = filepath.Join(os.Getenv("HOME"), ".oci", "sessions", c.profile, "token")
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
	return parseJWTExpiration(token)
}

// getSecurityTokenPath reads the OCI config file to find the security_token_file for a profile
func (c *Client) getSecurityTokenPath() (string, error) {
	configPath := filepath.Join(os.Getenv("HOME"), ".oci", "config")
	file, err := os.Open(configPath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	inProfile := false
	profileHeader := fmt.Sprintf("[%s]", c.profile)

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

	return "", fmt.Errorf("security_token_file not found for profile %s", c.profile)
}

// parseJWTExpiration extracts the exp claim from a JWT token without validating the signature
func parseJWTExpiration(token string) (time.Time, error) {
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
