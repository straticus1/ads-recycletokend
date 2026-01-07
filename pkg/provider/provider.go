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

type Provider interface {
	Name() string
	CheckToken(config map[string]interface{}) (*TokenInfo, error)
	RefreshToken(config map[string]interface{}) error
	ValidateConfig(config map[string]interface{}) error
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
