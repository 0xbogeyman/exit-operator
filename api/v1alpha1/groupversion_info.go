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

// AddToScheme registers distinct unstructured wrapper types for the public CRDs.
// Distinct Go types keep controller-runtime GVK lookup unambiguous.
func AddToScheme(scheme *runtime.Scheme) error {
	scheme.AddKnownTypeWithName(GroupVersion.WithKind("TransferSession"), &TransferSessionResource{})
	scheme.AddKnownTypeWithName(GroupVersion.WithKind("TransferSessionList"), &TransferSessionResourceList{})
	scheme.AddKnownTypeWithName(GroupVersion.WithKind("SecurityProfile"), &SecurityProfileResource{})
	scheme.AddKnownTypeWithName(GroupVersion.WithKind("SecurityProfileList"), &SecurityProfileResourceList{})
	metav1.AddToGroupVersion(scheme, GroupVersion)
	return nil
}

type TransferSessionResource struct {
	unstructured.Unstructured
}

func NewTransferSessionResource() *TransferSessionResource {
	obj := &TransferSessionResource{Unstructured: unstructured.Unstructured{Object: map[string]interface{}{}}}
	obj.SetGroupVersionKind(GroupVersion.WithKind("TransferSession"))
	return obj
}

func (in *TransferSessionResource) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	return &TransferSessionResource{Unstructured: *in.Unstructured.DeepCopy()}
}

type TransferSessionResourceList struct {
	unstructured.UnstructuredList
}

func NewTransferSessionResourceList() *TransferSessionResourceList {
	obj := &TransferSessionResourceList{UnstructuredList: unstructured.UnstructuredList{Object: map[string]interface{}{}}}
	obj.SetGroupVersionKind(GroupVersion.WithKind("TransferSessionList"))
	return obj
}

func (in *TransferSessionResourceList) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	return &TransferSessionResourceList{UnstructuredList: *in.UnstructuredList.DeepCopy()}
}

type SecurityProfileResource struct {
	unstructured.Unstructured
}

func NewSecurityProfileResource() *SecurityProfileResource {
	obj := &SecurityProfileResource{Unstructured: unstructured.Unstructured{Object: map[string]interface{}{}}}
	obj.SetGroupVersionKind(GroupVersion.WithKind("SecurityProfile"))
	return obj
}

func (in *SecurityProfileResource) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	return &SecurityProfileResource{Unstructured: *in.Unstructured.DeepCopy()}
}

type SecurityProfileResourceList struct {
	unstructured.UnstructuredList
}

func NewSecurityProfileResourceList() *SecurityProfileResourceList {
	obj := &SecurityProfileResourceList{UnstructuredList: unstructured.UnstructuredList{Object: map[string]interface{}{}}}
	obj.SetGroupVersionKind(GroupVersion.WithKind("SecurityProfileList"))
	return obj
}

func (in *SecurityProfileResourceList) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	return &SecurityProfileResourceList{UnstructuredList: *in.UnstructuredList.DeepCopy()}
}
