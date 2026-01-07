package oci

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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

	expiresAt := time.Now().Add(24 * time.Hour)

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
