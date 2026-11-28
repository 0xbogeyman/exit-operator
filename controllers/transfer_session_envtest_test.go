package controllers

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/0xbogeyman/exit-operator/api/v1alpha1"
	"github.com/0xbogeyman/exit-operator/pkg/security"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
)

// TestTransferSessionControllerEnvtest exercises the real API server, CRD schemas,
// status subresource and controller watch/reconcile path. It is not an OpenShift E2E test.
func TestTransferSessionControllerEnvtest(t *testing.T) {
	ctrl.SetLogger(zap.New(zap.WriteTo(os.Stderr), zap.UseDevMode(true)))
	if os.Getenv("KUBEBUILDER_ASSETS") == "" {
		t.Skip("KUBEBUILDER_ASSETS is unset; run through make test to provision Kubernetes 1.34 envtest assets")
	}

	crdPath, err := filepath.Abs(filepath.Join("..", "config", "crd", "bases"))
	if err != nil {
		t.Fatalf("resolve CRD directory: %v", err)
	}
	testEnvironment := &envtest.Environment{CRDDirectoryPaths: []string{crdPath}}
	restConfig, err := testEnvironment.Start()
	if err != nil {
		t.Fatalf("start Kubernetes 1.34 envtest control plane: %v", err)
	}
	t.Cleanup(func() {
		if err := testEnvironment.Stop(); err != nil {
			t.Errorf("stop envtest control plane: %v", err)
		}
	})

	scheme := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatalf("register Kubernetes scheme: %v", err)
	}
	if err := v1alpha1.AddToScheme(scheme); err != nil {
		t.Fatalf("register Exit Operator scheme: %v", err)
	}
	apiClient, err := client.New(restConfig, client.Options{Scheme: scheme})
	if err != nil {
		t.Fatalf("create envtest API client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	namespace := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: security.RuntimeNamespace}}
	if err := apiClient.Create(ctx, namespace); err != nil {
		t.Fatalf("create runtime namespace: %v", err)
	}

	manager, err := ctrl.NewManager(restConfig, ctrl.Options{
		Scheme: scheme,
		Cache: cache.Options{
			DefaultNamespaces: map[string]cache.Config{security.RuntimeNamespace: {}},
		},
		Metrics:                metricsserver.Options{BindAddress: "0"},
		HealthProbeBindAddress: "0",
		LeaderElection:         false,
	})
	if err != nil {
		t.Fatalf("create envtest controller manager: %v", err)
	}
	reconciler := &TransferSessionReconciler{Client: manager.GetClient()}
	if err := reconciler.SetupWithManager(manager); err != nil {
		t.Fatalf("register TransferSession controller: %v", err)
	}

	managerContext, stopManager := context.WithCancel(context.Background())
	managerDone := make(chan error, 1)
	go func() { managerDone <- manager.Start(managerContext) }()
	t.Cleanup(func() {
		stopManager()
		select {
		case err := <-managerDone:
			if err != nil {
				t.Errorf("stop envtest controller manager: %v", err)
			}
		case <-time.After(10 * time.Second):
			t.Error("controller manager did not stop within 10 seconds")
		}
	})

	if !manager.GetCache().WaitForCacheSync(ctx) {
		t.Fatal("controller manager cache did not synchronize")
	}

	profile := testSecurityProfile()
	if err := apiClient.Create(ctx, profile); err != nil {
		t.Fatalf("create SecurityProfile: %v", err)
	}
	aligned := testTransferSession("4.21.24", "4.21.24")
	aligned.SetName("aligned-vm")
	if err := apiClient.Create(ctx, aligned); err != nil {
		t.Fatalf("create aligned TransferSession: %v", err)
	}
	observed, err := waitForEnvtestTransferStatus(ctx, apiClient,
		types.NamespacedName{Namespace: aligned.GetNamespace(), Name: aligned.GetName()},
		"PreflightPassed", conditionPreflightReady, "ChecksPassed")
	if err != nil {
		t.Fatalf("wait for aligned TransferSession preflight: %v", err)
	}
	assertCondition(t, observed, conditionPreflightReady, "True", "ChecksPassed")
	assertCondition(t, observed, conditionExecutionReady, "False", "ProviderAdapterPending")
	assertCondition(t, observed, conditionActivationReady, "False", "ExecutionNotImplemented")

	// This validates the 4.22 source-pair contract only; the manager runtime is Kubernetes 1.34.
	aligned422 := testTransferSession("4.22.9", "4.22.12")
	aligned422.SetName("aligned-422-vm")
	if err := apiClient.Create(ctx, aligned422); err != nil {
		t.Fatalf("create aligned OCP 4.22 TransferSession: %v", err)
	}
	observed, err = waitForEnvtestTransferStatus(ctx, apiClient,
		types.NamespacedName{Namespace: aligned422.GetNamespace(), Name: aligned422.GetName()},
		"PreflightPassed", conditionPreflightReady, "ChecksPassed")
	if err != nil {
		t.Fatalf("wait for aligned OCP 4.22 preflight: %v", err)
	}
	assertCondition(t, observed, conditionPreflightReady, "True", "ChecksPassed")
	assertCondition(t, observed, conditionExecutionReady, "False", "ProviderAdapterPending")
	assertCondition(t, observed, conditionActivationReady, "False", "ExecutionNotImplemented")

	crossMinor := testTransferSession("4.21.24", "4.22.9")
	crossMinor.SetName("cross-minor-vm")
	if err := apiClient.Create(ctx, crossMinor); err != nil {
		t.Fatalf("create cross-minor TransferSession: %v", err)
	}
	observed, err = waitForEnvtestTransferStatus(ctx, apiClient,
		types.NamespacedName{Namespace: crossMinor.GetNamespace(), Name: crossMinor.GetName()},
		"Blocked", conditionPreflightReady, "VirtualizationVersionMismatch")
	if err != nil {
		t.Fatalf("wait for cross-minor rejection: %v", err)
	}
	assertCondition(t, observed, conditionPreflightReady, "False", "VirtualizationVersionMismatch")

	crossMinorReverse := testTransferSession("4.22.9", "4.21.24")
	crossMinorReverse.SetName("cross-minor-reverse-vm")
	if err := apiClient.Create(ctx, crossMinorReverse); err != nil {
		t.Fatalf("create reverse cross-minor TransferSession: %v", err)
	}
	observed, err = waitForEnvtestTransferStatus(ctx, apiClient,
		types.NamespacedName{Namespace: crossMinorReverse.GetNamespace(), Name: crossMinorReverse.GetName()},
		"Blocked", conditionPreflightReady, "VirtualizationVersionMismatch")
	if err != nil {
		t.Fatalf("wait for reverse cross-minor rejection: %v", err)
	}
	assertCondition(t, observed, conditionPreflightReady, "False", "VirtualizationVersionMismatch")

	profileSpec, found, err := unstructured.NestedMap(profile.Object, "spec")
	if err != nil || !found {
		t.Fatalf("read SecurityProfile spec: found=%t err=%v", found, err)
	}
	profileSpec["requireAuditEvents"] = false
	if err := unstructured.SetNestedMap(profile.Object, profileSpec, "spec"); err != nil {
		t.Fatalf("update SecurityProfile spec: %v", err)
	}
	if err := apiClient.Update(ctx, profile); err != nil {
		t.Fatalf("update SecurityProfile: %v", err)
	}
	observed, err = waitForEnvtestTransferStatus(ctx, apiClient,
		types.NamespacedName{Namespace: aligned.GetNamespace(), Name: aligned.GetName()},
		"Blocked", conditionPreflightReady, "SecurityPreflightFailed")
	if err != nil {
		t.Fatalf("wait for SecurityProfile watch to requeue TransferSession: %v", err)
	}
	assertCondition(t, observed, conditionPreflightReady, "False", "SecurityPreflightFailed")
}

func waitForEnvtestTransferStatus(ctx context.Context, apiClient client.Client, key types.NamespacedName, expectedPhase, conditionType, expectedReason string) (*v1alpha1.TransferSessionResource, error) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	lastPhase := ""
	lastReason := ""
	lastFound := false
	lastGetError := ""
	for {
		observed := v1alpha1.NewTransferSessionResource()
		err := apiClient.Get(ctx, key, observed)
		if err == nil {
			lastFound = true
			lastGetError = ""
			phase, _, _ := unstructured.NestedString(observed.Object, "status", "phase")
			lastPhase = phase
			lastReason = envtestConditionReason(observed, conditionType)
			if phase == expectedPhase && lastReason == expectedReason {
				return observed, nil
			}
		} else if !apierrors.IsNotFound(err) {
			return nil, err
		} else {
			lastFound = false
			lastGetError = err.Error()
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("timed out waiting for phase %q and condition %s/%s (last phase=%q, reason=%q, object found=%t, last get error=%q): %w", expectedPhase, conditionType, expectedReason, lastPhase, lastReason, lastFound, lastGetError, ctx.Err())
		case <-ticker.C:
		}
	}
}

func envtestConditionReason(session *v1alpha1.TransferSessionResource, conditionType string) string {
	conditions, found, err := unstructured.NestedSlice(session.Object, "status", "conditions")
	if err != nil || !found {
		return ""
	}
	for _, raw := range conditions {
		condition, ok := raw.(map[string]interface{})
		if ok && condition["type"] == conditionType {
			reason, _ := condition["reason"].(string)
			return reason
		}
	}
	return ""
}
