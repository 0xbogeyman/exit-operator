package v1alpha1

type TransferSession struct {
	Name                string `json:"name"`
	Namespace           string `json:"namespace"`
	SourceProvider      string `json:"sourceProvider"`
	DestinationProvider string `json:"destinationProvider"`
	SourceVersion       string `json:"sourceVersion"`
	SecurityProfile     string `json:"securityProfile"`
	Approved            bool   `json:"approved"`
}
