// Package providers defines the destination provider pathway contract.
// It deliberately describes integration stages, not a claim that adapters are implemented.
package providers

import (
	"fmt"
	"sort"
)

type Kind string

const (
	KindHypervisor   Kind = "hypervisor"
	KindPrivateCloud Kind = "private-cloud"
	KindPublicCloud  Kind = "public-cloud"
)

// Pathway is the ordered integration contract for a destination. DiskFormats are
// interchange formats handled by the adapter's import/conversion path; they do not
// assert that every destination API accepts each format natively.
type Pathway struct {
	ID           string
	Name         string
	Kind         Kind
	ControlPlane string
	DiskFormats  []string
	Stages       []string
}

// catalog is the canonical destination pathway catalog.
// Consumers should use Lookup, All or IDs to avoid mutating the registry.
var catalog = []Pathway{
	{
		ID: "aws", Name: "Amazon Web Services", Kind: KindPublicCloud,
		ControlPlane: "EC2 API", DiskFormats: []string{"raw", "vmdk", "qcow2"},
		Stages: []string{"credential-validation", "region-discovery", "network-discovery", "image-import", "ebs-volume-provision", "ec2-instance-create", "readiness", "rollback"},
	},
	{
		ID: "azure", Name: "Microsoft Azure", Kind: KindPublicCloud,
		ControlPlane: "Azure Resource Manager", DiskFormats: []string{"vhd"},
		Stages: []string{"credential-validation", "subscription-discovery", "virtual-network-discovery", "managed-disk-import", "image-create", "vm-create", "readiness", "rollback"},
	},
	{
		ID: "gcp", Name: "Google Cloud", Kind: KindPublicCloud,
		ControlPlane: "Compute Engine API", DiskFormats: []string{"raw", "vmdk"},
		Stages: []string{"credential-validation", "project-discovery", "network-discovery", "image-import", "persistent-disk-create", "instance-create", "readiness", "rollback"},
	},
	{
		ID: "hyperv", Name: "Microsoft Hyper-V", Kind: KindHypervisor,
		ControlPlane: "Windows PowerShell / Hyper-V management", DiskFormats: []string{"vhd", "vhdx"},
		Stages: []string{"endpoint-validation", "host-and-switch-discovery", "vhdx-conversion", "vm-configuration", "vm-import-or-create", "readiness", "rollback"},
	},
	{
		ID: "kvm-libvirt", Name: "KVM / libvirt", Kind: KindHypervisor,
		ControlPlane: "libvirt API", DiskFormats: []string{"qcow2", "raw"},
		Stages: []string{"endpoint-validation", "host-pool-discovery", "storage-pool-discovery", "network-discovery", "disk-conversion", "domain-define", "readiness", "rollback"},
	},
	{
		ID: "nutanix", Name: "Nutanix AHV", Kind: KindHypervisor,
		ControlPlane: "Nutanix Prism Central API", DiskFormats: []string{"qcow2", "raw"},
		Stages: []string{"endpoint-validation", "cluster-and-project-discovery", "storage-container-discovery", "subnet-discovery", "image-import", "vm-create", "readiness", "rollback"},
	},
	{
		ID: "openstack", Name: "OpenStack", Kind: KindPrivateCloud,
		ControlPlane: "Keystone, Glance, Nova, Cinder and Neutron APIs", DiskFormats: []string{"qcow2", "raw", "vmdk"},
		Stages: []string{"keystone-authentication", "project-discovery", "network-and-port-discovery", "glance-image-upload", "cinder-volume-create", "nova-server-create", "readiness", "rollback"},
	},
	{
		ID: "proxmox", Name: "Proxmox VE", Kind: KindHypervisor,
		ControlPlane: "Proxmox VE REST API", DiskFormats: []string{"qcow2", "raw", "vmdk", "vhdx"},
		Stages: []string{"api-token-validation", "node-and-cluster-discovery", "storage-and-bridge-discovery", "disk-upload-or-import", "disk-import-to-storage", "vm-configure", "vm-create-or-restore", "readiness", "rollback"},
	},
	{
		ID: "vmware-vsphere", Name: "VMware vSphere / vCenter", Kind: KindHypervisor,
		ControlPlane: "vSphere Web Services API", DiskFormats: []string{"vmdk", "ova", "ovf"},
		Stages: []string{"session-validation", "datacenter-and-cluster-discovery", "datastore-and-network-discovery", "vmdk-transfer", "vm-hardware-translation", "vm-register", "readiness", "rollback"},
	},
}

// Lookup returns a defensive copy of a pathway by its stable API identifier.
func Lookup(id string) (Pathway, error) {
	for _, pathway := range catalog {
		if pathway.ID == id {
			pathway.DiskFormats = append([]string(nil), pathway.DiskFormats...)
			pathway.Stages = append([]string(nil), pathway.Stages...)
			return pathway, nil
		}
	}
	return Pathway{}, fmt.Errorf("unsupported destination provider %q", id)
}

// All returns a defensive copy of the complete provider catalog.
func All() []Pathway {
	result := make([]Pathway, 0, len(catalog))
	for _, pathway := range catalog {
		pathway.DiskFormats = append([]string(nil), pathway.DiskFormats...)
		pathway.Stages = append([]string(nil), pathway.Stages...)
		result = append(result, pathway)
	}
	return result
}

// IDs returns provider identifiers in stable sorted order.
func IDs() []string {
	ids := make([]string, 0, len(Catalog))
	for _, pathway := range catalog {
		ids = append(ids, pathway.ID)
	}
	sort.Strings(ids)
	return ids
}
