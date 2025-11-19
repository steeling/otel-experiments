package providers

import (
	"context"
	"fmt"
	"sync"
)

// Registry manages provider instances
type Registry struct {
	mu       sync.RWMutex
	providers map[string]Provider
	factories map[ProviderType]ProviderFactory
}

// ProviderFactory creates provider instances
type ProviderFactory func(config ProviderConfig) (Provider, error)

// NewRegistry creates a new provider registry
func NewRegistry() *Registry {
	return &Registry{
		providers:  make(map[string]Provider),
		factories: make(map[ProviderType]ProviderFactory),
	}
}

// RegisterFactory registers a provider factory
func (r *Registry) RegisterFactory(providerType ProviderType, factory ProviderFactory) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.factories[providerType] = factory
}

// CreateProvider creates and registers a new provider instance
func (r *Registry) CreateProvider(ctx context.Context, name string, config ProviderConfig) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Check if provider already exists
	if _, exists := r.providers[name]; exists {
		return fmt.Errorf("provider %s already exists", name)
	}

	// Get factory
	factory, ok := r.factories[config.Type]
	if !ok {
		return fmt.Errorf("no factory registered for provider type %s", config.Type)
	}

	// Create provider
	provider, err := factory(config)
	if err != nil {
		return fmt.Errorf("failed to create provider: %w", err)
	}

	// Initialize provider
	if err := provider.Initialize(ctx, config); err != nil {
		return fmt.Errorf("failed to initialize provider: %w", err)
	}

	// Register provider
	r.providers[name] = provider
	return nil
}

// GetProvider retrieves a provider by name
func (r *Registry) GetProvider(name string) (Provider, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	provider, ok := r.providers[name]
	if !ok {
		return nil, fmt.Errorf("provider %s not found", name)
	}
	return provider, nil
}

// GetDefaultProvider returns the default provider
func (r *Registry) GetDefaultProvider() (Provider, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Return first provider if only one exists
	if len(r.providers) == 1 {
		for _, provider := range r.providers {
			return provider, nil
		}
	}

	// Look for provider named "default"
	if provider, ok := r.providers["default"]; ok {
		return provider, nil
	}

	return nil, fmt.Errorf("no default provider configured")
}

// RemoveProvider removes a provider
func (r *Registry) RemoveProvider(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.providers[name]; !ok {
		return fmt.Errorf("provider %s not found", name)
	}

	delete(r.providers, name)
	return nil
}

// ListProviders returns all registered providers
func (r *Registry) ListProviders() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.providers))
	for name := range r.providers {
		names = append(names, name)
	}
	return names
}

// HealthCheck checks health of all providers
func (r *Registry) HealthCheck(ctx context.Context) map[string]error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	results := make(map[string]error)
	for name, provider := range r.providers {
		results[name] = provider.HealthCheck(ctx)
	}
	return results
}

// GetProviderForAlertRule returns the appropriate provider for an alert rule
func (r *Registry) GetProviderForAlertRule(providerRef string) (Provider, error) {
	if providerRef == "" {
		return r.GetDefaultProvider()
	}
	return r.GetProvider(providerRef)
}
