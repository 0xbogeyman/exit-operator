// Package release validates the portable release contract for UVEO.
package release

import (
	"fmt"
	"sort"
)

const RequiredSource = "openshift-kubernetes"

var RequiredDestinations = []string{
	"aws", "azure", "gcp", "hyperv", "kvm-libvirt", "nutanix", "openstack",
}

var RequiredPaths = []string{
	"LICENSE",
	"README.md",
	"CHANGELOG.md",
	"BUILD_NUMBER",
	"bundle/metadata/annotations.yaml",
	"config/crd/bases",
	"config/rbac",
	"docs",
	"release",
}

type Manifest struct {
	Release      string
	Source       string
	Destinations []string
	Paths        []string
}

func DefaultBuild0065() Manifest {
	return Manifest{
		Release: "v1.0.0-build-0065",
		Source: RequiredSource,
		Destinations: append([]string(nil), RequiredDestinations...),
		Paths: append([]string(nil), RequiredPaths...),
	}
}

func Validate(manifest Manifest) error {
	if manifest.Release == "" { return fmt.Errorf("release identifier is required") }
	if manifest.Source != RequiredSource { return fmt.Errorf("unsupported release source %q", manifest.Source) }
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
	for _, value := range actual { found[value] = true }
	var result []string
	for _, value := range required {
		if !found[value] { result = append(result, value) }
	}
	sort.Strings(result)
	return result
}
