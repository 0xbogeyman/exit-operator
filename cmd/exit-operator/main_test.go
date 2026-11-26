package main

import "testing"

func TestValidateKubernetesServerVersion(t *testing.T) {
	tests := []struct {
		name      string
		major     string
		minor     string
		wantError bool
	}{
		{name: "OCP 4.21 Kubernetes 1.34", major: "1", minor: "34"},
		{name: "1.34 development suffix", major: "1", minor: "34+"},
		{name: "OCP 4.22 Kubernetes 1.35 rejected", major: "1", minor: "35", wantError: true},
		{name: "unsupported major", major: "2", minor: "34", wantError: true},
		{name: "invalid minor", major: "1", minor: "unknown", wantError: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateKubernetesServerVersion(test.major, test.minor)
			if test.wantError && err == nil {
				t.Fatal("expected an unsupported Kubernetes version error")
			}
			if !test.wantError && err != nil {
				t.Fatalf("unexpected version rejection: %v", err)
			}
		})
	}
}
