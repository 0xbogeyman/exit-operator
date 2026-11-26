// Package ocp contains OpenShift source and OpenShift Virtualization compatibility checks.
package ocp

import (
	"fmt"
	"strconv"
	"strings"
)

// ValidateVirtualizationAlignment verifies the Red Hat platform-aligned minor-version
// contract: OpenShift Virtualization must use the same major.minor release as OCP.
// Patch versions are intentionally not compared. This is not a migration E2E test.
func ValidateVirtualizationAlignment(sourceVersion, virtualizationVersion string) error {
	sourceMajor, sourceMinor, err := versionLine(sourceVersion)
	if err != nil {
		return fmt.Errorf("invalid OpenShift Container Platform version %q: %w", sourceVersion, err)
	}

	virtualizationMajor, virtualizationMinor, err := versionLine(virtualizationVersion)
	if err != nil {
		return fmt.Errorf("invalid OpenShift Virtualization version %q: %w", virtualizationVersion, err)
	}

	if sourceMajor != virtualizationMajor || sourceMinor != virtualizationMinor {
		return fmt.Errorf(
			"OpenShift Virtualization %q must align with OpenShift Container Platform %q at major.minor level",
			virtualizationVersion,
			sourceVersion,
		)
	}
	return nil
}

func versionLine(version string) (uint64, uint64, error) {
	if err := ValidateVersion(version); err != nil {
		return 0, 0, err
	}
	parts := strings.Split(version, ".")
	major, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		return 0, 0, err
	}
	minor, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil {
		return 0, 0, err
	}
	return major, minor, nil
}
