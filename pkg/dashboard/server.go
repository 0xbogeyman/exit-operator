// Package dashboard serves the authenticated, read-only operator dashboard API and UI.
package dashboard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/0xbogeyman/exit-operator/api/v1alpha1"
	"github.com/0xbogeyman/exit-operator/pkg/providers"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type Server struct {
	ClientForToken func(string) (client.Client, error)
	Address        string
	Namespace      string
}

func (s *Server) NeedLeaderElection() bool { return false }

func (s *Server) Start(ctx context.Context) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleDashboard)
	mux.HandleFunc("/api/v1/overview", s.handleOverview)
	mux.HandleFunc("/api/v1/transfer-sessions", s.handleTransferSessions)
	mux.HandleFunc("/api/v1/security-profiles", s.handleSecurityProfiles)
	mux.HandleFunc("/api/v1/providers", s.handleProviders)

	httpServer := &http.Server{
		Addr:              s.Address,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdownContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownContext)
	}()

	err := httpServer.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (s *Server) handleDashboard(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet || request.URL.Path != "/" {
		http.NotFound(writer, request)
		return
	}
	writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	writer.Header().Set("Cache-Control", "no-store")
	_, _ = writer.Write(dashboardHTML)
}

func (s *Server) handleOverview(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		writeMethodNotAllowed(writer)
		return
	}
	kubeClient, ok := s.requestClient(writer, request)
	if !ok {
		return
	}
	sessions, err := s.listSessions(request.Context(), kubeClient)
	if err != nil {
		writeAPIError(writer, err)
		return
	}
	profiles, err := s.listSecurityProfiles(request.Context(), kubeClient)
	if err != nil {
		writeAPIError(writer, err)
		return
	}
	writeJSON(writer, map[string]interface{}{
		"generatedAt":      time.Now().UTC(),
		"totalSessions":    len(sessions),
		"preflightPassed":  countPhase(sessions, "PreflightPassed"),
		"blocked":          countPhase(sessions, "Blocked"),
		"securityProfiles": len(profiles),
		"executionReady":   0,
		"activationReady":  0,
		"actionsSupported": false,
		"evidenceBoundary": "read-only preflight and status observation; migration execution and activation are not implemented",
	})
}

func (s *Server) handleTransferSessions(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		writeMethodNotAllowed(writer)
		return
	}
	kubeClient, ok := s.requestClient(writer, request)
	if !ok {
		return
	}
	sessions, err := s.listSessions(request.Context(), kubeClient)
	if err != nil {
		writeAPIError(writer, err)
		return
	}
	writeJSON(writer, map[string]interface{}{"items": sessions})
}

func (s *Server) handleSecurityProfiles(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		writeMethodNotAllowed(writer)
		return
	}
	kubeClient, ok := s.requestClient(writer, request)
	if !ok {
		return
	}
	profiles, err := s.listSecurityProfiles(request.Context(), kubeClient)
	if err != nil {
		writeAPIError(writer, err)
		return
	}
	writeJSON(writer, map[string]interface{}{"items": profiles})
}

func (s *Server) handleProviders(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		writeMethodNotAllowed(writer)
		return
	}
	kubeClient, ok := s.requestClient(writer, request)
	if !ok {
		return
	}
	if _, err := s.listSessions(request.Context(), kubeClient); err != nil {
		writeAPIError(writer, err)
		return
	}
	items := make([]map[string]interface{}, 0)
	for _, pathway := range providers.All() {
		items = append(items, map[string]interface{}{
			"id":           pathway.ID,
			"name":         pathway.Name,
			"kind":         string(pathway.Kind),
			"controlPlane": pathway.ControlPlane,
			"diskFormats":  pathway.DiskFormats,
			"stages":       pathway.Stages,
			"implemented":  false,
			"status":       "pathway-only",
		})
	}
	writeJSON(writer, map[string]interface{}{"items": items})
}

