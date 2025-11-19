package controllers

import (
	"context"
	"fmt"
	"time"

	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"
	corev1 "k8s.io/api/core/v1"

	monitoringv1alpha1 "github.com/your-org/azure-otel/api/v1alpha1"
	"github.com/your-org/azure-otel/webhook/pkg/providers"
	"github.com/your-org/azure-otel/webhook/pkg/providers/grafana"
	"github.com/your-org/azure-otel/webhook/pkg/providers/alertmanager"
)

const (
	providerFinalizer = "monitoring.azure.com/provider-finalizer"
)

// ProviderReconciler reconciles Provider objects
type ProviderReconciler struct {
	client.Client
	Scheme          *runtime.Scheme
	ProviderRegistry *providers.Registry
}

// +kubebuilder:rbac:groups=monitoring.azure.com,resources=providers,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=monitoring.azure.com,resources=providers/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=monitoring.azure.com,resources=providers/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

// Reconcile reconciles a Provider
func (r *ProviderReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// Fetch the Provider
	var providerCRD monitoringv1alpha1.Provider
	if err := r.Get(ctx, req.NamespacedName, &providerCRD); err != nil {
		if errors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// Handle deletion
	if !providerCRD.ObjectMeta.DeletionTimestamp.IsZero() {
		return r.reconcileDelete(ctx, &providerCRD)
	}

	// Add finalizer if not present
	if !controllerutil.ContainsFinalizer(&providerCRD, providerFinalizer) {
		controllerutil.AddFinalizer(&providerCRD, providerFinalizer)
		if err := r.Update(ctx, &providerCRD); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Reconcile the provider
	logger.Info("Reconciling Provider", "name", providerCRD.Name, "type", providerCRD.Spec.Type)

	// Build provider configuration
	config, err := r.buildProviderConfig(ctx, &providerCRD)
	if err != nil {
		logger.Error(err, "Failed to build provider config")
		r.updateStatus(ctx, &providerCRD, "error", false, err.Error())
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}

	// Create provider instance
	if err := r.ProviderRegistry.CreateProvider(ctx, providerCRD.Name, *config); err != nil {
		logger.Error(err, "Failed to create provider")
		r.updateStatus(ctx, &providerCRD, "error", false, err.Error())
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}

	// Get provider to check capabilities
	provider, err := r.ProviderRegistry.GetProvider(providerCRD.Name)
	if err != nil {
		logger.Error(err, "Failed to get provider from registry")
		r.updateStatus(ctx, &providerCRD, "error", false, err.Error())
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}

	// Perform health check
	if err := provider.HealthCheck(ctx); err != nil {
		logger.Error(err, "Provider health check failed")
		r.updateStatus(ctx, &providerCRD, "error", false, fmt.Sprintf("Health check failed: %v", err))
		return ctrl.Result{RequeueAfter: 1 * time.Minute}, err
	}

	// Get capabilities
	capabilities := r.getCapabilities(provider)

	// Update status
	providerCRD.Status.State = "ready"
	providerCRD.Status.Healthy = true
	providerCRD.Status.Message = ""
	providerCRD.Status.LastHealthCheck = metav1.Now()
	providerCRD.Status.Capabilities = capabilities

	if err := r.Status().Update(ctx, &providerCRD); err != nil {
		logger.Error(err, "Failed to update Provider status")
		return ctrl.Result{}, err
	}

	logger.Info("Successfully reconciled Provider", "name", providerCRD.Name, "state", "ready")

	// Requeue periodically for health checks
	return ctrl.Result{RequeueAfter: 5 * time.Minute}, nil
}

// reconcileDelete handles Provider deletion
func (r *ProviderReconciler) reconcileDelete(ctx context.Context, providerCRD *monitoringv1alpha1.Provider) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// Remove from registry
	if err := r.ProviderRegistry.RemoveProvider(providerCRD.Name); err != nil {
		logger.Error(err, "Failed to remove provider from registry")
		// Continue with finalizer removal
	}

	// Remove finalizer
	controllerutil.RemoveFinalizer(providerCRD, providerFinalizer)
	if err := r.Update(ctx, providerCRD); err != nil {
		return ctrl.Result{}, err
	}

	logger.Info("Successfully deleted Provider", "name", providerCRD.Name)
	return ctrl.Result{}, nil
}

// buildProviderConfig builds a provider configuration from the CRD
func (r *ProviderReconciler) buildProviderConfig(ctx context.Context, providerCRD *monitoringv1alpha1.Provider) (*providers.ProviderConfig, error) {
	config := &providers.ProviderConfig{
		Type:     providers.ProviderType(providerCRD.Spec.Type),
		Endpoint: providerCRD.Spec.Endpoint,
		Settings: providerCRD.Spec.Settings,
	}

	// Handle authentication
	if providerCRD.Spec.Authentication != nil {
		config.Authentication = providers.AuthConfig{
			Type: providerCRD.Spec.Authentication.Type,
		}

		// Get token from secret if specified
		if providerCRD.Spec.Authentication.TokenSecret != nil {
			token, err := r.getSecretValue(ctx, providerCRD.Namespace, providerCRD.Spec.Authentication.TokenSecret.Name, providerCRD.Spec.Authentication.TokenSecret.Key)
			if err != nil {
				return nil, fmt.Errorf("failed to get token from secret: %w", err)
			}
			config.Authentication.Token = token
		}

		// Get basic auth from secret if specified
		if providerCRD.Spec.Authentication.BasicAuth != nil {
			config.Authentication.Username = providerCRD.Spec.Authentication.BasicAuth.Username
			if providerCRD.Spec.Authentication.BasicAuth.PasswordSecret != nil {
				password, err := r.getSecretValue(ctx, providerCRD.Namespace, providerCRD.Spec.Authentication.BasicAuth.PasswordSecret.Name, providerCRD.Spec.Authentication.BasicAuth.PasswordSecret.Key)
				if err != nil {
					return nil, fmt.Errorf("failed to get password from secret: %w", err)
				}
				config.Authentication.Password = password
			}
		}
	}

	// Handle TLS configuration
	if providerCRD.Spec.TLS != nil {
		config.TLS = &providers.TLSConfig{
			InsecureSkipVerify: providerCRD.Spec.TLS.InsecureSkipVerify,
		}

		// Get CA cert from secret if specified
		if providerCRD.Spec.TLS.CACertSecret != nil {
			caCert, err := r.getSecretValue(ctx, providerCRD.Namespace, providerCRD.Spec.TLS.CACertSecret.Name, providerCRD.Spec.TLS.CACertSecret.Key)
			if err != nil {
				return nil, fmt.Errorf("failed to get CA cert from secret: %w", err)
			}
			config.TLS.CACert = caCert
		}

		// Get client cert/key from secret if specified
		if providerCRD.Spec.TLS.ClientCertSecret != nil {
			clientCert, err := r.getSecretValue(ctx, providerCRD.Namespace, providerCRD.Spec.TLS.ClientCertSecret.Name, providerCRD.Spec.TLS.ClientCertSecret.CertKey)
			if err != nil {
				return nil, fmt.Errorf("failed to get client cert from secret: %w", err)
			}
			config.TLS.ClientCert = clientCert

			clientKey, err := r.getSecretValue(ctx, providerCRD.Namespace, providerCRD.Spec.TLS.ClientCertSecret.Name, providerCRD.Spec.TLS.ClientCertSecret.KeyKey)
			if err != nil {
				return nil, fmt.Errorf("failed to get client key from secret: %w", err)
			}
			config.TLS.ClientKey = clientKey
		}
	}

	return config, nil
}

// getSecretValue retrieves a value from a Kubernetes secret
func (r *ProviderReconciler) getSecretValue(ctx context.Context, namespace, name, key string) (string, error) {
	var secret corev1.Secret
	if err := r.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, &secret); err != nil {
		return "", err
	}

	value, ok := secret.Data[key]
	if !ok {
		return "", fmt.Errorf("key %s not found in secret %s", key, name)
	}

	return string(value), nil
}

