// Package ocp validates supported OpenShift source versions.
package ocp

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// OpenShift major releases 4 and 5 are accepted at every numeric minor/patch level.
var supportedSourceVersion = regexp.MustCompile(`^[45]\.[0-9]+\.[0-9]+$`)

// ValidateVersion accepts exact major.minor.patch versions for OpenShift 4.x.x and 5.x.x.
// This is a version-string contract only; it does not certify cluster or operator compatibility.
func ValidateVersion(version string) error {
	if !supportedSourceVersion.MatchString(version) {
		return fmt.Errorf("unsupported source OpenShift version %q: expected 4.x.x or 5.x.x", version)
	}
	parts := strings.Split(version, ".")
	for _, part := range parts {
		if _, err := strconv.ParseUint(part, 10, 64); err != nil {
			return fmt.Errorf("invalid OpenShift version component %q in %q", part, version)
		}
	}
	return nil
}

// SupportedMajorVersions returns the supported OpenShift major-version contract.
func SupportedMajorVersions() []string { return []string{"4", "5"} }
