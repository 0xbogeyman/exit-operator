package release

import (
	"strings"
	"testing"
)

func TestDefaultBuild0078Manifest(t *testing.T) {
	if err := Validate(DefaultBuild0078()); err != nil {
		t.Fatal(err)
	}
}

func TestManifestRequiresProxmoxDestination(t *testing.T) {
	manifest := DefaultBuild0078()
	for i, destination := range manifest.Destinations {
		if destination == "proxmox" {
			manifest.Destinations = append(manifest.Destinations[:i], manifest.Destinations[i+1:]...)
			break
		}
	}
	err := Validate(manifest)
	if err == nil || !strings.Contains(err.Error(), "proxmox") {
		t.Fatalf("expected missing Proxmox destination error, got %v", err)
	}
}

func TestManifestRequiresVMwareDestination(t *testing.T) {
	manifest := DefaultBuild0078()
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
	manifest := DefaultBuild0078()
	manifest.Release = "v1.0.0-build-0070"
	err := Validate(manifest)
	if err == nil || !strings.Contains(err.Error(), CurrentRelease) {
		t.Fatalf("expected release identifier error, got %v", err)
	}
}

func TestManifestRejectsMissingDestination(t *testing.T) {
	manifest := DefaultBuild0078()
	manifest.Destinations = manifest.Destinations[:len(manifest.Destinations)-1]
	err := Validate(manifest)
	if err == nil || !strings.Contains(err.Error(), "missing destinations") {
		t.Fatalf("expected destination error, got %v", err)
	}
}
