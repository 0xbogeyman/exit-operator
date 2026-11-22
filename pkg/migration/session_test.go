package migration

import (
	"testing"

	"github.com/kerketta/uveo/api/v1alpha1"
)

func readySession() Session {
	return Session{
		Spec: v1alpha1.TransferSession{
			Name:                "vm-migration",
			SourceProvider:      "openshift",
			DestinationProvider: "aws",
			SourceVersion:       "4.21.12",
			Approved:            true,
		},
		Phase:                PhaseReady,
		SecurityReady:        true,
		SourceFenceConfirmed: true,
		DestinationReady:     true,
	}
}

func TestCanActivateRequiresAllSafetyGates(t *testing.T) {
	valid := readySession()
	if !valid.CanActivate() {
		t.Fatal("ready approved session should activate")
	}

	for name, mutate := range map[string]func(*Session){
		"approval":    func(s *Session) { s.Spec.Approved = false },
		"name":        func(s *Session) { s.Spec.Name = "" },
		"ocp-version": func(s *Session) { s.Spec.SourceVersion = "3.11.0" },
		"security":    func(s *Session) { s.SecurityReady = false },
		"fence":       func(s *Session) { s.SourceFenceConfirmed = false },
		"destination": func(s *Session) { s.DestinationReady = false },
	} {
		t.Run(name, func(t *testing.T) {
			session := valid
			mutate(&session)
			if session.CanActivate() {
				t.Fatalf("session activated despite missing %s gate", name)
			}
		})
	}
}

func TestSessionPhaseTransitions(t *testing.T) {
	session := Session{Phase: PhasePlanned}
	if err := session.Transition(PhasePreflight); err != nil {
		t.Fatal(err)
	}
	if err := session.Transition(PhaseReady); err != nil {
		t.Fatal(err)
	}
	if err := session.Transition(PhaseActive); err != nil {
		t.Fatal(err)
	}
	if err := session.Transition(PhaseBlocked); err == nil {
		t.Fatal("active migration must not transition to blocked")
	}
}
