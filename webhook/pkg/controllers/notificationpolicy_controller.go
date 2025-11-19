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

	monitoringv1alpha1 "github.com/your-org/azure-otel/api/v1alpha1"
	"github.com/your-org/azure-otel/webhook/pkg/providers"
)

const (
	notificationPolicyFinalizer = "monitoring.azure.com/notificationpolicy-finalizer"
)

// NotificationPolicyReconciler reconciles NotificationPolicy objects
type NotificationPolicyReconciler struct {
	client.Client
	Scheme          *runtime.Scheme
	ProviderRegistry *providers.Registry
}

// +kubebuilder:rbac:groups=monitoring.azure.com,resources=notificationpolicies,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=monitoring.azure.com,resources=notificationpolicies/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=monitoring.azure.com,resources=notificationpolicies/finalizers,verbs=update
// +kubebuilder:rbac:groups=monitoring.azure.com,resources=providers,verbs=get;list;watch

// Reconcile reconciles a NotificationPolicy
func (r *NotificationPolicyReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// Fetch the NotificationPolicy
	var notificationPolicy monitoringv1alpha1.NotificationPolicy
	if err := r.Get(ctx, req.NamespacedName, &notificationPolicy); err != nil {
		if errors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// Handle deletion
	if !notificationPolicy.ObjectMeta.DeletionTimestamp.IsZero() {
		return r.reconcileDelete(ctx, &notificationPolicy)
	}

	// Add finalizer if not present
	if !controllerutil.ContainsFinalizer(&notificationPolicy, notificationPolicyFinalizer) {
		controllerutil.AddFinalizer(&notificationPolicy, notificationPolicyFinalizer)
		if err := r.Update(ctx, &notificationPolicy); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Reconcile the notification policy
	logger.Info("Reconciling NotificationPolicy", "name", notificationPolicy.Name, "namespace", notificationPolicy.Namespace)

	// Get the appropriate provider
	provider, err := r.getProviderForNotificationPolicy(ctx, &notificationPolicy)
	if err != nil {
		logger.Error(err, "Failed to get provider for NotificationPolicy")
		r.updateStatus(ctx, &notificationPolicy, "Failed", fmt.Sprintf("Provider error: %v", err))
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}

	// Check if provider supports routing
	if !provider.Supports(providers.CapabilityRouting) {
		err := fmt.Errorf("provider %s does not support routing", provider.Name())
		logger.Error(err, "Provider does not support routing")
		r.updateStatus(ctx, &notificationPolicy, "Failed", err.Error())
		return ctrl.Result{}, err
	}

	// Get alerting provider interface
	alertingProvider, err := provider.GetAlertingProvider()
	if err != nil {
		logger.Error(err, "Failed to get alerting provider interface")
		r.updateStatus(ctx, &notificationPolicy, "Failed", err.Error())
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}

	// Create or update notification policy in provider
	uid, err := r.syncNotificationPolicyToProvider(ctx, &notificationPolicy, alertingProvider)
	if err != nil {
		logger.Error(err, "Failed to sync notification policy to provider")
		r.updateStatus(ctx, &notificationPolicy, "Failed", err.Error())
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}

	// Update status
	notificationPolicy.Status.GrafanaUID = uid
	notificationPolicy.Status.Phase = "Active"
	notificationPolicy.Status.LastUpdated = metav1.Now()
	notificationPolicy.Status.Message = ""

	if err := r.Status().Update(ctx, &notificationPolicy); err != nil {
		logger.Error(err, "Failed to update NotificationPolicy status")
		return ctrl.Result{}, err
	}

	logger.Info("Successfully reconciled NotificationPolicy", "name", notificationPolicy.Name, "providerUID", uid)

	// Requeue periodically to sync state
	return ctrl.Result{RequeueAfter: 5 * time.Minute}, nil
}

// reconcileDelete handles NotificationPolicy deletion
func (r *NotificationPolicyReconciler) reconcileDelete(ctx context.Context, notificationPolicy *monitoringv1alpha1.NotificationPolicy) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// Get the appropriate provider
	provider, err := r.getProviderForNotificationPolicy(ctx, notificationPolicy)
	if err != nil {
		logger.Error(err, "Failed to get provider for NotificationPolicy deletion")
		// Continue with finalizer removal even if provider is not available
	} else {
		// Get alerting provider interface
		alertingProvider, err := provider.GetAlertingProvider()
		if err != nil {
			logger.Error(err, "Failed to get alerting provider interface")
		} else {
			// Delete from provider if UID exists
			if notificationPolicy.Status.GrafanaUID != "" {
				if err := alertingProvider.DeleteNotificationPolicy(ctx, notificationPolicy.Status.GrafanaUID); err != nil {
					logger.Error(err, "Failed to delete notification policy from provider")
					// Continue with finalizer removal even if provider delete fails
				}
			}
		}
	}

	// Remove finalizer
	controllerutil.RemoveFinalizer(notificationPolicy, notificationPolicyFinalizer)
	if err := r.Update(ctx, notificationPolicy); err != nil {
		return ctrl.Result{}, err
	}

	logger.Info("Successfully deleted NotificationPolicy", "name", notificationPolicy.Name)
	return ctrl.Result{}, nil
}

// syncNotificationPolicyToProvider syncs the notification policy to the provider
func (r *NotificationPolicyReconciler) syncNotificationPolicyToProvider(ctx context.Context, notificationPolicy *monitoringv1alpha1.NotificationPolicy, provider providers.AlertingProvider) (string, error) {
	// Check if this is an update or create
	if notificationPolicy.Status.GrafanaUID != "" {
		// Update existing notification policy
		if err := provider.UpdateNotificationPolicy(ctx, notificationPolicy); err != nil {
			return "", err
		}
		return notificationPolicy.Status.GrafanaUID, nil
	}

	// Create new notification policy
	return provider.CreateNotificationPolicy(ctx, notificationPolicy)
}

// getProviderForNotificationPolicy retrieves the appropriate provider for a notification policy
func (r *NotificationPolicyReconciler) getProviderForNotificationPolicy(ctx context.Context, notificationPolicy *monitoringv1alpha1.NotificationPolicy) (providers.Provider, error) {
	// If notification policy specifies a provider, use it
	if notificationPolicy.Spec.ProviderRef != nil && notificationPolicy.Spec.ProviderRef.Name != "" {
		// Fetch the Provider CRD
		var providerCRD monitoringv1alpha1.Provider
		if err := r.Get(ctx, client.ObjectKey{
			Name:      notificationPolicy.Spec.ProviderRef.Name,
			Namespace: notificationPolicy.Namespace,
		}, &providerCRD); err != nil {
			return nil, fmt.Errorf("failed to get provider %s: %w", notificationPolicy.Spec.ProviderRef.Name, err)
		}

		// Get provider from registry
		return r.ProviderRegistry.GetProvider(providerCRD.Name)
	}

	// Use default provider
	return r.ProviderRegistry.GetDefaultProvider()
}

// updateStatus updates the NotificationPolicy status
func (r *NotificationPolicyReconciler) updateStatus(ctx context.Context, notificationPolicy *monitoringv1alpha1.NotificationPolicy, phase, message string) {
	notificationPolicy.Status.Phase = phase
	notificationPolicy.Status.Message = message
	if err := r.Status().Update(ctx, notificationPolicy); err != nil {
		log.FromContext(ctx).Error(err, "Failed to update status")
	}
}

// SetupWithManager sets up the controller with the Manager
func (r *NotificationPolicyReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&monitoringv1alpha1.NotificationPolicy{}).
		Complete(r)
}
