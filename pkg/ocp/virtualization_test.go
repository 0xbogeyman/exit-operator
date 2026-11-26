package ocp

import "testing"

func TestValidateVirtualizationAlignment(t *testing.T) {
	tests := []struct {
		name                  string
		sourceVersion         string
		virtualizationVersion string
		wantErr               bool
	}{
		{name: "OCP 4.21 with OpenShift Virtualization 4.21", sourceVersion: "4.21.24", virtualizationVersion: "4.21.24"},
		{name: "OCP 4.21 with a different 4.21 z-stream", sourceVersion: "4.21.12", virtualizationVersion: "4.21.24"},
		{name: "OCP 4.22 with OpenShift Virtualization 4.22", sourceVersion: "4.22.9", virtualizationVersion: "4.22.9"},
		{name: "OCP 4.21 with OpenShift Virtualization 4.22", sourceVersion: "4.21.24", virtualizationVersion: "4.22.9", wantErr: true},
		{name: "OCP 4.22 with OpenShift Virtualization 4.21", sourceVersion: "4.22.9", virtualizationVersion: "4.21.24", wantErr: true},
		{name: "OpenShift 5.0 minor alignment", sourceVersion: "5.0.0", virtualizationVersion: "5.0.1"},
		{name: "missing virtualization version", sourceVersion: "4.21.24", virtualizationVersion: "", wantErr: true},
		{name: "malformed virtualization version", sourceVersion: "4.21.24", virtualizationVersion: "4.21", wantErr: true},
		{name: "unsupported OCP major", sourceVersion: "6.0.0", virtualizationVersion: "6.0.0", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateVirtualizationAlignment(test.sourceVersion, test.virtualizationVersion)
			if (err != nil) != test.wantErr {
				t.Fatalf("ValidateVirtualizationAlignment(%q, %q) error = %v, wantErr %v",
					test.sourceVersion, test.virtualizationVersion, err, test.wantErr)
			}
		})
	}
}
