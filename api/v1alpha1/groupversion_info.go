package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

var GroupVersion = schema.GroupVersion{
	Group:   "tools.kerketta.org",
	Version: "v1alpha1",
}

// AddToScheme registers the dynamic object types used for the public CRDs.
// Kubernetes watch streams decode custom resources as unstructured objects.
func AddToScheme(scheme *runtime.Scheme) error {
	scheme.AddKnownTypeWithName(GroupVersion.WithKind("TransferSession"), &unstructured.Unstructured{})
	scheme.AddKnownTypeWithName(GroupVersion.WithKind("TransferSessionList"), &unstructured.UnstructuredList{})
	scheme.AddKnownTypeWithName(GroupVersion.WithKind("SecurityProfile"), &unstructured.Unstructured{})
	scheme.AddKnownTypeWithName(GroupVersion.WithKind("SecurityProfileList"), &unstructured.UnstructuredList{})
	metav1.AddToGroupVersion(scheme, GroupVersion)
	return nil
}

type TransferSessionResource = unstructured.Unstructured

func NewTransferSessionResource() *TransferSessionResource {
	obj := &unstructured.Unstructured{Object: map[string]interface{}{}}
	obj.SetGroupVersionKind(GroupVersion.WithKind("TransferSession"))
	return obj
}

type TransferSessionResourceList = unstructured.UnstructuredList

func NewTransferSessionResourceList() *TransferSessionResourceList {
	obj := &unstructured.UnstructuredList{Object: map[string]interface{}{}}
	obj.SetGroupVersionKind(GroupVersion.WithKind("TransferSessionList"))
	return obj
}

type SecurityProfileResource = unstructured.Unstructured

func NewSecurityProfileResource() *SecurityProfileResource {
	obj := &unstructured.Unstructured{Object: map[string]interface{}{}}
	obj.SetGroupVersionKind(GroupVersion.WithKind("SecurityProfile"))
	return obj
}

type SecurityProfileResourceList = unstructured.UnstructuredList

func NewSecurityProfileResourceList() *SecurityProfileResourceList {
	obj := &unstructured.UnstructuredList{Object: map[string]interface{}{}}
	obj.SetGroupVersionKind(GroupVersion.WithKind("SecurityProfileList"))
	return obj
}
