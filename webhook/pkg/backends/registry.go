package backends

import (
	"context"
	"fmt"
	"sync"
)

// Registry manages backend instances
type Registry struct {
	mu       sync.RWMutex
	backends map[string]Backend
	factories map[BackendType]BackendFactory
}

// BackendFactory creates backend instances
type BackendFactory func(config BackendConfig) (Backend, error)

// NewRegistry creates a new backend registry
func NewRegistry() *Registry {
	return &Registry{
		backends:  make(map[string]Backend),
		factories: make(map[BackendType]BackendFactory),
	}
}

// RegisterFactory registers a backend factory
func (r *Registry) RegisterFactory(backendType BackendType, factory BackendFactory) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.factories[backendType] = factory
}

// CreateBackend creates and registers a new backend instance
func (r *Registry) CreateBackend(ctx context.Context, name string, config BackendConfig) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Check if backend already exists
	if _, exists := r.backends[name]; exists {
		return fmt.Errorf("backend %s already exists", name)
	}

	// Get factory
	factory, ok := r.factories[config.Type]
	if !ok {
		return fmt.Errorf("no factory registered for backend type %s", config.Type)
	}

	// Create backend
	backend, err := factory(config)
	if err != nil {
		return fmt.Errorf("failed to create backend: %w", err)
	}

	// Initialize backend
	if err := backend.Initialize(ctx, config); err != nil {
		return fmt.Errorf("failed to initialize backend: %w", err)
	}

	// Register backend
	r.backends[name] = backend
	return nil
}

// GetBackend retrieves a backend by name
func (r *Registry) GetBackend(name string) (Backend, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	backend, ok := r.backends[name]
	if !ok {
		return nil, fmt.Errorf("backend %s not found", name)
	}
	return backend, nil
}

// GetDefaultBackend returns the default backend
func (r *Registry) GetDefaultBackend() (Backend, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Return first backend if only one exists
	if len(r.backends) == 1 {
		for _, backend := range r.backends {
			return backend, nil
		}
	}

	// Look for backend named "default"
	if backend, ok := r.backends["default"]; ok {
		return backend, nil
	}

	return nil, fmt.Errorf("no default backend configured")
}

// RemoveBackend removes a backend
func (r *Registry) RemoveBackend(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.backends[name]; !ok {
		return fmt.Errorf("backend %s not found", name)
	}

	delete(r.backends, name)
	return nil
}

// ListBackends returns all registered backends
func (r *Registry) ListBackends() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.backends))
	for name := range r.backends {
		names = append(names, name)
	}
	return names
}

// HealthCheck checks health of all backends
func (r *Registry) HealthCheck(ctx context.Context) map[string]error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	results := make(map[string]error)
	for name, backend := range r.backends {
		results[name] = backend.HealthCheck(ctx)
	}
	return results
}

// GetBackendForAlertRule returns the appropriate backend for an alert rule
func (r *Registry) GetBackendForAlertRule(backendRef string) (Backend, error) {
	if backendRef == "" {
		return r.GetDefaultBackend()
	}
	return r.GetBackend(backendRef)
}
