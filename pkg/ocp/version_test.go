package ocp

import "testing"

func TestValidateVersion(t *testing.T) {
	for _, version := range []string{
		"4.0.0",
		"4.21.12",
		"5.0.0",
		"5.99.99",
	} {
		if err := ValidateVersion(version); err != nil {
			t.Errorf("ValidateVersion(%q) failed: %v", version, err)
		}
	}
}

func TestValidateVersionRejectsUnsupportedInput(t *testing.T) {
	for _, version := range []string{
		"",
		"4",
		"4.21",
		"4.21.x",
		"3.11.0",
		"6.0.0",
	} {
		if err := ValidateVersion(version); err == nil {
			t.Errorf("ValidateVersion(%q) unexpectedly passed", version)
		}
	}
}
