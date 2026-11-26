package controllers

import (
	"testing"

	"github.com/0xbogeyman/exit-operator/api/v1alpha1"
	"github.com/0xbogeyman/exit-operator/pkg/migration"
	"github.com/0xbogeyman/exit-operator/pkg/security"
)

func validSecurityProfile() v1alpha1.SecurityProfile {
	return v1alpha1.SecurityProfile{
		Namespace:                       security.RuntimeNamespace,
		OperatorServiceAccount:          security.OperatorServiceAccount,
		ProviderSecretRefs:              []string{"provider-credentials"},
		RequireRestrictedPodSecurity:    true,
		RequireDefaultDenyNetworkPolicy: true,
		RequireCredentialRedaction:      true,
		RequireAuditEvents:              true,
	}
}

func TestReconcilePreflightEnforcesOpenShiftVirtualizationMinorAlignment(t *testing.T) {
	session := migration.Session{
		Spec: v1alpha1.TransferSession{
			Name:                        "vm-exit",
			SourceProvider:              migration.RequiredSourceProvider,
			SourceVersion:               "4.21.24",
			ContainsVirtualMachines:     true,
			SourceVirtualizationVersion: "4.22.9",
			DestinationProvider:         "vmware-vsphere",
		},
		Phase: migration.PhasePreflight,
	}

	blocked := ReconcilePreflight(validSecurityProfile(), session)
	if blocked.Phase != migration.PhaseBlocked || blocked.SecurityReady {
		t.Fatalf("mismatched virtualization minor must block preflight: %#v", blocked)
	}

	session.Spec.SourceVirtualizationVersion = "4.21.24"
	ready := ReconcilePreflight(validSecurityProfile(), session)
	if ready.Phase != migration.PhaseReady || !ready.SecurityReady {
		t.Fatalf("matching virtualization minor should pass this preflight gate: %#v", ready)
	}
}

func TestReconcilePreflightAllowsContainerOnlySessionWithoutVirtualizationVersion(t *testing.T) {
	session := migration.Session{
		Spec: v1alpha1.TransferSession{
			Name:                "container-exit",
			SourceProvider:      migration.RequiredSourceProvider,
			SourceVersion:       "4.22.9",
			DestinationProvider: "openstack",
		},
		Phase: migration.PhasePreflight,
	}

	got := ReconcilePreflight(validSecurityProfile(), session)
	if got.Phase != migration.PhaseReady || !got.SecurityReady {
		t.Fatalf("container-only session should not require OpenShift Virtualization version: %#v", got)
	}
}
