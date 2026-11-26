// Package e2e defines deterministic acceptance plans for destination migration validation.
package e2e

import (
	"fmt"
	"sort"

	"github.com/0xbogeyman/exit-operator/pkg/providers"
)

const RequiredSource = "openshift-kubernetes"

// SupportedDestinations is derived from the provider catalog to prevent registry drift.
var SupportedDestinations = providers.IDs()

type Scenario struct {
	Source      string
	Destination string
	Gates       []string
}

func Plan(source string, destinations []string) ([]Scenario, error) {
	if source != RequiredSource {
		return nil, fmt.Errorf("unsupported source %q: Exit Operator accepts only %s", source, RequiredSource)
	}
	allowed := allowedDestinations()
	seen := map[string]bool{}
	plan := make([]Scenario, 0, len(destinations))
	for _, destination := range destinations {
		if !allowed[destination] {
			return nil, fmt.Errorf("unsupported destination %q", destination)
		}
		if seen[destination] {
			continue
		}
		seen[destination] = true
		plan = append(plan, Scenario{
			Source: source, Destination: destination,
			Gates: []string{"inventory", "security", "storage", "network", "transfer", "handoff", "readiness", "approved-activation"},
		})
	}
	sort.Slice(plan, func(i, j int) bool { return plan[i].Destination < plan[j].Destination })
	return plan, nil
}

func MissingDestinations(plan []Scenario) []string {
	seen := map[string]bool{}
	for _, scenario := range plan {
		seen[scenario.Destination] = true
	}
	var missing []string
	for _, destination := range SupportedDestinations {
		if !seen[destination] {
			missing = append(missing, destination)
		}
	}
	sort.Strings(missing)
	return missing
}

func allowedDestinations() map[string]bool {
	allowed := make(map[string]bool, len(SupportedDestinations))
	for _, destination := range SupportedDestinations {
		allowed[destination] = true
	}
	return allowed
}
