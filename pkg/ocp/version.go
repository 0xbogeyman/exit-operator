// Package ocp validates source OpenShift Container Platform versions.
package ocp

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	MinimumSupportedMajor = 4
	MaximumSupportedMajor = 5
)

func ValidateVersion(version string) error {
	parts := strings.Split(strings.TrimSpace(version), ".")
	if len(parts) != 3 {
		return fmt.Errorf("unsupported OpenShift version %q: expected major.minor.patch", version)
	}

	numbers := make([]int, len(parts))
	for i, part := range parts {
		if part == "" {
			return fmt.Errorf("unsupported OpenShift version %q: expected major.minor.patch", version)
		}
		number, err := strconv.Atoi(part)
		if err != nil || number < 0 {
			return fmt.Errorf("unsupported OpenShift version %q: expected major.minor.patch", version)
		}
		numbers[i] = number
	}

	if numbers[0] < MinimumSupportedMajor || numbers[0] > MaximumSupportedMajor {
		return fmt.Errorf("unsupported OpenShift version %q: supported major versions are 4 and 5", version)
	}
	return nil
}
