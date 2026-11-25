package main

import (
	"fmt"
	"os"

	"github.com/0xbogeyman/exit-operator/api/v1alpha1"
	"github.com/0xbogeyman/exit-operator/pkg/security"
)

func main() {
	profile := v1alpha1.SecurityProfile{
		Name:                           "default",
		Namespace:                      security.RuntimeNamespace,
		OperatorServiceAccount:          security.OperatorServiceAccount,
		ProviderSecretRefs:              []string{"provider-credentials"},
		RequireRestrictedPodSecurity:    true,
		RequireDefaultDenyNetworkPolicy: true,
		RequireCredentialRedaction:      true,
		RequireAuditEvents:              true,
	}
	if err := security.Preflight(profile); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Exit Operator contract preflight passed")
}
