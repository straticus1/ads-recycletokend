package docker

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/oracle/oci-go-sdk/v65/common"
	"github.com/yourusername/ads-recycletokend/pkg/provider"
)

type DockerProvider struct{}

func init() {
	provider.Register("docker", &DockerProvider{})
}

func (p *DockerProvider) Name() string {
	return "docker"
}

func (p *DockerProvider) ValidateConfig(config map[string]interface{}) error {
	if _, ok := config["registry"]; !ok {
		return fmt.Errorf("registry is required for docker provider")
	}
	if _, ok := config["profile"]; !ok {
		config["profile"] = "DEFAULT"
	}
	return nil
}

func (p *DockerProvider) CheckToken(config map[string]interface{}) (*provider.TokenInfo, error) {
	registry := getStringOrDefault(config, "registry", "")
	if registry == "" {
		return nil, fmt.Errorf("registry is required")
	}

	cmd := exec.Command("docker", "info")
	if err := cmd.Run(); err != nil {
		return &provider.TokenInfo{
			Valid:     false,
			ExpiresAt: time.Now(),
		}, nil
	}

	return &provider.TokenInfo{
		Valid:     true,
		ExpiresAt: time.Now().Add(12 * time.Hour),
		Metadata: map[string]interface{}{
			"registry": registry,
		},
	}, nil
}

func (p *DockerProvider) RefreshToken(config map[string]interface{}) error {
	profile := getStringOrDefault(config, "profile", "DEFAULT")
	region := getStringOrDefault(config, "region", "")
	registry := getStringOrDefault(config, "registry", "")

	if registry == "" {
		return fmt.Errorf("registry is required")
	}

	configPath := filepath.Join(os.Getenv("HOME"), ".oci", "config")
	configProvider, err := common.ConfigurationProviderFromFileWithProfile(configPath, profile, "")
	if err != nil {
		return fmt.Errorf("failed to load OCI config: %w", err)
	}

	if region == "" {
		region, _ = configProvider.Region()
	}

	tenancy, err := configProvider.TenancyOCID()
	if err != nil {
		return fmt.Errorf("failed to get tenancy: %w", err)
	}

	userID, err := configProvider.UserOCID()
	if err != nil {
		return fmt.Errorf("failed to get user OCID: %w", err)
	}

	namespace := extractNamespace(tenancy)
	username := fmt.Sprintf("%s/%s", namespace, userID)

	authCmd := exec.Command("oci", "session", "authenticate", "--profile", profile, "--region", region)
	if err := authCmd.Run(); err != nil {
		return fmt.Errorf("failed to authenticate: %w", err)
	}

	password, err := p.getAuthToken(profile, userID)
	if err != nil {
		return err
	}

	loginCmd := exec.Command("docker", "login", registry, "-u", username, "--password-stdin")
	loginCmd.Stdin = strings.NewReader(password)
	if output, err := loginCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("docker login failed: %w (output: %s)", err, string(output))
	}

	return nil
}

func (p *DockerProvider) getAuthToken(profile, userID string) (string, error) {
	cmd := exec.Command("oci", "iam", "auth-token", "create",
		"--user-id", userID,
		"--description", "ads-recycletokend-docker-"+time.Now().Format("20060102"),
		"--profile", profile,
		"--query", "data.token",
		"--raw-output")

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to create auth token: %w", err)
	}

	return strings.TrimSpace(string(output)), nil
}

func extractNamespace(tenancy string) string {
	parts := strings.Split(tenancy, ".")
	if len(parts) > 0 {
		return parts[0]
	}
	return tenancy
}

// Detect discovers Docker registry credentials from ~/.docker/config.json
func (p *DockerProvider) Detect() []provider.DetectedToken {
	configPath := filepath.Join(os.Getenv("HOME"), ".docker", "config.json")
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil
	}

	var dockerConfig struct {
		Auths map[string]struct {
			Auth string `json:"auth"`
		} `json:"auths"`
	}

	if err := json.Unmarshal(data, &dockerConfig); err != nil {
		return nil
	}

	var detected []provider.DetectedToken
	for registry := range dockerConfig.Auths {
		// Create a safe name from the registry URL
		safeName := strings.ReplaceAll(registry, ".", "-")
		safeName = strings.ReplaceAll(safeName, "/", "-")

		detected = append(detected, provider.DetectedToken{
			Name:     fmt.Sprintf("docker-%s", safeName),
			Provider: "docker",
			Config: map[string]interface{}{
				"registry": registry,
			},
		})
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
