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
	"github.com/your-org/azure-otel/webhook/pkg/backends"
	"github.com/your-org/azure-otel/webhook/pkg/backends/grafana"
	"github.com/your-org/azure-otel/webhook/pkg/backends/alertmanager"
)

const (
	backendFinalizer = "monitoring.azure.com/backend-finalizer"
)

// BackendReconciler reconciles Backend objects
type BackendReconciler struct {
	client.Client
	Scheme          *runtime.Scheme
	BackendRegistry *backends.Registry
}

// +kubebuilder:rbac:groups=monitoring.azure.com,resources=backends,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=monitoring.azure.com,resources=backends/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=monitoring.azure.com,resources=backends/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

// Reconcile reconciles a Backend
func (r *BackendReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// Fetch the Backend
	var backendCRD monitoringv1alpha1.Backend
	if err := r.Get(ctx, req.NamespacedName, &backendCRD); err != nil {
		if errors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// Handle deletion
	if !backendCRD.ObjectMeta.DeletionTimestamp.IsZero() {
		return r.reconcileDelete(ctx, &backendCRD)
	}

	// Add finalizer if not present
	if !controllerutil.ContainsFinalizer(&backendCRD, backendFinalizer) {
		controllerutil.AddFinalizer(&backendCRD, backendFinalizer)
		if err := r.Update(ctx, &backendCRD); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Reconcile the backend
	logger.Info("Reconciling Backend", "name", backendCRD.Name, "type", backendCRD.Spec.Type)

	// Build backend configuration
	config, err := r.buildBackendConfig(ctx, &backendCRD)
	if err != nil {
		logger.Error(err, "Failed to build backend config")
		r.updateStatus(ctx, &backendCRD, "error", false, err.Error())
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}

	// Create backend instance
	if err := r.BackendRegistry.CreateBackend(ctx, backendCRD.Name, *config); err != nil {
		logger.Error(err, "Failed to create backend")
		r.updateStatus(ctx, &backendCRD, "error", false, err.Error())
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}

	// Get backend to check capabilities
	backend, err := r.BackendRegistry.GetBackend(backendCRD.Name)
	if err != nil {
		logger.Error(err, "Failed to get backend from registry")
		r.updateStatus(ctx, &backendCRD, "error", false, err.Error())
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}

	// Perform health check
	if err := backend.HealthCheck(ctx); err != nil {
		logger.Error(err, "Backend health check failed")
		r.updateStatus(ctx, &backendCRD, "error", false, fmt.Sprintf("Health check failed: %v", err))
		return ctrl.Result{RequeueAfter: 1 * time.Minute}, err
	}

	// Get capabilities
	capabilities := r.getCapabilities(backend)

	// Update status
	backendCRD.Status.State = "ready"
	backendCRD.Status.Healthy = true
	backendCRD.Status.Message = ""
	backendCRD.Status.LastHealthCheck = metav1.Now()
	backendCRD.Status.Capabilities = capabilities

	if err := r.Status().Update(ctx, &backendCRD); err != nil {
		logger.Error(err, "Failed to update Backend status")
		return ctrl.Result{}, err
	}

	logger.Info("Successfully reconciled Backend", "name", backendCRD.Name, "state", "ready")

	// Requeue periodically for health checks
	return ctrl.Result{RequeueAfter: 5 * time.Minute}, nil
}

// reconcileDelete handles Backend deletion
func (r *BackendReconciler) reconcileDelete(ctx context.Context, backendCRD *monitoringv1alpha1.Backend) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// Remove from registry
	if err := r.BackendRegistry.RemoveBackend(backendCRD.Name); err != nil {
		logger.Error(err, "Failed to remove backend from registry")
		// Continue with finalizer removal
	}

	// Remove finalizer
	controllerutil.RemoveFinalizer(backendCRD, backendFinalizer)
	if err := r.Update(ctx, backendCRD); err != nil {
		return ctrl.Result{}, err
	}

	logger.Info("Successfully deleted Backend", "name", backendCRD.Name)
	return ctrl.Result{}, nil
}

// buildBackendConfig builds a backend configuration from the CRD
func (r *BackendReconciler) buildBackendConfig(ctx context.Context, backendCRD *monitoringv1alpha1.Backend) (*backends.BackendConfig, error) {
	config := &backends.BackendConfig{
		Type:     backends.BackendType(backendCRD.Spec.Type),
		Endpoint: backendCRD.Spec.Endpoint,
		Settings: backendCRD.Spec.Settings,
	}

	// Handle authentication
	if backendCRD.Spec.Authentication != nil {
		config.Authentication = backends.AuthConfig{
			Type: backendCRD.Spec.Authentication.Type,
		}

		// Get token from secret if specified
		if backendCRD.Spec.Authentication.TokenSecret != nil {
			token, err := r.getSecretValue(ctx, backendCRD.Namespace, backendCRD.Spec.Authentication.TokenSecret.Name, backendCRD.Spec.Authentication.TokenSecret.Key)
			if err != nil {
				return nil, fmt.Errorf("failed to get token from secret: %w", err)
			}
			config.Authentication.Token = token
		}

		// Get basic auth from secret if specified
		if backendCRD.Spec.Authentication.BasicAuth != nil {
			config.Authentication.Username = backendCRD.Spec.Authentication.BasicAuth.Username
			if backendCRD.Spec.Authentication.BasicAuth.PasswordSecret != nil {
				password, err := r.getSecretValue(ctx, backendCRD.Namespace, backendCRD.Spec.Authentication.BasicAuth.PasswordSecret.Name, backendCRD.Spec.Authentication.BasicAuth.PasswordSecret.Key)
				if err != nil {
					return nil, fmt.Errorf("failed to get password from secret: %w", err)
				}
				config.Authentication.Password = password
			}
		}
	}

	// Handle TLS configuration
	if backendCRD.Spec.TLS != nil {
		config.TLS = &backends.TLSConfig{
			InsecureSkipVerify: backendCRD.Spec.TLS.InsecureSkipVerify,
		}

		// Get CA cert from secret if specified
		if backendCRD.Spec.TLS.CACertSecret != nil {
			caCert, err := r.getSecretValue(ctx, backendCRD.Namespace, backendCRD.Spec.TLS.CACertSecret.Name, backendCRD.Spec.TLS.CACertSecret.Key)
			if err != nil {
				return nil, fmt.Errorf("failed to get CA cert from secret: %w", err)
			}
			config.TLS.CACert = caCert
		}

		// Get client cert/key from secret if specified
		if backendCRD.Spec.TLS.ClientCertSecret != nil {
			clientCert, err := r.getSecretValue(ctx, backendCRD.Namespace, backendCRD.Spec.TLS.ClientCertSecret.Name, backendCRD.Spec.TLS.ClientCertSecret.CertKey)
			if err != nil {
				return nil, fmt.Errorf("failed to get client cert from secret: %w", err)
			}
			config.TLS.ClientCert = clientCert

			clientKey, err := r.getSecretValue(ctx, backendCRD.Namespace, backendCRD.Spec.TLS.ClientCertSecret.Name, backendCRD.Spec.TLS.ClientCertSecret.KeyKey)
			if err != nil {
				return nil, fmt.Errorf("failed to get client key from secret: %w", err)
			}
			config.TLS.ClientKey = clientKey
		}
	}

	return config, nil
}

// getSecretValue retrieves a value from a Kubernetes secret
func (r *BackendReconciler) getSecretValue(ctx context.Context, namespace, name, key string) (string, error) {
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

// getCapabilities determines which capabilities a backend supports
func (r *BackendReconciler) getCapabilities(backend backends.Backend) []string {
	var capabilities []string

	allCapabilities := []backends.Capability{
		backends.CapabilityAlerting,
		backends.CapabilityDashboards,
		backends.CapabilityNotifications,
		backends.CapabilityVisualization,
		backends.CapabilitySilences,
		backends.CapabilityRouting,
		backends.CapabilityTemplating,
		backends.CapabilityMultiTenancy,
	}

	for _, cap := range allCapabilities {
		if backend.Supports(cap) {
			capabilities = append(capabilities, string(cap))
		}
	}

	return capabilities
}

// updateStatus updates the Backend status
func (r *BackendReconciler) updateStatus(ctx context.Context, backendCRD *monitoringv1alpha1.Backend, state string, healthy bool, message string) {
	backendCRD.Status.State = state
	backendCRD.Status.Healthy = healthy
	backendCRD.Status.Message = message
	backendCRD.Status.LastHealthCheck = metav1.Now()

	if err := r.Status().Update(ctx, backendCRD); err != nil {
		log.FromContext(ctx).Error(err, "Failed to update status")
	}
}

// SetupWithManager sets up the controller with the Manager
func (r *BackendReconciler) SetupWithManager(mgr ctrl.Manager) error {
	// Register backend factories
	r.BackendRegistry.RegisterFactory(backends.BackendTypeGrafana, grafana.NewGrafanaBackend)
	r.BackendRegistry.RegisterFactory(backends.BackendTypeAlertmanager, alertmanager.NewAlertmanagerBackend)

	return ctrl.NewControllerManagedBy(mgr).
		For(&monitoringv1alpha1.Backend{}).
		Complete(r)
}
