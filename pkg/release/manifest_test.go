package release

import (
	"strings"
	"testing"
)

func TestDefaultBuild0069Manifest(t *testing.T) {
	if err := Validate(DefaultBuild0069()); err != nil {
		t.Fatal(err)
	}
}

func TestManifestRequiresVMwareVCenterDestination(t *testing.T) {
	manifest := DefaultBuild0069()
	for i, destination := range manifest.Destinations {
		if destination == "vmware-vsphere" {
			manifest.Destinations = append(manifest.Destinations[:i], manifest.Destinations[i+1:]...)
			break
		}
	}
	err := Validate(manifest)
	if err == nil || !strings.Contains(err.Error(), "vmware-vsphere") {
		t.Fatalf("expected missing VMware destination error, got %v", err)
	}
}

func TestManifestRejectsWrongReleaseBoundary(t *testing.T) {
	manifest := DefaultBuild0069()
	manifest.Release = "v1.0.0-build-0068"
	err := Validate(manifest)
	if err == nil || !strings.Contains(err.Error(), CurrentRelease) {
		t.Fatalf("expected release identifier error, got %v", err)
	}
}

func TestManifestRejectsMissingDestination(t *testing.T) {
	manifest := DefaultBuild0069()
	manifest.Destinations = manifest.Destinations[:len(manifest.Destinations)-1]
	err := Validate(manifest)
	if err == nil || !strings.Contains(err.Error(), "missing destinations") {
		t.Fatalf("expected destination error, got %v", err)
	}
}