func (s *Server) requestClient(writer http.ResponseWriter, request *http.Request) (client.Client, bool) {
	scheme, token, found := strings.Cut(request.Header.Get("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
		http.Error(writer, "an OpenShift or Kubernetes bearer token is required", http.StatusUnauthorized)
		return nil, false
	}
	if s.ClientForToken == nil {
		http.Error(writer, "dashboard Kubernetes client is not configured", http.StatusServiceUnavailable)
		return nil, false
	}
	kubeClient, err := s.ClientForToken(strings.TrimSpace(token))
	if err != nil {
		http.Error(writer, "could not create an authenticated Kubernetes client", http.StatusServiceUnavailable)
		return nil, false
	}
	return kubeClient, true
}

func (s *Server) listSessions(ctx context.Context, kubeClient client.Client) ([]map[string]interface{}, error) {
	list := v1alpha1.NewTransferSessionResourceList()
	if err := kubeClient.List(ctx, list, client.InNamespace(s.Namespace)); err != nil {
		return nil, fmt.Errorf("list TransferSessions: %w", err)
	}
	items := make([]map[string]interface{}, 0, len(list.Items))
	for index := range list.Items {
		item := &list.Items[index]
		spec, _, _ := unstructured.NestedMap(item.Object, "spec")
		status, _, _ := unstructured.NestedMap(item.Object, "status")
		view := map[string]interface{}{
			"name":                        item.GetName(),
			"namespace":                   item.GetNamespace(),
			"createdAt":                   item.GetCreationTimestamp().Time,
			"sourceProvider":              valueString(spec, "sourceProvider"),
			"sourceVersion":               valueString(spec, "sourceVersion"),
			"containsVirtualMachines":     valueBool(spec, "containsVirtualMachines"),
			"sourceVirtualizationVersion": valueString(spec, "sourceVirtualizationVersion"),
			"destinationProvider":         valueString(spec, "destinationProvider"),
			"destinationVersion":          valueString(spec, "destinationVersion"),
			"securityProfile":             valueString(spec, "securityProfile"),
			"approved":                    valueBool(spec, "approved"),
			"phase":                       valueString(status, "phase"),
		}
		if conditions, found, _ := unstructured.NestedSlice(status, "conditions"); found {
			view["conditions"] = conditions
		}
		items = append(items, view)
	}
	return items, nil
}

func (s *Server) listSecurityProfiles(ctx context.Context, kubeClient client.Client) ([]map[string]interface{}, error) {
	profiles := v1alpha1.NewSecurityProfileResourceList()
	if err := kubeClient.List(ctx, profiles, client.InNamespace(s.Namespace)); err != nil {
		return nil, fmt.Errorf("list SecurityProfiles: %w", err)
	}
	items := make([]map[string]interface{}, 0, len(profiles.Items))
	for index := range profiles.Items {
		profile := &profiles.Items[index]
		spec, _, _ := unstructured.NestedMap(profile.Object, "spec")
		allowedNamespaces, _, _ := unstructured.NestedStringSlice(spec, "allowedNamespaces")
		items = append(items, map[string]interface{}{
			"name":                            profile.GetName(),
			"namespace":                       profile.GetNamespace(),
			"createdAt":                       profile.GetCreationTimestamp().Time,
			"allowedNamespaces":               allowedNamespaces,
			"requireRestrictedPodSecurity":    valueBool(spec, "requireRestrictedPodSecurity"),
			"requireDefaultDenyNetworkPolicy": valueBool(spec, "requireDefaultDenyNetworkPolicy"),
			"requireCredentialRedaction":      valueBool(spec, "requireCredentialRedaction"),
			"requireAuditEvents":              valueBool(spec, "requireAuditEvents"),
		})
	}
	return items, nil
}

func valueString(values map[string]interface{}, field string) string {
	value, _, _ := unstructured.NestedString(values, field)
	return value
}

func valueBool(values map[string]interface{}, field string) bool {
	value, _, _ := unstructured.NestedBool(values, field)
	return value
}

func countPhase(items []map[string]interface{}, phase string) int {
	count := 0
	for _, item := range items {
		if item["phase"] == phase {
			count++
		}
	}
	return count
}

func writeJSON(writer http.ResponseWriter, value interface{}) {
	writer.Header().Set("Content-Type", "application/json")
	writer.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(writer).Encode(value)
}

func writeMethodNotAllowed(writer http.ResponseWriter) {
	writer.Header().Set("Allow", http.MethodGet)
	http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
}

func writeAPIError(writer http.ResponseWriter, err error) {
	switch {
	case apierrors.IsUnauthorized(err):
		http.Error(writer, "Kubernetes rejected the supplied bearer token", http.StatusUnauthorized)
	case apierrors.IsForbidden(err):
		http.Error(writer, "the authenticated user is not authorized to view this resource", http.StatusForbidden)
	default:
		http.Error(writer, "Kubernetes API request failed", http.StatusBadGateway)
	}
}
