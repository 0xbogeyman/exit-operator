package dashboard

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/0xbogeyman/exit-operator/api/v1alpha1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestReadOnlyDashboardAPI(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := v1alpha1.AddToScheme(scheme); err != nil {
		t.Fatalf("add scheme: %v", err)
	}
	session := v1alpha1.NewTransferSessionResource()
	session.SetNamespace("exit-operator-system")
	session.SetName("demo")
	session.Object["spec"] = map[string]interface{}{
		"sourceProvider":      "openshift-kubernetes",
		"sourceVersion":       "4.21.9",
		"destinationProvider": "vmware-vsphere",
		"destinationVersion":  "8.0.3",
		"securityProfile":     "default",
		"approved":            false,
	}
	session.Object["status"] = map[string]interface{}{
		"phase": "PreflightPassed",
		"conditions": []interface{}{
			map[string]interface{}{"type": "PreflightReady", "status": "True"},
		},
	}
	profile := v1alpha1.NewSecurityProfileResource()
	profile.SetNamespace("exit-operator-system")
	profile.SetName("default")
	profile.Object["spec"] = map[string]interface{}{
		"allowedNamespaces":               []interface{}{"exit-operator-system"},
		"requireRestrictedPodSecurity":    true,
		"requireDefaultDenyNetworkPolicy": true,
		"requireCredentialRedaction":      true,
		"requireAuditEvents":              true,
		"credentialReference":             "must-not-be-returned",
	}
	kubeClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(session.DeepCopy(), profile.DeepCopy()).Build()
	server := &Server{
		Namespace: "exit-operator-system",
		ClientForToken: func(token string) (client.Client, error) {
			if token != "test-token" {
				t.Fatalf("unexpected token %q", token)
			}
			return kubeClient, nil
		},
	}

	t.Run("overview", func(t *testing.T) {
		request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/overview", nil)
		request.Header.Set("Authorization", "Bearer test-token")
		recorder := httptest.NewRecorder()
		server.handleOverview(recorder, request)
		if recorder.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", recorder.Code)
		}
		body := recorder.Body.String()
		for _, expected := range []string{"\"totalSessions\":1", "\"preflightPassed\":1", "\"actionsSupported\":false"} {
			if !strings.Contains(body, expected) {
				t.Fatalf("response missing %s: %s", expected, body)
			}
		}
	})

	t.Run("transfer sessions", func(t *testing.T) {
		request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/transfer-sessions", nil)
		request.Header.Set("Authorization", "Bearer test-token")
		recorder := httptest.NewRecorder()
		server.handleTransferSessions(recorder, request)
		body := recorder.Body.String()
		if recorder.Code != http.StatusOK || !strings.Contains(body, "\"name\":\"demo\"") ||
			!strings.Contains(body, "\"destinationVersion\":\"8.0.3\"") ||
			!strings.Contains(body, "\"createdAt\"") {
			t.Fatalf("unexpected response: %d %s", recorder.Code, body)
		}
	})

	t.Run("security profiles are whitelisted", func(t *testing.T) {
		request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/security-profiles", nil)
		request.Header.Set("Authorization", "Bearer test-token")
		recorder := httptest.NewRecorder()
		server.handleSecurityProfiles(recorder, request)
		body := recorder.Body.String()
		if recorder.Code != http.StatusOK || !strings.Contains(body, "exit-operator-system") {
			t.Fatalf("unexpected response: %d %s", recorder.Code, body)
		}
		if strings.Contains(body, "must-not-be-returned") {
			t.Fatalf("response exposed an unapproved SecurityProfile field: %s", body)
		}
	})

	t.Run("API requires a bearer token", func(t *testing.T) {
		request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/overview", nil)
		recorder := httptest.NewRecorder()
		server.handleOverview(recorder, request)
		if recorder.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", recorder.Code)
		}
	})
	t.Run("providers", func(t *testing.T) {
		request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/providers", nil)
		request.Header.Set("Authorization", "Bearer test-token")
		recorder := httptest.NewRecorder()
		server.handleProviders(recorder, request)
		if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "\"status\":\"pathway-only\"") {
			t.Fatalf("unexpected response: %d %s", recorder.Code, recorder.Body.String())
		}
	})

	t.Run("mutation is not accepted", func(t *testing.T) {
		request := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/v1/overview", nil)
		recorder := httptest.NewRecorder()
		server.handleOverview(recorder, request)
		if recorder.Code != http.StatusMethodNotAllowed {
			t.Fatalf("expected 405, got %d", recorder.Code)
		}
	})
}

func TestDashboardPlanWorkspaceControlsArePresent(t *testing.T) {
	for _, control := range []string{`id="planSearch"`, `id="phaseFilter"`, `id="exportPlans"`, `id="recentSessions"`, `id="phaseBreakdown"`, `id="sessionDetails"`} {
		if !bytes.Contains(dashboardHTML, []byte(control)) {
			t.Errorf("dashboard asset is missing %s", control)
		}
	}
	if !bytes.Contains(dashboardHTML, []byte("Disconnected. Token and displayed cluster data cleared.")) {
		t.Fatal("disconnect action must clear displayed cluster data")
	}
}

func TestDashboardAssetIsSynchronized(t *testing.T) {
	uiSource, err := os.ReadFile("../../ui/dashboard.html")
	if err != nil {
		t.Fatalf("read UI dashboard source: %v", err)
	}
	if !bytes.Equal(uiSource, dashboardHTML) {
		t.Fatal("ui/dashboard.html differs from the embedded dashboard asset")
	}
	if bytes.Contains(dashboardHTML, []byte(`\n`)) {
		t.Fatal("dashboard HTML contains a literal escaped newline that can break its JavaScript")
	}
}
