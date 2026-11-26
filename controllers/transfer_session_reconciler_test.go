package controllers

import (
	"context"
	"testing"

	"github.com/0xbogeyman/exit-operator/api/v1alpha1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

func TestTransferSessionReconcilerReportsPreflightWithoutClaimingExecution(t *testing.T) {
	session := testTransferSession("4.21.24", "4.21.24")
	profile := testSecurityProfile()
	kubeClient := testReconcilerClient(t, session, profile)
	reconciler := &TransferSessionReconciler{Client: kubeClient}

	_, err := reconciler.Reconcile(context.Background(), reconcile.Request{
		NamespacedName: types.NamespacedName{Namespace: session.GetNamespace(), Name: session.GetName()},
	})
	if err != nil {
		t.Fatalf("reconcile TransferSession: %v", err)
	}

	observed := v1alpha1.NewTransferSessionResource()
	if err := kubeClient.Get(context.Background(), types.NamespacedName{Namespace: session.GetNamespace(), Name: session.GetName()}, observed); err != nil {
		t.Fatalf("read reconciled TransferSession: %v", err)
	}
	phase, found, err := unstructured.NestedString(observed.Object, "status", "phase")
	if err != nil || !found || phase != "PreflightPassed" {
		t.Fatalf("expected PreflightPassed phase, got %q (found=%t, err=%v)", phase, found, err)
	}
	assertCondition(t, observed, conditionPreflightReady, "True", "ChecksPassed")
	assertCondition(t, observed, conditionExecutionReady, "False", "ProviderAdapterPending")
	assertCondition(t, observed, conditionActivationReady, "False", "ExecutionNotImplemented")
}

func TestTransferSessionReconcilerBlocksCrossMinorVirtualization(t *testing.T) {
	session := testTransferSession("4.21.24", "4.22.9")
	profile := testSecurityProfile()
	kubeClient := testReconcilerClient(t, session, profile)
	reconciler := &TransferSessionReconciler{Client: kubeClient}

	_, err := reconciler.Reconcile(context.Background(), reconcile.Request{
		NamespacedName: types.NamespacedName{Namespace: session.GetNamespace(), Name: session.GetName()},
	})
	if err != nil {
		t.Fatalf("reconcile TransferSession: %v", err)
	}

	observed := v1alpha1.NewTransferSessionResource()
	if err := kubeClient.Get(context.Background(), types.NamespacedName{Namespace: session.GetNamespace(), Name: session.GetName()}, observed); err != nil {
		t.Fatalf("read reconciled TransferSession: %v", err)
	}
	phase, _, _ := unstructured.NestedString(observed.Object, "status", "phase")
	if phase != "Blocked" {
		t.Fatalf("expected Blocked phase for cross-minor OCP/Virtualization pair, got %q", phase)
	}
	assertCondition(t, observed, conditionPreflightReady, "False", "VirtualizationVersionMismatch")
}

func TestTransferSessionReconcilerBlocksMissingSecurityProfile(t *testing.T) {
	session := testTransferSession("4.22.9", "4.22.9")
	kubeClient := testReconcilerClient(t, session)
	reconciler := &TransferSessionReconciler{Client: kubeClient}

	_, err := reconciler.Reconcile(context.Background(), reconcile.Request{
		NamespacedName: types.NamespacedName{Namespace: session.GetNamespace(), Name: session.GetName()},
	})
	if err != nil {
		t.Fatalf("reconcile TransferSession: %v", err)
	}

	observed := v1alpha1.NewTransferSessionResource()
	if err := kubeClient.Get(context.Background(), types.NamespacedName{Namespace: session.GetNamespace(), Name: session.GetName()}, observed); err != nil {
		t.Fatalf("read reconciled TransferSession: %v", err)
	}
	assertCondition(t, observed, conditionPreflightReady, "False", "SecurityProfileNotFound")
}

func testReconcilerClient(t *testing.T, objects ...client.Object) client.Client {
	t.Helper()
	scheme := runtime.NewScheme()
	if err := v1alpha1.AddToScheme(scheme); err != nil {
		t.Fatalf("register Exit Operator scheme: %v", err)
	}
	builder := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objects...)
	if len(objects) > 0 {
		builder = builder.WithStatusSubresource(objects[0])
	}
	return builder.Build()
}

func testTransferSession(sourceVersion, virtualizationVersion string) *v1alpha1.TransferSessionResource {
	session := v1alpha1.NewTransferSessionResource()
	session.SetName("vm-exit")
	session.SetNamespace("exit-operator-system")
	session.Object["spec"] = map[string]interface{}{
		"sourceProvider":               "openshift-kubernetes",
		"sourceVersion":                sourceVersion,
		"containsVirtualMachines":      true,
		"sourceVirtualizationVersion": virtualizationVersion,
		"destinationProvider":          "proxmox",
		"securityProfile":              "default",
		"approved":                     true,
	}
	return session
}

func testSecurityProfile() *v1alpha1.SecurityProfileResource {
	profile := v1alpha1.NewSecurityProfileResource()
	profile.SetName("default")
	profile.SetNamespace("exit-operator-system")
	profile.Object["spec"] = map[string]interface{}{
		"operatorServiceAccount":          "exit-operator-controller-manager",
		"allowedNamespaces":               []interface{}{"exit-operator-system"},
		"providerSecretRefs":               []interface{}{"provider-credentials"},
		"requireRestrictedPodSecurity":    true,
		"requireDefaultDenyNetworkPolicy": true,
		"requireCredentialRedaction":      true,
		"requireAuditEvents":              true,
	}
	return profile
}

func assertCondition(t *testing.T, session *v1alpha1.TransferSessionResource, conditionType, status, reason string) {
	t.Helper()
	conditions, found, err := unstructured.NestedSlice(session.Object, "status", "conditions")
	if err != nil || !found {
		t.Fatalf("status.conditions missing: found=%t err=%v", found, err)
	}
	for _, raw := range conditions {
		condition, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		if condition["type"] == conditionType {
			if condition["status"] != status || condition["reason"] != reason {
				t.Fatalf("condition %s = status %v reason %v; expected %s/%s", conditionType, condition["status"], condition["reason"], status, reason)
			}
			return
		}
	}
	t.Fatalf("condition %s not found", conditionType)
}
