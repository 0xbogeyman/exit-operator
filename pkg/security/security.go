package security

import (
	"fmt"
	"sort"
	"strings"

	"github.com/0xbogeyman/exit-operator/api/v1alpha1"
)

const (
	OperatorServiceAccount = "exit-operator-controller-manager"
	RuntimeNamespace       = "exit-operator-system"
)

type Finding struct {
	Code    string
	Message string
}

func Validate(profile v1alpha1.SecurityProfile) []Finding {
	var findings []Finding
	if profile.OperatorServiceAccount != OperatorServiceAccount {
		findings = append(findings, Finding{"service-account", "operator must use the dedicated Exit Operator ServiceAccount"})
	}
	if profile.Namespace != RuntimeNamespace {
		findings = append(findings, Finding{"namespace-isolation", "operator runtime namespace must be exit-operator-system"})
	}
	if len(profile.ProviderSecretRefs) == 0 {
		findings = append(findings, Finding{"secret-boundary", "at least one explicit provider Secret reference is required"})
	}
	if !profile.RequireRestrictedPodSecurity {
		findings = append(findings, Finding{"pod-security", "restricted Pod Security baseline is required"})
	}
	if !profile.RequireDefaultDenyNetworkPolicy {
		findings = append(findings, Finding{"network-policy", "default-deny NetworkPolicy baseline is required"})
	}
	if !profile.RequireCredentialRedaction {
		findings = append(findings, Finding{"redaction", "credential redaction is required"})
	}
	if !profile.RequireAuditEvents {
		findings = append(findings, Finding{"audit-events", "audit/event controls are required"})
	}
	for _, rule := range profile.RBACRules {
		if wildcard(rule.Verbs) || wildcard(rule.Resources) {
			findings = append(findings, Finding{"wildcard-rbac", "wildcard RBAC verbs and resources are forbidden"})
			break
		}
	}
	return findings
}

func wildcard(values []string) bool {
	for _, value := range values {
		if value == "*" {
			return true
		}
	}
	return false
}

func CanonicalizeRules(rules []v1alpha1.RBACRule) []v1alpha1.RBACRule {
	out := append([]v1alpha1.RBACRule(nil), rules...)
	for i := range out {
		out[i].APIGroups = uniqueSorted(out[i].APIGroups)
		out[i].Resources = uniqueSorted(out[i].Resources)
		out[i].Verbs = uniqueSorted(out[i].Verbs)
	}
	sort.Slice(out, func(i, j int) bool { return key(out[i]) < key(out[j]) })
	return out
}

func key(rule v1alpha1.RBACRule) string {
	return strings.Join([]string{
		strings.Join(rule.APIGroups, ","),
		strings.Join(rule.Resources, ","),
		strings.Join(rule.Verbs, ","),
	}, "|")
}

func uniqueSorted(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value != "" && !seen[value] {
			seen[value] = true
			out = append(out, value)
		}
	}
	sort.Strings(out)
	return out
}

func Preflight(profile v1alpha1.SecurityProfile) error {
	findings := Validate(profile)
	if len(findings) == 0 {
		return nil
	}
	return fmt.Errorf("security preflight failed: %s (%s)", findings[0].Message, findings[0].Code)
}
