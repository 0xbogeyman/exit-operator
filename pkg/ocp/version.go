// Package ocp validates supported OpenShift source versions.
package ocp

import (
 "fmt"
 "regexp"
 "strconv"
 "strings"
)

var supportedSourceVersion = regexp.MustCompile(`^4\.(21|22)\.[0-9]+$`)

// ValidateVersion accepts only exact OpenShift 4.21.x and 4.22.x version strings.
// This validates the declared version contract; it does not prove cluster E2E compatibility.
func ValidateVersion(version string) error {
 if !supportedSourceVersion.MatchString(version) {
  return fmt.Errorf("unsupported source OpenShift version %q: expected 4.21.x or 4.22.x", version)
 }
 parts:=strings.Split(version,".")
 patch,err:=strconv.Atoi(parts[2])
 if err!=nil || patch<0 { return fmt.Errorf("invalid OpenShift patch version %q",version) }
 return nil
}

// SupportedMinorVersions returns the supported source minor-version contract.
func SupportedMinorVersions() []string { return []string{"4.21","4.22"} }
