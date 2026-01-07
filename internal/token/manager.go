package token

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/yourusername/ads-recycletokend/internal/config"
	"github.com/yourusername/ads-recycletokend/pkg/provider"
)

type TokenStatus struct {
	Name          string                 `json:"name"`
	Provider      string                 `json:"provider"`
	Valid         bool                   `json:"valid"`
	ExpiresAt     time.Time              `json:"expires_at,omitempty"`
	LastChecked   time.Time              `json:"last_checked"`
	LastRefreshed time.Time              `json:"last_refreshed,omitempty"`
	Error         string                 `json:"error,omitempty"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
}

type Manager struct {
	config   *config.Config
	logger   *log.Logger
	statuses map[string]*TokenStatus
	mu       sync.RWMutex
}

func NewManager(cfg *config.Config, logger *log.Logger) *Manager {
	return &Manager{
		config:   cfg,
		logger:   logger,
		statuses: make(map[string]*TokenStatus),
	}
}

func (m *Manager) Run(ctx context.Context) {
	m.logger.Println("Token manager started")

	ticker := time.NewTicker(m.config.CheckInterval)
	defer ticker.Stop()

	m.checkAndRefreshAll()

	for {
		select {
		case <-ctx.Done():
			m.logger.Println("Token manager stopped")
			return
		case <-ticker.C:
			m.checkAndRefreshAll()
		}
	}
}

func (m *Manager) checkAndRefreshAll() {
	m.logger.Println("Checking tokens...")

	for _, tokenCfg := range m.config.Tokens {
		if !tokenCfg.Enabled {
			continue
		}

		go m.checkAndRefresh(tokenCfg)
	}
}

func (m *Manager) checkAndRefresh(tokenCfg config.TokenConfig) {
	status := &TokenStatus{
		Name:        tokenCfg.Name,
		Provider:    tokenCfg.Provider,
		LastChecked: time.Now(),
	}

	prov, err := provider.Get(tokenCfg.Provider)
	if err != nil {
		status.Error = fmt.Sprintf("provider %s not found: %v", tokenCfg.Provider, err)
		m.mu.Lock()
		m.statuses[tokenCfg.Name] = status
		m.mu.Unlock()
		m.logger.Printf("Token %s: %s", tokenCfg.Name, status.Error)
		return
	}

	if err := prov.ValidateConfig(tokenCfg.Config); err != nil {
		status.Error = fmt.Sprintf("invalid config: %v", err)
		m.mu.Lock()
		m.statuses[tokenCfg.Name] = status
		m.mu.Unlock()
		m.logger.Printf("Token %s: %s", tokenCfg.Name, status.Error)
		return
	}

	tokenInfo, err := prov.CheckToken(tokenCfg.Config)
	if err != nil {
		status.Error = fmt.Sprintf("failed to check token: %v", err)
		m.mu.Lock()
		m.statuses[tokenCfg.Name] = status
		m.mu.Unlock()
		m.logger.Printf("Token %s: %s", tokenCfg.Name, status.Error)
		return
	}

	status.Valid = tokenInfo.Valid
	status.ExpiresAt = tokenInfo.ExpiresAt
	status.Metadata = tokenInfo.Metadata

	if !tokenInfo.Valid || time.Until(tokenInfo.ExpiresAt) < m.config.RefreshThreshold {
		m.logger.Printf("Refreshing token %s...", tokenCfg.Name)
		if err := prov.RefreshToken(tokenCfg.Config); err != nil {
			status.Error = fmt.Sprintf("failed to refresh token: %v", err)
			m.mu.Lock()
			m.statuses[tokenCfg.Name] = status
			m.mu.Unlock()
			m.logger.Printf("Token %s: %s", tokenCfg.Name, status.Error)
			return
		}
		status.LastRefreshed = time.Now()
		status.Valid = true
		m.logger.Printf("Token %s refreshed successfully", tokenCfg.Name)
	}

	m.mu.Lock()
	m.statuses[tokenCfg.Name] = status
	m.mu.Unlock()

	if status.Valid {
		m.logger.Printf("Token %s: valid (expires in %v)", tokenCfg.Name, time.Until(status.ExpiresAt).Round(time.Minute))
	}
}

func (m *Manager) GetStatus(name string) (*TokenStatus, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	status, ok := m.statuses[name]
	if !ok {
		return nil, fmt.Errorf("token %s not found", name)
	}

	return status, nil
}

func (m *Manager) GetAllStatuses() []*TokenStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()

	statuses := make([]*TokenStatus, 0, len(m.statuses))
	for _, status := range m.statuses {
		statuses = append(statuses, status)
	}

	return statuses
}

func (m *Manager) RefreshToken(name string) error {
	m.mu.RLock()
	var tokenCfg *config.TokenConfig
	for i := range m.config.Tokens {
		if m.config.Tokens[i].Name == name {
			tokenCfg = &m.config.Tokens[i]
			break
		}
	}
	m.mu.RUnlock()

	if tokenCfg == nil {
		return fmt.Errorf("token %s not found in config", name)
	}

	m.checkAndRefresh(*tokenCfg)
	return nil
}