// getCapabilities determines which capabilities a provider supports
func (r *ProviderReconciler) getCapabilities(provider providers.Provider) []string {
	var capabilities []string

	allCapabilities := []providers.Capability{
		providers.CapabilityAlerting,
		providers.CapabilityDashboards,
		providers.CapabilityNotifications,
		providers.CapabilityVisualization,
		providers.CapabilitySilences,
		providers.CapabilityRouting,
		providers.CapabilityTemplating,
		providers.CapabilityMultiTenancy,
	}

	for _, cap := range allCapabilities {
		if provider.Supports(cap) {
			capabilities = append(capabilities, string(cap))
		}
	}

	return capabilities
}

// updateStatus updates the Provider status
func (r *ProviderReconciler) updateStatus(ctx context.Context, providerCRD *monitoringv1alpha1.Provider, state string, healthy bool, message string) {
	providerCRD.Status.State = state
	providerCRD.Status.Healthy = healthy
	providerCRD.Status.Message = message
	providerCRD.Status.LastHealthCheck = metav1.Now()

	if err := r.Status().Update(ctx, providerCRD); err != nil {
		log.FromContext(ctx).Error(err, "Failed to update status")
	}
}

// SetupWithManager sets up the controller with the Manager
func (r *ProviderReconciler) SetupWithManager(mgr ctrl.Manager) error {
	// Register provider factories
	r.ProviderRegistry.RegisterFactory(providers.ProviderTypeGrafana, grafana.NewGrafanaProvider)
	r.ProviderRegistry.RegisterFactory(providers.ProviderTypeAlertmanager, alertmanager.NewAlertmanagerProvider)

	return ctrl.NewControllerManagedBy(mgr).
		For(&monitoringv1alpha1.Provider{}).
		Complete(r)
}
