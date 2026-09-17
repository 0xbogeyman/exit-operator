package v1alpha1

// SecurityProfile describes controls required before a migration can start.
type SecurityProfile struct {
	Name string `json:"name"`
	Namespace string `json:"namespace"`
	OperatorServiceAccount string `json:"operatorServiceAccount"`
	AllowedNamespaces []string `json:"allowedNamespaces"`
	ProviderSecretRefs []string `json:"providerSecretRefs"`
	RequireRestrictedPodSecurity bool `json:"requireRestrictedPodSecurity"`
	RequireDefaultDenyNetworkPolicy bool `json:"requireDefaultDenyNetworkPolicy"`
	RequireCredentialRedaction bool `json:"requireCredentialRedaction"`
	RequireAuditEvents bool `json:"requireAuditEvents"`
	RBACRules []RBACRule `json:"rbacRules"`
}

type RBACRule struct { APIGroups []string `json:"apiGroups"`; Resources []string `json:"resources"`; Verbs []string `json:"verbs"` }
