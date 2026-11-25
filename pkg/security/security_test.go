package security

import (
	"testing"

	"github.com/0xbogeyman/exit-operator/api/v1alpha1"
)

func validProfile() v1alpha1.SecurityProfile {
	return v1alpha1.SecurityProfile{
		Name:                           "default",
		Namespace:                      RuntimeNamespace,
		OperatorServiceAccount:          OperatorServiceAccount,
		ProviderSecretRefs:              []string{"provider-credentials"},
		RequireRestrictedPodSecurity:    true,
		RequireDefaultDenyNetworkPolicy: true,
		RequireCredentialRedaction:      true,
		RequireAuditEvents:              true,
		RBACRules: []v1alpha1.RBACRule{{
			APIGroups: []string{"tools.kerketta.org"},
			Resources: []string{"transfersessions"},
			Verbs:     []string{"get", "list", "watch"},
		}},
	}
}

func TestValidProfile(t *testing.T) {
	if err := Preflight(validProfile()); err != nil {
		t.Fatal(err)
	}
}

func TestRejectsWildcard(t *testing.T) {
	profile := validProfile()
	profile.RBACRules[0].Verbs = []string{"*"}
	if len(Validate(profile)) == 0 {
		t.Fatal("wildcard permission accepted")
	}
}

func TestCanonicalizeDeterministic(t *testing.T) {
	got := CanonicalizeRules([]v1alpha1.RBACRule{{
		Verbs:     []string{"watch", "get", "get"},
		Resources: []string{"z", "a"},
	}})
	if got[0].Verbs[0] != "get" || got[0].Resources[0] != "a" {
		t.Fatalf("unexpected canonical order: %#v", got)
	}
}
