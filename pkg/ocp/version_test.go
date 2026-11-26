package ocp

import "testing"

func TestValidateVersionAcceptsSupportedMinorVersions(t *testing.T) {
 for _,version:=range []string{"4.21.0","4.21.12","4.22.0","4.22.7"} {
  if err:=ValidateVersion(version);err!=nil { t.Errorf("ValidateVersion(%q) returned error: %v",version,err) }
 }
}

func TestValidateVersionRejectsUnsupportedVersions(t *testing.T) {
 for _,version:=range []string{"","4","4.21","4.21.x","4.20.99","4.23.0","5.0.0","3.11.0","4.21.-1"," 4.21.1","4.21.1 ","4.+21.1","4.21.+1"} {
  if err:=ValidateVersion(version);err==nil { t.Errorf("ValidateVersion(%q) unexpectedly passed",version) }
 }
}
