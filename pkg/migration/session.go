package migration

import (
	"fmt"

	"github.com/kerketta/uveo/api/v1alpha1"
	"github.com/kerketta/uveo/pkg/ocp"
)

type Phase string

const (
	PhasePlanned   Phase = "Planned"
	PhasePreflight Phase = "Preflight"
	PhaseBlocked   Phase = "Blocked"
	PhaseReady     Phase = "Ready"
	PhaseActive    Phase = "Active"
)

type Session struct {
	Spec                 v1alpha1.TransferSession
	Phase                Phase
	SecurityReady        bool
	SourceFenceConfirmed bool
	DestinationReady     bool
}

func (s Session) CanActivate() bool {
	return s.Phase == PhaseReady &&
		s.Spec.Approved &&
		s.Spec.Name != "" &&
		s.Spec.SourceProvider != "" &&
		s.Spec.DestinationProvider != "" &&
		ocp.ValidateVersion(s.Spec.SourceVersion) == nil &&
		s.SecurityReady &&
		s.SourceFenceConfirmed &&
		s.DestinationReady
}

func (s *Session) Transition(next Phase) error {
	allowed := map[Phase]map[Phase]bool{
		PhasePlanned: {
			PhasePreflight: true,
			PhaseBlocked:   true,
		},
		PhasePreflight: {
			PhaseReady:   true,
			PhaseBlocked: true,
		},
		PhaseBlocked: {
			PhasePreflight: true,
		},
		PhaseReady: {
			PhaseActive:  true,
			PhaseBlocked: true,
		},
		PhaseActive: {},
	}

	if !allowed[s.Phase][next] {
		return fmt.Errorf("invalid migration phase transition: %s -> %s", s.Phase, next)
	}
	s.Phase = next
	return nil
}
