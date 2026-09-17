package security

import (
	"fmt"
	"sort"
	"strings"
	"github.com/kerketta/uveo/api/v1alpha1"
)

const ( OperatorServiceAccount = "uveo-operator"; RuntimeNamespace = "uveo-system" )
type Finding struct { Code, Message string }

func Validate(profile v1alpha1.SecurityProfile) []Finding {
	var f []Finding
	if profile.OperatorServiceAccount != OperatorServiceAccount { f = append(f, Finding{"service-account", "operator must use the dedicated uveo-operator ServiceAccount"}) }
	if profile.Namespace != RuntimeNamespace { f = append(f, Finding{"namespace-isolation", "operator runtime namespace must be uveo-system"}) }
	if len(profile.ProviderSecretRefs) == 0 { f = append(f, Finding{"secret-boundary", "at least one explicit provider Secret reference is required"}) }
	if !profile.RequireRestrictedPodSecurity { f = append(f, Finding{"pod-security", "restricted Pod Security baseline is required"}) }
	if !profile.RequireDefaultDenyNetworkPolicy { f = append(f, Finding{"network-policy", "default-deny NetworkPolicy baseline is required"}) }
	if !profile.RequireCredentialRedaction { f = append(f, Finding{"redaction", "credential redaction is required"}) }
	if !profile.RequireAuditEvents { f = append(f, Finding{"audit-events", "audit/event controls are required"}) }
	for _, r := range profile.RBACRules { if wildcard(r.Verbs) || wildcard(r.Resources) { f = append(f, Finding{"wildcard-rbac", "wildcard RBAC verbs and resources are forbidden"}); break } }
	return f
}
func wildcard(v []string) bool { for _, x := range v { if x == "*" { return true } }; return false }
func CanonicalizeRules(rules []v1alpha1.RBACRule) []v1alpha1.RBACRule { out := append([]v1alpha1.RBACRule(nil), rules...); for i := range out { out[i].APIGroups=uniqueSorted(out[i].APIGroups); out[i].Resources=uniqueSorted(out[i].Resources); out[i].Verbs=uniqueSorted(out[i].Verbs) }; sort.Slice(out, func(i,j int) bool { return key(out[i]) < key(out[j]) }); return out }
func key(r v1alpha1.RBACRule) string { return strings.Join([]string{strings.Join(r.APIGroups, ","),strings.Join(r.Resources, ","),strings.Join(r.Verbs, ",")}, "|") }
func uniqueSorted(in []string) []string { seen:=map[string]bool{}; out:=make([]string,0,len(in)); for _,v:=range in { if v!=""&&!seen[v] { seen[v]=true; out=append(out,v) } }; sort.Strings(out); return out }
func Preflight(p v1alpha1.SecurityProfile) error { f:=Validate(p); if len(f)==0{return nil}; return fmt.Errorf("security preflight failed: %s (%s)",f[0].Message,f[0].Code) }
