package controllers

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/0xbogeyman/exit-operator/api/v1alpha1"
	"github.com/0xbogeyman/exit-operator/pkg/migration"
	"github.com/0xbogeyman/exit-operator/pkg/ocp"
	"github.com/0xbogeyman/exit-operator/pkg/providers"
	"github.com/0xbogeyman/exit-operator/pkg/security"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

const (
	conditionPreflightReady  = "PreflightReady"
	conditionExecutionReady  = "ExecutionReady"
	conditionActivationReady = "ActivationReady"
)

type TransferSessionReconciler struct {
	client.Client
}

type preflightEvaluation struct {
	Passed  bool
	Reason  string
	Message string
}

type transferSessionStatus struct {
	Phase              string             `json:"phase"`
	ObservedGeneration int64              `json:"observedGeneration"`
	Conditions         []metav1.Condition `json:"conditions"`
}

func (r *TransferSessionReconciler) Reconcile(ctx context.Context, request reconcile.Request) (reconcile.Result, error) {
	session := v1alpha1.NewTransferSessionResource()
	if err := r.Get(ctx, request.NamespacedName, session); err != nil {
		if apierrors.IsNotFound(err) {
			return reconcile.Result{}, nil
		}
		return reconcile.Result{}, err
	}

	evaluation := r.evaluatePreflight(ctx, session)
	if err := r.writeStatus(ctx, session, evaluation); err != nil {
		return reconcile.Result{}, err
	}
	return reconcile.Result{}, nil
}

func (r *TransferSessionReconciler) evaluatePreflight(ctx context.Context, session *v1alpha1.TransferSessionResource) preflightEvaluation {
	sourceProvider, err := requiredSpecString(session, "sourceProvider")
	if err != nil {
		return blocked("InvalidSpec", err.Error())
	}
	if sourceProvider != migration.RequiredSourceProvider {
		return blocked("UnsupportedSourceProvider", "spec.sourceProvider must be openshift-kubernetes")
	}

	sourceVersion, err := requiredSpecString(session, "sourceVersion")
	if err != nil {
		return blocked("InvalidSpec", err.Error())
	}
	if err := ocp.ValidateVersion(sourceVersion); err != nil {
		return blocked("UnsupportedSourceVersion", err.Error())
	}

	destinationProvider, err := requiredSpecString(session, "destinationProvider")
	if err != nil {
		return blocked("InvalidSpec", err.Error())
	}
	if _, err := providers.Lookup(destinationProvider); err != nil {
		return blocked("UnsupportedDestination", err.Error())
	}

	containsVMs, found, err := unstructured.NestedBool(session.Object, "spec", "containsVirtualMachines")
	if err != nil {
		return blocked("InvalidSpec", "spec.containsVirtualMachines must be a boolean")
	}
	if !found {
		containsVMs = false
	}
	virtualizationVersion, virtualizationVersionFound, err := unstructured.NestedString(session.Object, "spec", "sourceVirtualizationVersion")
	if err != nil {
		return blocked("InvalidSpec", "spec.sourceVirtualizationVersion must be a string")
	}
	if containsVMs || (virtualizationVersionFound && virtualizationVersion != "") {
		if err := ocp.ValidateVirtualizationAlignment(sourceVersion, virtualizationVersion); err != nil {
			return blocked("VirtualizationVersionMismatch", err.Error())
		}
	}

	profileName, err := requiredSpecString(session, "securityProfile")
	if err != nil {
		return blocked("InvalidSpec", err.Error())
	}
	profileResource := v1alpha1.NewSecurityProfileResource()
	profileKey := types.NamespacedName{Namespace: session.GetNamespace(), Name: profileName}
	if err := r.Get(ctx, profileKey, profileResource); err != nil {
		if apierrors.IsNotFound(err) {
			return blocked("SecurityProfileNotFound", fmt.Sprintf("SecurityProfile %q was not found in namespace %q", profileName, session.GetNamespace()))
		}
		return blocked("SecurityProfileReadFailed", "the referenced SecurityProfile could not be read")
	}

	profileSpec, found, err := unstructured.NestedMap(profileResource.Object, "spec")
	if err != nil || !found {
		return blocked("SecurityProfileInvalid", "the referenced SecurityProfile has no valid spec")
	}
	var profile v1alpha1.SecurityProfile
	if err := runtime.DefaultUnstructuredConverter.FromUnstructured(profileSpec, &profile); err != nil {
		return blocked("SecurityProfileInvalid", "the referenced SecurityProfile spec could not be decoded")
	}
	profile.Name = profileResource.GetName()
	profile.Namespace = profileResource.GetNamespace()

	if len(profile.AllowedNamespaces) == 0 {
		return blocked("NamespaceAllowlistRequired", "SecurityProfile.spec.allowedNamespaces must explicitly allow the TransferSession namespace")
	}
	allowed := false
	for _, namespace := range profile.AllowedNamespaces {
		if namespace == session.GetNamespace() {
			allowed = true
			break
		}
	}
	if !allowed {
		return blocked("NamespaceNotAllowed", fmt.Sprintf("SecurityProfile %q does not allow namespace %q", profileName, session.GetNamespace()))
	}
	if err := security.Preflight(profile); err != nil {
		return blocked("SecurityPreflightFailed", err.Error())
	}

	return preflightEvaluation{
		Passed:  true,
		Reason:  "ChecksPassed",
		Message: "Source, destination and SecurityProfile preflight contracts passed. No provider migration was started.",
	}
}

