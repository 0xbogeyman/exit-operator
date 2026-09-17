package main

import ( "fmt"; "github.com/kerketta/uveo/api/v1alpha1"; "github.com/kerketta/uveo/pkg/security" )
func main() { p:=v1alpha1.SecurityProfile{Name:"default",Namespace:security.RuntimeNamespace,OperatorServiceAccount:security.OperatorServiceAccount,ProviderSecretRefs:[]string{"libvirt-provider"},RequireRestrictedPodSecurity:true,RequireDefaultDenyNetworkPolicy:true,RequireCredentialRedaction:true,RequireAuditEvents:true}; if err:=security.Preflight(p); err!=nil { fmt.Println(err); return }; fmt.Println("UVEO operator security preflight ready") }
