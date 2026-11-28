// Package dashboard serves the read-only operator dashboard API and UI.
package dashboard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/0xbogeyman/exit-operator/api/v1alpha1"
	"github.com/0xbogeyman/exit-operator/pkg/providers"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type Server struct {
	Client    client.Client
	Address   string
	Namespace string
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
	sessions, err := s.listSessions(request.Context())
	if err != nil {
		writeServerError(writer, err)
		return
	}
	response := map[string]interface{}{
		"generatedAt":      time.Now().UTC(),
		"totalSessions":    len(sessions),
		"preflightPassed":  countPhase(sessions, "PreflightPassed"),
		"blocked":          countPhase(sessions, "Blocked"),
		"executionReady":   0,
		"activationReady":  0,
		"actionsSupported": false,
		"evidenceBoundary": "read-only preflight and status observation; migration execution and activation are not implemented",
	}
	writeJSON(writer, response)
}

func (s *Server) handleTransferSessions(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		writeMethodNotAllowed(writer)
		return
	}
	sessions, err := s.listSessions(request.Context())
	if err != nil {
		writeServerError(writer, err)
		return
	}
	writeJSON(writer, map[string]interface{}{"items": sessions})
}

func (s *Server) handleSecurityProfiles(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		writeMethodNotAllowed(writer)
		return
	}
	profiles := v1alpha1.NewSecurityProfileResourceList()
	if err := s.Client.List(request.Context(), profiles, client.InNamespace(s.Namespace)); err != nil {
		writeServerError(writer, fmt.Errorf("list SecurityProfiles: %w", err))
		return
	}
	items := make([]map[string]interface{}, 0, len(profiles.Items))
	for index := range profiles.Items {
		profile := &profiles.Items[index]
		spec, _, _ := unstructured.NestedMap(profile.Object, "spec")
		allowedNamespaces, _, _ := unstructured.NestedStringSlice(spec, "allowedNamespaces")
		items = append(items, map[string]interface{}{
			"name": profile.GetName(),
			"namespace": profile.GetNamespace(),
			"createdAt": profile.GetCreationTimestamp().Time,
			"allowedNamespaces": allowedNamespaces,
			"requireRestrictedPodSecurity": valueBool(spec, "requireRestrictedPodSecurity"),
			"requireDefaultDenyNetworkPolicy": valueBool(spec, "requireDefaultDenyNetworkPolicy"),
			"requireCredentialRedaction": valueBool(spec, "requireCredentialRedaction"),
			"requireAuditEvents": valueBool(spec, "requireAuditEvents"),
		})
	}
	writeJSON(writer, map[string]interface{}{"items": items})
}

func (s *Server) handleProviders(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		writeMethodNotAllowed(writer)
		return
	}
	items := make([]map[string]interface{}, 0)
	for _, pathway := range providers.All() {
		items = append(items, map[string]interface{}{
			"id": pathway.ID, "name": pathway.Name, "kind": string(pathway.Kind),
			"controlPlane": pathway.ControlPlane, "diskFormats": pathway.DiskFormats,
			"stages": pathway.Stages, "implemented": false, "status": "pathway-only",
		})
	}
	writeJSON(writer, map[string]interface{}{"items": items})
}

func (s *Server) listSessions(ctx context.Context) ([]map[string]interface{}, error) {
	list := v1alpha1.NewTransferSessionResourceList()
	if err := s.Client.List(ctx, list, client.InNamespace(s.Namespace)); err != nil {
		if apierrors.IsForbidden(err) {
			return nil, fmt.Errorf("dashboard is not authorized to list TransferSessions")
		}
		return nil, fmt.Errorf("list TransferSessions: %w", err)
	}
	items := make([]map[string]interface{}, 0, len(list.Items))
	for index := range list.Items {
		item := &list.Items[index]
		spec, _, _ := unstructured.NestedMap(item.Object, "spec")
		status, _, _ := unstructured.NestedMap(item.Object, "status")
		view := map[string]interface{}{
			"name": item.GetName(), "namespace": item.GetNamespace(),
			"createdAt":                   item.GetCreationTimestamp().Time,
			"sourceProvider":              valueString(spec, "sourceProvider"),
			"sourceVersion":               valueString(spec, "sourceVersion"),
			"containsVirtualMachines":     valueBool(spec, "containsVirtualMachines"),
			"sourceVirtualizationVersion": valueString(spec, "sourceVirtualizationVersion"),
			"destinationProvider":         valueString(spec, "destinationProvider"),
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

func writeServerError(writer http.ResponseWriter, err error) {
	http.Error(writer, err.Error(), http.StatusInternalServerError)
}
