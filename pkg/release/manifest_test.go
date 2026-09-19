package release

import (
	"strings"
	"testing"
)

func TestDefaultBuild0065Manifest(t *testing.T) {
	if err := Validate(DefaultBuild0065()); err != nil { t.Fatal(err) }
}

func TestManifestRejectsMissingReleaseBoundary(t *testing.T) {
	manifest := DefaultBuild0065()
	manifest.Destinations = manifest.Destinations[:len(manifest.Destinations)-1]
	err := Validate(manifest)
	if err == nil || !strings.Contains(err.Error(), "missing destinations") {
		t.Fatalf("expected destination error, got %v", err)
	}
}
