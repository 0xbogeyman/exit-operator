// Package release validates the portable Exit Operator release contract.
package release

import (
	"fmt"
	"sort"

	"github.com/0xbogeyman/exit-operator/pkg/providers"
)

const (
	CurrentBuildNumber = 81
	CurrentRelease     = "v1.0.0-build-0081"
	RequiredSource     = "openshift-kubernetes"
)

// RequiredDestinations is derived from the same provider catalog used by the acceptance planner.
var RequiredDestinations = providers.IDs()

var RequiredPaths = []string{
	"LICENSE", "README.md", "CHANGELOG.md", "BUILD_NUMBER",
	"INSTALLATION_AND_GUIDANCE.md", "ROADMAP.md", "go.mod", "Dockerfile",
	"bundle/metadata/annotations.yaml", "bundle/manifests",
	"bundle/manifests/exit-operator.v1.0.0-build-0081.clusterserviceversion.yaml",
	"release/history/exit-operator.v1.0.0-build-0073.clusterserviceversion.yaml",
	"release/history/exit-operator.v1.0.0-build-0074.clusterserviceversion.yaml",
	"release/history/exit-operator.v1.0.0-build-0075.clusterserviceversion.yaml",
	"release/history/exit-operator.v1.0.0-build-0076.clusterserviceversion.yaml",
	"release/history/exit-operator.v1.0.0-build-0077.clusterserviceversion.yaml",
	"release/history/exit-operator.v1.0.0-build-0078.clusterserviceversion.yaml",
	"release/history/exit-operator.v1.0.0-build-0079.clusterserviceversion.yaml",
	"release/history/exit-operator.v1.0.0-build-0080.clusterserviceversion.yaml",
	"bundle/manifests/exit-operator-dashboard-service.yaml",
	"bundle/manifests/exit-operator-dashboard-viewer-role.yaml",
	"config/dashboard/viewer-role.yaml",
	"bundle/manifests/tools.kerketta.org_transfersessions.yaml",
	"bundle/manifests/tools.kerketta.org_securityprofiles.yaml",
	"config/crd/bases", "config/rbac", "config/manager/manager.yaml", "config/dashboard/service.yaml",
	"docs", "docs/images", "docs/images/compatibility-matrix.svg",
	"docs/images/controller-runtime-architecture.svg", "docs/images/envtest-validation.svg",
	"docs/provider-pathways-1.0.0-build-0070.md",
	"docs/controller-runtime-1.0.0-build-0071.md",
	"docs/envtest-1.0.0-build-0073.md",
	"docs/test-status-1.0.0-build-0073.md",
	"docs/test-status-1.0.0-build-0081.md",
	"docs/release-manifest-1.0.0-build-0081.md",
	"docs/dashboard-1.0.0-build-0081.md",
	"controllers/transfer_session_envtest_test.go",
	"pkg/providers/adapter.go", "pkg/providers/catalog.go",
	"pkg/dashboard/server.go", "pkg/dashboard/server_test.go", "pkg/dashboard/embed.go", "pkg/dashboard/assets/dashboard.html", "ui/dashboard.html",
	"api/v1alpha1/groupversion_info.go", "cmd/exit-operator/main.go", "cmd/exit-operator/main_test.go",
	"controllers/transfer_session_reconciler.go",
	"config/samples/transfersession-v1.0.0-build-0070-proxmox.yaml",
	"release/history",
	"release/history/exit-operator.v1.0.0-build-0071.clusterserviceversion.yaml",
	"release/history/exit-operator.v1.0.0-build-0072.clusterserviceversion.yaml",
	"release/validation-checklist-1.0.0-build-0081.md",
	"ui/about.html",
}

type Manifest struct {
	Release      string
	Source       string
	Destinations []string
	Paths        []string
}

func DefaultBuild0081() Manifest {
	return Manifest{
		Release:      CurrentRelease,
		Source:       RequiredSource,
		Destinations: append([]string(nil), RequiredDestinations...),
		Paths:        append([]string(nil), RequiredPaths...),
	}
}

func Validate(manifest Manifest) error {
	if manifest.Release != CurrentRelease {
		return fmt.Errorf("release identifier must be %q", CurrentRelease)
	}
	if manifest.Source != RequiredSource {
		return fmt.Errorf("unsupported release source %q", manifest.Source)
	}
	if missing := missing(RequiredDestinations, manifest.Destinations); len(missing) > 0 {
		return fmt.Errorf("missing destinations: %v", missing)
	}
	if missing := missing(RequiredPaths, manifest.Paths); len(missing) > 0 {
		return fmt.Errorf("missing release paths: %v", missing)
	}
	return nil
}

func missing(required, actual []string) []string {
	found := map[string]bool{}
	for _, value := range actual {
		found[value] = true
	}
	var result []string
	for _, value := range required {
		if !found[value] {
			result = append(result, value)
		}
	}
	sort.Strings(result)
	return result
}
