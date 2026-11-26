package v1alpha1

// TransferSession describes a controlled migration leaving an OpenShift source.
type TransferSession struct {
	Name                       string `json:"name"`
	Namespace                  string `json:"namespace"`
	SourceProvider             string `json:"sourceProvider"`
	SourceVersion              string `json:"sourceVersion"`
	ContainsVirtualMachines    bool   `json:"containsVirtualMachines,omitempty"`
	SourceVirtualizationVersion string `json:"sourceVirtualizationVersion,omitempty"`
	DestinationProvider        string `json:"destinationProvider"`
	SecurityProfile            string `json:"securityProfile"`
	Approved                   bool   `json:"approved"`
}
