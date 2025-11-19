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
	"github.com/your-org/azure-otel/webhook/pkg/alerting"
)

const (
	alertRuleFinalizer = "monitoring.azure.com/alertrule-finalizer"
)

// AlertRuleReconciler reconciles AlertRule objects
type AlertRuleReconciler struct {
	client.Client
	Scheme        *runtime.Scheme
	GrafanaClient *alerting.GrafanaClient
}

// +kubebuilder:rbac:groups=monitoring.azure.com,resources=alertrules,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=monitoring.azure.com,resources=alertrules/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=monitoring.azure.com,resources=alertrules/finalizers,verbs=update

// Reconcile reconciles an AlertRule
func (r *AlertRuleReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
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

	// Convert CRD to Grafana format
	grafanaRule, err := alerting.ConvertAlertRuleCRDToGrafana(&alertRule)
	if err != nil {
		logger.Error(err, "Failed to convert AlertRule to Grafana format")
		r.updateStatus(ctx, &alertRule, "Failed", err.Error())
		return ctrl.Result{}, err
	}

	// Create or update in Grafana
	uid, err := r.GrafanaClient.CreateOrUpdateAlertRule(ctx, grafanaRule)
	if err != nil {
		logger.Error(err, "Failed to create/update alert rule in Grafana")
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

	logger.Info("Successfully reconciled AlertRule", "name", alertRule.Name, "grafanaUID", uid)

	// Requeue periodically to sync state
	return ctrl.Result{RequeueAfter: 5 * time.Minute}, nil
}

// reconcileDelete handles AlertRule deletion
func (r *AlertRuleReconciler) reconcileDelete(ctx context.Context, alertRule *monitoringv1alpha1.AlertRule) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// Delete from Grafana if UID exists
	if alertRule.Status.GrafanaUID != "" {
		if err := r.GrafanaClient.DeleteAlertRule(ctx, alertRule.Status.GrafanaUID); err != nil {
			logger.Error(err, "Failed to delete alert rule from Grafana")
			// Continue with finalizer removal even if Grafana delete fails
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

// updateStatus updates the AlertRule status
func (r *AlertRuleReconciler) updateStatus(ctx context.Context, alertRule *monitoringv1alpha1.AlertRule, phase, message string) {
	alertRule.Status.Phase = phase
	alertRule.Status.Message = message
	if err := r.Status().Update(ctx, alertRule); err != nil {
		log.FromContext(ctx).Error(err, "Failed to update status")
	}
}

// SetupWithManager sets up the controller with the Manager
func (r *AlertRuleReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&monitoringv1alpha1.AlertRule{}).
		Complete(r)
}
