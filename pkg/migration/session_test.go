package migration

import (
	"testing"

	"github.com/0xbogeyman/exit-operator/api/v1alpha1"
)

func validReadySession() Session {
	return Session{
		Spec: v1alpha1.TransferSession{
			Name:                        "vm-exit",
			SourceProvider:              RequiredSourceProvider,
			SourceVersion:               "4.21.24",
			ContainsVirtualMachines:     true,
			SourceVirtualizationVersion: "4.21.24",
			DestinationProvider:         "aws",
			Approved:                    true,
		},
		Phase:                PhaseReady,
		SecurityReady:        true,
		SourceFenceConfirmed: true,
		DestinationReady:     true,
	}
}

func TestCanActivateRequiresAllSafetyGates(t *testing.T) {
	valid := validReadySession()
	if !valid.CanActivate() {
		t.Fatal("fully approved session with all gates should be activatable")
	}

	tests := map[string]func(*Session){
		"approval":                    func(s *Session) { s.Spec.Approved = false },
		"source-provider":             func(s *Session) { s.Spec.SourceProvider = "libvirt" },
		"source-version":              func(s *Session) { s.Spec.SourceVersion = "6.0.0" },
		"virtualization-minor":        func(s *Session) { s.Spec.SourceVirtualizationVersion = "4.22.9" },
		"virtualization-version":      func(s *Session) { s.Spec.SourceVirtualizationVersion = "" },
		"security":                    func(s *Session) { s.SecurityReady = false },
		"source-fence":                func(s *Session) { s.SourceFenceConfirmed = false },
		"destination":                 func(s *Session) { s.DestinationReady = false },
		"destination-name":            func(s *Session) { s.Spec.DestinationProvider = "" },
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			session := valid
			mutate(&session)
			if session.CanActivate() {
				t.Fatalf("session activated despite missing %s gate", name)
			}
		})
	}
}

func TestTransitionRejectsUnsafeStateChanges(t *testing.T) {
	session := Session{Phase: PhasePlanned}
	for _, phase := range []Phase{PhasePreflight, PhaseReady, PhaseActive} {
		if err := session.Transition(phase); err != nil {
			t.Fatalf("valid transition to %s failed: %v", phase, err)
		}
	}
	if err := session.Transition(PhaseBlocked); err == nil {
		t.Fatal("active session must not transition to blocked")
	}
}
