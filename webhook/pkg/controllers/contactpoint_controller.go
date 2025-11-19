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
	contactPointFinalizer = "monitoring.azure.com/contactpoint-finalizer"
)

// ContactPointReconciler reconciles ContactPoint objects
type ContactPointReconciler struct {
	client.Client
	Scheme          *runtime.Scheme
	ProviderRegistry *providers.Registry
}

// +kubebuilder:rbac:groups=monitoring.azure.com,resources=contactpoints,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=monitoring.azure.com,resources=contactpoints/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=monitoring.azure.com,resources=contactpoints/finalizers,verbs=update
// +kubebuilder:rbac:groups=monitoring.azure.com,resources=providers,verbs=get;list;watch

// Reconcile reconciles a ContactPoint
func (r *ContactPointReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// Fetch the ContactPoint
	var contactPoint monitoringv1alpha1.ContactPoint
	if err := r.Get(ctx, req.NamespacedName, &contactPoint); err != nil {
		if errors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// Handle deletion
	if !contactPoint.ObjectMeta.DeletionTimestamp.IsZero() {
		return r.reconcileDelete(ctx, &contactPoint)
	}

	// Add finalizer if not present
	if !controllerutil.ContainsFinalizer(&contactPoint, contactPointFinalizer) {
		controllerutil.AddFinalizer(&contactPoint, contactPointFinalizer)
		if err := r.Update(ctx, &contactPoint); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Reconcile the contact point
	logger.Info("Reconciling ContactPoint", "name", contactPoint.Name, "namespace", contactPoint.Namespace)

	// Get the appropriate provider
	provider, err := r.getProviderForContactPoint(ctx, &contactPoint)
	if err != nil {
		logger.Error(err, "Failed to get provider for ContactPoint")
		r.updateStatus(ctx, &contactPoint, "Failed", fmt.Sprintf("Provider error: %v", err))
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}

	// Check if provider supports notifications
	if !provider.Supports(providers.CapabilityNotifications) {
		err := fmt.Errorf("provider %s does not support notifications", provider.Name())
		logger.Error(err, "Provider does not support notifications")
		r.updateStatus(ctx, &contactPoint, "Failed", err.Error())
		return ctrl.Result{}, err
	}

	// Get alerting provider interface
	alertingProvider, err := provider.GetAlertingProvider()
	if err != nil {
		logger.Error(err, "Failed to get alerting provider interface")
		r.updateStatus(ctx, &contactPoint, "Failed", err.Error())
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}

	// Create or update contact point in provider
	uid, err := r.syncContactPointToProvider(ctx, &contactPoint, alertingProvider)
	if err != nil {
		logger.Error(err, "Failed to sync contact point to provider")
		r.updateStatus(ctx, &contactPoint, "Failed", err.Error())
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}

	// Update status
	contactPoint.Status.GrafanaUID = uid
	contactPoint.Status.Phase = "Active"
	contactPoint.Status.LastTested = metav1.Now()
	contactPoint.Status.TestResult = "Success"
	contactPoint.Status.Message = ""

	if err := r.Status().Update(ctx, &contactPoint); err != nil {
		logger.Error(err, "Failed to update ContactPoint status")
		return ctrl.Result{}, err
	}

	logger.Info("Successfully reconciled ContactPoint", "name", contactPoint.Name, "providerUID", uid)

	// Requeue periodically to sync state
	return ctrl.Result{RequeueAfter: 5 * time.Minute}, nil
}

// reconcileDelete handles ContactPoint deletion
func (r *ContactPointReconciler) reconcileDelete(ctx context.Context, contactPoint *monitoringv1alpha1.ContactPoint) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// Get the appropriate provider
	provider, err := r.getProviderForContactPoint(ctx, contactPoint)
	if err != nil {
		logger.Error(err, "Failed to get provider for ContactPoint deletion")
		// Continue with finalizer removal even if provider is not available
	} else {
		// Get alerting provider interface
		alertingProvider, err := provider.GetAlertingProvider()
		if err != nil {
			logger.Error(err, "Failed to get alerting provider interface")
		} else {
			// Delete from provider if UID exists
			if contactPoint.Status.GrafanaUID != "" {
				if err := alertingProvider.DeleteContactPoint(ctx, contactPoint.Status.GrafanaUID); err != nil {
					logger.Error(err, "Failed to delete contact point from provider")
					// Continue with finalizer removal even if provider delete fails
				}
			}
		}
	}

	// Remove finalizer
	controllerutil.RemoveFinalizer(contactPoint, contactPointFinalizer)
	if err := r.Update(ctx, contactPoint); err != nil {
		return ctrl.Result{}, err
	}

	logger.Info("Successfully deleted ContactPoint", "name", contactPoint.Name)
	return ctrl.Result{}, nil
}

// syncContactPointToProvider syncs the contact point to the provider
func (r *ContactPointReconciler) syncContactPointToProvider(ctx context.Context, contactPoint *monitoringv1alpha1.ContactPoint, provider providers.AlertingProvider) (string, error) {
	// Check if this is an update or create
	if contactPoint.Status.GrafanaUID != "" {
		// Update existing contact point
		if err := provider.UpdateContactPoint(ctx, contactPoint); err != nil {
			return "", err
		}
		return contactPoint.Status.GrafanaUID, nil
	}

	// Create new contact point
	return provider.CreateContactPoint(ctx, contactPoint)
}

// getProviderForContactPoint retrieves the appropriate provider for a contact point
func (r *ContactPointReconciler) getProviderForContactPoint(ctx context.Context, contactPoint *monitoringv1alpha1.ContactPoint) (providers.Provider, error) {
	// If contact point specifies a provider, use it
	if contactPoint.Spec.ProviderRef != nil && contactPoint.Spec.ProviderRef.Name != "" {
		// Fetch the Provider CRD
		var providerCRD monitoringv1alpha1.Provider
		if err := r.Get(ctx, client.ObjectKey{
			Name:      contactPoint.Spec.ProviderRef.Name,
			Namespace: contactPoint.Namespace,
		}, &providerCRD); err != nil {
			return nil, fmt.Errorf("failed to get provider %s: %w", contactPoint.Spec.ProviderRef.Name, err)
		}

		// Get provider from registry
		return r.ProviderRegistry.GetProvider(providerCRD.Name)
	}

	// Use default provider
	return r.ProviderRegistry.GetDefaultProvider()
}

// updateStatus updates the ContactPoint status
func (r *ContactPointReconciler) updateStatus(ctx context.Context, contactPoint *monitoringv1alpha1.ContactPoint, phase, message string) {
	contactPoint.Status.Phase = phase
	contactPoint.Status.Message = message
	if err := r.Status().Update(ctx, contactPoint); err != nil {
		log.FromContext(ctx).Error(err, "Failed to update status")
	}
}

// SetupWithManager sets up the controller with the Manager
func (r *ContactPointReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&monitoringv1alpha1.ContactPoint{}).
		Complete(r)
}
