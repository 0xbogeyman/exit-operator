package controllers

import (
	"github.com/0xbogeyman/exit-operator/api/v1alpha1"
	"github.com/0xbogeyman/exit-operator/pkg/migration"
	"github.com/0xbogeyman/exit-operator/pkg/ocp"
	"github.com/0xbogeyman/exit-operator/pkg/security"
)

// ReconcilePreflight is a pure contract helper. It is not a controller-runtime reconciler.
func ReconcilePreflight(profile v1alpha1.SecurityProfile, session migration.Session) migration.Session {
	requiresVirtualizationAlignment := session.Spec.ContainsVirtualMachines ||
		session.Spec.SourceVirtualizationVersion != ""

	if security.Preflight(profile) != nil ||
		session.Spec.SourceProvider != migration.RequiredSourceProvider ||
		ocp.ValidateVersion(session.Spec.SourceVersion) != nil ||
		(requiresVirtualizationAlignment &&
			ocp.ValidateVirtualizationAlignment(session.Spec.SourceVersion, session.Spec.SourceVirtualizationVersion) != nil) {
		session.Phase = migration.PhaseBlocked
		session.SecurityReady = false
		return session
	}
	session.SecurityReady = true
	if session.Phase == migration.PhasePreflight {
		session.Phase = migration.PhaseReady
	}
	return session
}

// ReconcileSecurity is retained as a source-compatible alias for existing callers.
func ReconcileSecurity(profile v1alpha1.SecurityProfile, session migration.Session) migration.Session {
	return ReconcilePreflight(profile, session)
}
