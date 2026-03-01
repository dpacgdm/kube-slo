package controller

import (
	"context"
	"fmt"
	"time"

	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	slov1 "github.com/dpacgdm/kube-slo/api/v1"
	promv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
)

type ServiceSLOReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=slo.kubeslo.dev,resources=serviceslos,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=slo.kubeslo.dev,resources=serviceslos/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=monitoring.coreos.com,resources=prometheusrules,verbs=get;list;watch;create;update;patch;delete

func (r *ServiceSLOReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// 1. Fetch the ServiceSLO instance
	var slo slov1.ServiceSLO
	if err := r.Get(ctx, req.NamespacedName, &slo); err != nil {
		if errors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// 2. Generate the PromQL Error Budget Expression
	burnThreshold := 1 - (slo.Spec.Objective / 100)
	expr := fmt.Sprintf(`sum(rate(%s{%s}[%s])) / sum(rate(%s{%s}[%s])) > %f`,
		slo.Spec.Indicator.Metric, slo.Spec.Indicator.ErrorFilter, slo.Spec.Window,
		slo.Spec.Indicator.Metric, slo.Spec.Indicator.TotalFilter, slo.Spec.Window,
		burnThreshold)

	// Helper for pointer
	duration := promv1.Duration("5m")

	// 3. Construct the PrometheusRule object
	promRule := &promv1.PrometheusRule{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("%s-slo-rules", slo.Name),
			Namespace: slo.Namespace,
		},
		Spec: promv1.PrometheusRuleSpec{
			Groups: []promv1.RuleGroup{
				{
					Name: fmt.Sprintf("%s-slo", slo.Name),
					Rules: []promv1.Rule{
						{
							Alert: fmt.Sprintf("%s-SLOViolation", slo.Name),
							Expr:  intstr.FromString(expr),
							For:   &duration, // FIXED: Added address-of operator
							Labels: map[string]string{
								"severity": "critical",
								"service":  slo.Spec.Service,
							},
							Annotations: map[string]string{
								"summary": fmt.Sprintf("SLO violation for %s", slo.Spec.Service),
							},
						},
					},
				},
			},
		},
	}

	// Set OwnerReference
	ctrl.SetControllerReference(&slo, promRule, r.Scheme)

	// 4. Create or Update the PrometheusRule
	var existing promv1.PrometheusRule
	err := r.Get(ctx, client.ObjectKey{Name: promRule.Name, Namespace: promRule.Namespace}, &existing)
	if err != nil && errors.IsNotFound(err) {
		logger.Info("Creating new PrometheusRule", "Name", promRule.Name)
		if err := r.Create(ctx, promRule); err != nil {
			return ctrl.Result{}, err
		}
	} else if err == nil {
		existing.Spec = promRule.Spec
		logger.Info("Updating existing PrometheusRule", "Name", promRule.Name)
		if err := r.Update(ctx, &existing); err != nil {
			return ctrl.Result{}, err
		}
	}

	// 5. Update Status
	slo.Status.RulesGenerated = true
	slo.Status.LastReconciled = time.Now().Format(time.RFC3339)
	if err := r.Status().Update(ctx, &slo); err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{RequeueAfter: time.Minute * 5}, nil
}

func (r *ServiceSLOReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&slov1.ServiceSLO{}).
		Owns(&promv1.PrometheusRule{}).
		Complete(r)
}
