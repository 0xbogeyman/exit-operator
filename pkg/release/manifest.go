// Package release validates the portable Exit Operator release contract.
package release

import (
	"fmt"
	"sort"

	"github.com/0xbogeyman/exit-operator/pkg/providers"
)

const (
	CurrentBuildNumber = 70
	CurrentRelease     = "v1.0.0-build-0070"
	RequiredSource     = "openshift-kubernetes"
)

// RequiredDestinations is derived from the same provider catalog used by the acceptance planner.
var RequiredDestinations = providers.IDs()

var RequiredPaths = []string{
	"LICENSE", "README.md", "CHANGELOG.md", "BUILD_NUMBER",
	"INSTALLATION_AND_GUIDANCE.md", "ROADMAP.md", "bundle/metadata/annotations.yaml",
	"bundle/manifests", "bundle/manifests/exit-operator.v1.0.0-build-0070.clusterserviceversion.yaml",
	"config/crd/bases", "config/rbac", "docs", "docs/images",
	"docs/images/compatibility-matrix.svg", "docs/provider-pathways-1.0.0-build-0070.md",
	"pkg/providers/adapter.go", "pkg/providers/catalog.go",
	"config/samples/transfersession-v1.0.0-build-0070-proxmox.yaml",
	"docs/release-manifest-1.0.0-build-0070.md",
	"release/validation-checklist-1.0.0-build-0070.md", "ui/about.html",
}

type Manifest struct {
	Release      string
	Source       string
	Destinations []string
	Paths        []string
}

func DefaultBuild0070() Manifest {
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
