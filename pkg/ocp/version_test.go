package ocp

import "testing"

func TestValidateVersionAcceptsAllSupportedMajorLines(t *testing.T) {
	versions := []string{
		"4.0.0", "4.1.0", "4.21.0", "4.21.24", "4.22.9", "4.99.999",
		"5.0.0", "5.1.2", "5.99.999",
	}
	for _, version := range versions {
		if err := ValidateVersion(version); err != nil {
			t.Errorf("ValidateVersion(%q) returned error: %v", version, err)
		}
	}
}

func TestValidateVersionRejectsUnsupportedAndMalformedVersions(t *testing.T) {
	versions := []string{
		"", "4", "5", "4.21", "5.1", "4.21.x", "5.x.1",
		"3.99.99", "6.0.0", "v4.21.1", " 4.21.1", "4.21.1 ",
		"4.-1.1", "5.1.-1", "4.+1.1", "5.1.+1", "4.a.1", "5.1.b",
		"4.1.2.3",
	}
	for _, version := range versions {
		if err := ValidateVersion(version); err == nil {
			t.Errorf("ValidateVersion(%q) unexpectedly passed", version)
		}
	}
}

func TestSupportedMajorVersions(t *testing.T) {
	got := SupportedMajorVersions()
	if len(got) != 2 || got[0] != "4" || got[1] != "5" {
		t.Fatalf("unexpected supported major versions: %#v", got)
	}
}
