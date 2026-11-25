package release

import (
	"strings"
	"testing"
)

func TestDefaultBuild0066Manifest(t *testing.T) {
	if err := Validate(DefaultBuild0066()); err != nil {
		t.Fatal(err)
	}
}

func TestManifestRejectsWrongReleaseBoundary(t *testing.T) {
	manifest := DefaultBuild0066()
	manifest.Release = "v1.0.0-build-0065"
	err := Validate(manifest)
	if err == nil || !strings.Contains(err.Error(), CurrentRelease) {
		t.Fatalf("expected release identifier error, got %v", err)
	}
}

func TestManifestRejectsMissingDestination(t *testing.T) {
	manifest := DefaultBuild0066()
	manifest.Destinations = manifest.Destinations[:len(manifest.Destinations)-1]
	err := Validate(manifest)
	if err == nil || !strings.Contains(err.Error(), "missing destinations") {
		t.Fatalf("expected destination error, got %v", err)
	}
}