func (r *TransferSessionReconciler) writeStatus(ctx context.Context, session *v1alpha1.TransferSessionResource, evaluation preflightEvaluation) error {
	conditions := currentConditions(session)
	generation := session.GetGeneration()

	preflightStatus := metav1.ConditionFalse
	phase := "Blocked"
	if evaluation.Passed {
		preflightStatus = metav1.ConditionTrue
		phase = "PreflightPassed"
	}
	meta.SetStatusCondition(&conditions, metav1.Condition{
		Type: conditionPreflightReady, Status: preflightStatus,
		ObservedGeneration: generation, Reason: evaluation.Reason, Message: evaluation.Message,
	})

	executionReason := "PreflightBlocked"
	executionMessage := "Provider execution is unavailable while preflight is blocked."
	activationReason := "PreflightBlocked"
	activationMessage := "Activation is blocked until provider execution, destination readiness and explicit approval are implemented."
	if evaluation.Passed {
		executionReason = "ProviderAdapterPending"
		executionMessage = "Preflight passed, but destination provider adapters are not implemented; no migration has been started."
		activationReason = "ExecutionNotImplemented"
		activationMessage = "Activation remains disabled. Provider execution, destination readiness and explicit activation controls are not implemented."
	}
	meta.SetStatusCondition(&conditions, metav1.Condition{
		Type: conditionExecutionReady, Status: metav1.ConditionFalse,
		ObservedGeneration: generation, Reason: executionReason, Message: executionMessage,
	})
	meta.SetStatusCondition(&conditions, metav1.Condition{
		Type: conditionActivationReady, Status: metav1.ConditionFalse,
		ObservedGeneration: generation, Reason: activationReason, Message: activationMessage,
	})

	statusMap, err := runtime.DefaultUnstructuredConverter.ToUnstructured(&transferSessionStatus{
		Phase: phase, ObservedGeneration: generation, Conditions: conditions,
	})
	if err != nil {
		return fmt.Errorf("encode TransferSession status: %w", err)
	}
	if reflect.DeepEqual(session.Object["status"], statusMap) {
		return nil
	}
	session.Object["status"] = statusMap
	return r.Status().Update(ctx, session)
}

func currentConditions(session *v1alpha1.TransferSessionResource) []metav1.Condition {
	rawConditions, found, err := unstructured.NestedSlice(session.Object, "status", "conditions")
	if err != nil || !found {
		return nil
	}
	conditions := make([]metav1.Condition, 0, len(rawConditions))
	for _, raw := range rawConditions {
		entry, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		var condition metav1.Condition
		if err := runtime.DefaultUnstructuredConverter.FromUnstructured(entry, &condition); err == nil && condition.Type != "" {
			conditions = append(conditions, condition)
		}
	}
	return conditions
}

func requiredSpecString(session *v1alpha1.TransferSessionResource, field string) (string, error) {
	value, found, err := unstructured.NestedString(session.Object, "spec", field)
	if err != nil {
		return "", fmt.Errorf("spec.%s must be a string", field)
	}
	if !found || strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("spec.%s is required", field)
	}
	return value, nil
}

func blocked(reason, message string) preflightEvaluation {
	return preflightEvaluation{Passed: false, Reason: reason, Message: message}
}

func (r *TransferSessionReconciler) requestsForProfile(ctx context.Context, object client.Object) []reconcile.Request {
	sessions := v1alpha1.NewTransferSessionResourceList()
	if err := r.List(ctx, sessions, client.InNamespace(object.GetNamespace())); err != nil {
		log.FromContext(ctx).Error(err, "list TransferSessions after SecurityProfile change", "namespace", object.GetNamespace())
		return nil
	}

	requests := make([]reconcile.Request, 0)
	for index := range sessions.Items {
		session := &sessions.Items[index]
		profileName, found, err := unstructured.NestedString(session.Object, "spec", "securityProfile")
		if err != nil || !found || profileName != object.GetName() {
			continue
		}
		requests = append(requests, reconcile.Request{
			NamespacedName: types.NamespacedName{Namespace: session.GetNamespace(), Name: session.GetName()},
		})
	}
	return requests
}

func (r *TransferSessionReconciler) SetupWithManager(manager ctrl.Manager) error {
	session := v1alpha1.NewTransferSessionResource()
	profile := v1alpha1.NewSecurityProfileResource()
	return ctrl.NewControllerManagedBy(manager).
		For(session).
		Watches(profile, handler.EnqueueRequestsFromMapFunc(r.requestsForProfile)).
		Complete(r)
}
