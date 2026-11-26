package migration

import (
	"fmt"

	"github.com/0xbogeyman/exit-operator/api/v1alpha1"
	"github.com/0xbogeyman/exit-operator/pkg/ocp"
)

type Phase string

const (
	PhasePlanned   Phase = "Planned"
	PhasePreflight Phase = "Preflight"
	PhaseBlocked   Phase = "Blocked"
	PhaseReady     Phase = "Ready"
	PhaseActive    Phase = "Active"
)

const RequiredSourceProvider = "openshift-kubernetes"

type Session struct {
	Spec                 v1alpha1.TransferSession
	Phase                Phase
	SecurityReady        bool
	SourceFenceConfirmed bool
	DestinationReady     bool
}

// CanActivate returns true only when every explicit safety gate is satisfied.
func (s Session) CanActivate() bool {
	requiresVirtualizationAlignment := s.Spec.ContainsVirtualMachines ||
		s.Spec.SourceVirtualizationVersion != ""

	return s.Phase == PhaseReady &&
		s.Spec.Approved &&
		s.Spec.Name != "" &&
		s.Spec.SourceProvider == RequiredSourceProvider &&
		s.Spec.DestinationProvider != "" &&
		ocp.ValidateVersion(s.Spec.SourceVersion) == nil &&
		(!requiresVirtualizationAlignment ||
			ocp.ValidateVirtualizationAlignment(s.Spec.SourceVersion, s.Spec.SourceVirtualizationVersion) == nil) &&
		s.SecurityReady &&
		s.SourceFenceConfirmed &&
		s.DestinationReady
}

// Transition enforces the allowed migration state machine.
func (s *Session) Transition(next Phase) error {
	allowed := map[Phase]map[Phase]bool{
		PhasePlanned:   {PhasePreflight: true, PhaseBlocked: true},
		PhasePreflight: {PhaseReady: true, PhaseBlocked: true},
		PhaseBlocked:   {PhasePreflight: true},
		PhaseReady:     {PhaseActive: true, PhaseBlocked: true},
		PhaseActive:    {},
	}
	if !allowed[s.Phase][next] {
		return fmt.Errorf("invalid migration phase transition: %s -> %s", s.Phase, next)
	}
	s.Phase = next
	return nil
}
