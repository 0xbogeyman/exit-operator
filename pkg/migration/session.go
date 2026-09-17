package migration

import "github.com/kerketta/uveo/api/v1alpha1"
type Phase string
const ( PhasePlanned Phase = "Planned"; PhasePreflight Phase = "Preflight"; PhaseBlocked Phase = "Blocked"; PhaseReady Phase = "Ready"; PhaseActive Phase = "Active" )
type Session struct { Spec v1alpha1.TransferSession; Phase Phase; SecurityReady bool; SourceFenceConfirmed bool; DestinationReady bool }
func (s Session) CanActivate() bool { return s.Phase==PhaseReady&&s.Spec.Approved&&s.SecurityReady&&s.SourceFenceConfirmed&&s.DestinationReady }
