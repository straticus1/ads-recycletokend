package provider

import (
	"fmt"
	"time"
)

type TokenInfo struct {
	Valid     bool
	ExpiresAt time.Time
	Metadata  map[string]interface{}
}

// DetectedToken represents a token/profile discovered by auto-detection
type DetectedToken struct {
	Name     string                 // Suggested name for this token
	Provider string                 // Provider type (oci, aws, cloudflare, docker)
	Config   map[string]interface{} // Provider-specific configuration
}

type Provider interface {
	Name() string
	CheckToken(config map[string]interface{}) (*TokenInfo, error)
	RefreshToken(config map[string]interface{}) error
	ValidateConfig(config map[string]interface{}) error
	// Detect discovers available tokens/profiles for this provider
	// Returns nil slice if none found (not an error)
	Detect() []DetectedToken
}

var providers = make(map[string]Provider)

func Register(name string, provider Provider) {
	providers[name] = provider
}

func Get(name string) (Provider, error) {
	provider, ok := providers[name]
	if !ok {
		return nil, fmt.Errorf("provider %s not found", name)
	}
	return provider, nil
}

func List() []string {
	names := make([]string, 0, len(providers))
	for name := range providers {
		names = append(names, name)
	}
	return names
}

// DetectAll runs detection across all registered providers and returns all discovered tokens
func DetectAll() []DetectedToken {
	var all []DetectedToken
	for _, prov := range providers {
		detected := prov.Detect()
		if len(detected) > 0 {
			all = append(all, detected...)
		}
	}
	return all
}
