package oci

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/oracle/oci-go-sdk/v65/common"
	"github.com/oracle/oci-go-sdk/v65/common/auth"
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

	if region != "" {
		provider = common.NewRawConfigurationProvider(
			func() (string, error) { return provider.TenancyOCID() },
			func() (string, error) { return provider.UserOCID() },
			func() (string, error) { return region, nil },
			func() (string, error) { return provider.KeyFingerprint() },
			func() (*string, error) { k, _ := provider.PrivateRSAKey(); return &k, nil },
			func() (*string, error) { p, _ := provider.KeyID(); return &p, nil },
		)
	}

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

	expiresAt := time.Now().Add(24 * time.Hour)

	if authHeader := resp.HTTPResponse().Header.Get("opc-request-id"); authHeader != "" {
		return true, expiresAt, nil
	}

	return true, expiresAt, nil
}

func (c *Client) RefreshToken() error {
	sessionProvider := auth.NewResourcePrincipalAuthenticationProvider()

	_, err := sessionProvider.KeyID()
	if err == nil {
		c.provider = sessionProvider
		return nil
	}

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
