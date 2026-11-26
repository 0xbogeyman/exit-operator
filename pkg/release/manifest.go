// Package release validates the portable Exit Operator release contract.
package release

import (
	"fmt"
	"sort"
)

const (
	CurrentBuildNumber = 68
	CurrentRelease     = "v1.0.0-build-0068"
	RequiredSource     = "openshift-kubernetes"
)

var RequiredDestinations = []string{
	"aws", "azure", "gcp", "hyperv", "kvm-libvirt", "nutanix", "openstack", "vmware-vsphere",
}

var RequiredPaths = []string{
	"LICENSE", "README.md", "CHANGELOG.md", "BUILD_NUMBER",
	"INSTALLATION_AND_GUIDANCE.md", "ROADMAP.md", "bundle/metadata/annotations.yaml",
	"bundle/manifests", "config/crd/bases", "config/rbac", "docs", "docs/images",
	"release", "ui/about.html",
}

type Manifest struct {
	Release string
	Source string
	Destinations []string
	Paths []string
}

func DefaultBuild0068() Manifest {
	return Manifest{Release: CurrentRelease, Source: RequiredSource,
		Destinations: append([]string(nil), RequiredDestinations...),
		Paths: append([]string(nil), RequiredPaths...)}
}

func Validate(manifest Manifest) error {
	if manifest.Release != CurrentRelease { return fmt.Errorf("release identifier must be %q", CurrentRelease) }
	if manifest.Source != RequiredSource { return fmt.Errorf("unsupported release source %q", manifest.Source) }
	if missing := missing(RequiredDestinations, manifest.Destinations); len(missing)>0 { return fmt.Errorf("missing destinations: %v", missing) }
	if missing := missing(RequiredPaths, manifest.Paths); len(missing)>0 { return fmt.Errorf("missing release paths: %v", missing) }
	return nil
}

func missing(required, actual []string) []string {
	found:=map[string]bool{}; for _,v := range actual { found[v]=true }
	var result []string; for _,v := range required { if !found[v] { result=append(result,v) } }
	sort.Strings(result); return result
}
