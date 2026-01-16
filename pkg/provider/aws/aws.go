package aws

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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

// Detect discovers AWS profiles from ~/.aws/config and ~/.aws/credentials
func (p *AWSProvider) Detect() []provider.DetectedToken {
	var detected []provider.DetectedToken
	seenProfiles := make(map[string]bool)

	// Check ~/.aws/config
	configPath := filepath.Join(os.Getenv("HOME"), ".aws", "config")
	if profiles := p.parseAWSConfig(configPath, true); profiles != nil {
		for _, dt := range profiles {
			profileName := dt.Config["profile"].(string)
			if !seenProfiles[profileName] {
				seenProfiles[profileName] = true
				detected = append(detected, dt)
			}
		}
	}

	// Check ~/.aws/credentials
	credsPath := filepath.Join(os.Getenv("HOME"), ".aws", "credentials")
	if profiles := p.parseAWSConfig(credsPath, false); profiles != nil {
		for _, dt := range profiles {
			profileName := dt.Config["profile"].(string)
			if !seenProfiles[profileName] {
				seenProfiles[profileName] = true
				detected = append(detected, dt)
			}
		}
	}

	return detected
}

func (p *AWSProvider) parseAWSConfig(path string, isConfig bool) []provider.DetectedToken {
	file, err := os.Open(path)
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
				region := currentRegion
				if region == "" {
					region = "us-east-1"
				}
				detected = append(detected, provider.DetectedToken{
					Name:     fmt.Sprintf("aws-%s", strings.ToLower(currentProfile)),
					Provider: "aws",
					Config: map[string]interface{}{
						"profile": currentProfile,
						"region":  region,
					},
				})
			}

			header := strings.TrimPrefix(strings.TrimSuffix(line, "]"), "[")
			// In config file, profiles are "profile xyz" except for default
			if isConfig && strings.HasPrefix(header, "profile ") {
				currentProfile = strings.TrimPrefix(header, "profile ")
			} else {
				currentProfile = header
			}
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
		region := currentRegion
		if region == "" {
			region = "us-east-1"
		}
		detected = append(detected, provider.DetectedToken{
			Name:     fmt.Sprintf("aws-%s", strings.ToLower(currentProfile)),
			Provider: "aws",
			Config: map[string]interface{}{
				"profile": currentProfile,
				"region":  region,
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
