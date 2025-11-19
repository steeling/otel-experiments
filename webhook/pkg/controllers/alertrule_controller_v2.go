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
	alertRuleFinalizer = "monitoring.azure.com/alertrule-finalizer"
)

// AlertRuleReconcilerV2 reconciles AlertRule objects using provider abstraction
type AlertRuleReconcilerV2 struct {
	client.Client
	Scheme          *runtime.Scheme
	ProviderRegistry *providers.Registry
}

// +kubebuilder:rbac:groups=monitoring.azure.com,resources=alertrules,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=monitoring.azure.com,resources=alertrules/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=monitoring.azure.com,resources=alertrules/finalizers,verbs=update
// +kubebuilder:rbac:groups=monitoring.azure.com,resources=providers,verbs=get;list;watch

// Reconcile reconciles an AlertRule
func (r *AlertRuleReconcilerV2) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// Fetch the AlertRule
	var alertRule monitoringv1alpha1.AlertRule
	if err := r.Get(ctx, req.NamespacedName, &alertRule); err != nil {
		if errors.IsNotFound(err) {
			// Object not found, return
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// Handle deletion
	if !alertRule.ObjectMeta.DeletionTimestamp.IsZero() {
		return r.reconcileDelete(ctx, &alertRule)
	}

	// Add finalizer if not present
	if !controllerutil.ContainsFinalizer(&alertRule, alertRuleFinalizer) {
		controllerutil.AddFinalizer(&alertRule, alertRuleFinalizer)
		if err := r.Update(ctx, &alertRule); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Reconcile the alert rule
	logger.Info("Reconciling AlertRule", "name", alertRule.Name, "namespace", alertRule.Namespace)

	// Get the appropriate provider
	provider, err := r.getProviderForAlertRule(ctx, &alertRule)
	if err != nil {
		logger.Error(err, "Failed to get provider for AlertRule")
		r.updateStatus(ctx, &alertRule, "Failed", fmt.Sprintf("Provider error: %v", err))
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}

	// Check if provider supports alerting
	if !provider.Supports(providers.CapabilityAlerting) {
		err := fmt.Errorf("provider %s does not support alerting", provider.Name())
		logger.Error(err, "Provider does not support alerting")
		r.updateStatus(ctx, &alertRule, "Failed", err.Error())
		return ctrl.Result{}, err
	}

	// Get alerting provider interface
	alertingProvider, err := provider.GetAlertingProvider()
	if err != nil {
		logger.Error(err, "Failed to get alerting provider interface")
		r.updateStatus(ctx, &alertRule, "Failed", err.Error())
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}

	// Create or update alert rule in provider
	uid, err := r.syncAlertRuleToProvider(ctx, &alertRule, alertingProvider)
	if err != nil {
		logger.Error(err, "Failed to sync alert rule to provider")
		r.updateStatus(ctx, &alertRule, "Failed", err.Error())
		return ctrl.Result{RequeueAfter: 30 * time.Second}, err
	}

	// Update status
	alertRule.Status.GrafanaUID = uid
	alertRule.Status.Phase = "Active"
	alertRule.Status.LastEvaluated = metav1.Now()
	alertRule.Status.Message = ""

	if err := r.Status().Update(ctx, &alertRule); err != nil {
		logger.Error(err, "Failed to update AlertRule status")
		return ctrl.Result{}, err
	}

	logger.Info("Successfully reconciled AlertRule", "name", alertRule.Name, "providerUID", uid)

	// Requeue periodically to sync state
	return ctrl.Result{RequeueAfter: 5 * time.Minute}, nil
}

// reconcileDelete handles AlertRule deletion
func (r *AlertRuleReconcilerV2) reconcileDelete(ctx context.Context, alertRule *monitoringv1alpha1.AlertRule) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// Get the appropriate provider
	provider, err := r.getProviderForAlertRule(ctx, alertRule)
	if err != nil {
		logger.Error(err, "Failed to get provider for AlertRule deletion")
		// Continue with finalizer removal even if provider is not available
	} else {
		// Get alerting provider interface
		alertingProvider, err := provider.GetAlertingProvider()
		if err != nil {
			logger.Error(err, "Failed to get alerting provider interface")
		} else {
			// Delete from provider if UID exists
			if alertRule.Status.GrafanaUID != "" {
				if err := alertingProvider.DeleteAlertRule(ctx, alertRule.Status.GrafanaUID); err != nil {
					logger.Error(err, "Failed to delete alert rule from provider")
					// Continue with finalizer removal even if provider delete fails
				}
			}
		}
	}

	// Remove finalizer
	controllerutil.RemoveFinalizer(alertRule, alertRuleFinalizer)
	if err := r.Update(ctx, alertRule); err != nil {
		return ctrl.Result{}, err
	}

	logger.Info("Successfully deleted AlertRule", "name", alertRule.Name)
	return ctrl.Result{}, nil
}

// syncAlertRuleToProvider syncs the alert rule to the provider
func (r *AlertRuleReconcilerV2) syncAlertRuleToProvider(ctx context.Context, alertRule *monitoringv1alpha1.AlertRule, provider providers.AlertingProvider) (string, error) {
	// Check if this is an update or create
	if alertRule.Status.GrafanaUID != "" {
		// Update existing rule
		if err := provider.UpdateAlertRule(ctx, alertRule); err != nil {
			return "", err
		}
		return alertRule.Status.GrafanaUID, nil
	}

	// Create new rule
	return provider.CreateAlertRule(ctx, alertRule)
}

// getProviderForAlertRule retrieves the appropriate provider for an alert rule
func (r *AlertRuleReconcilerV2) getProviderForAlertRule(ctx context.Context, alertRule *monitoringv1alpha1.AlertRule) (providers.Provider, error) {
	// If alert rule specifies a provider, use it
	if alertRule.Spec.ProviderRef != nil && alertRule.Spec.ProviderRef.Name != "" {
		// Fetch the Provider CRD
		var providerCRD monitoringv1alpha1.Provider
		if err := r.Get(ctx, client.ObjectKey{
			Name:      alertRule.Spec.ProviderRef.Name,
			Namespace: alertRule.Namespace,
		}, &providerCRD); err != nil {
			return nil, fmt.Errorf("failed to get provider %s: %w", alertRule.Spec.ProviderRef.Name, err)
		}

		// Get provider from registry
		return r.ProviderRegistry.GetProvider(providerCRD.Name)
	}

	// Use default provider
	return r.ProviderRegistry.GetDefaultProvider()
}

// updateStatus updates the AlertRule status
func (r *AlertRuleReconcilerV2) updateStatus(ctx context.Context, alertRule *monitoringv1alpha1.AlertRule, phase, message string) {
	alertRule.Status.Phase = phase
	alertRule.Status.Message = message
	if err := r.Status().Update(ctx, alertRule); err != nil {
		log.FromContext(ctx).Error(err, "Failed to update status")
	}
}

// SetupWithManager sets up the controller with the Manager
func (r *AlertRuleReconcilerV2) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&monitoringv1alpha1.AlertRule{}).
		Complete(r)
}
