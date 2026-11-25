// Package ocp validates supported OpenShift source versions.
package ocp

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	MinimumSupportedMinor = 21
	MaximumSupportedMinor = 22
)

// ValidateVersion accepts only OpenShift 4.21.x and 4.22.x source versions.
// This is a version-contract check; it does not prove OpenShift Virtualization E2E compatibility.
func ValidateVersion(version string) error {
	parts := strings.Split(strings.TrimSpace(version), ".")
	if len(parts) != 3 {
		return fmt.Errorf("unsupported source OpenShift version %q: expected major.minor.patch", version)
	}

	major, errMajor := strconv.Atoi(parts[0])
	minor, errMinor := strconv.Atoi(parts[1])
	patch, errPatch := strconv.Atoi(parts[2])
	if errMajor != nil || errMinor != nil || errPatch != nil || major != 4 || patch < 0 {
		return fmt.Errorf("unsupported source OpenShift version %q: expected 4.21.x or 4.22.x", version)
	}
	if minor < MinimumSupportedMinor || minor > MaximumSupportedMinor {
		return fmt.Errorf("unsupported source OpenShift version %q: supported minor versions are 4.21.x and 4.22.x", version)
	}
	return nil
}

// SupportedMinorVersions returns a copy of the source minor-version contract.
func SupportedMinorVersions() []string {
	return []string{"4.21", "4.22"}
}
