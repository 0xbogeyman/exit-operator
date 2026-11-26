package providers

import (
	"reflect"
	"testing"
)

func TestCatalogContainsAllDestinationPathways(t *testing.T) {
	want := []string{"aws", "azure", "gcp", "hyperv", "kvm-libvirt", "nutanix", "openstack", "proxmox", "vmware-vsphere"}
	if got := IDs(); !reflect.DeepEqual(got, want) {
		t.Fatalf("provider IDs = %v, want %v", got, want)
	}
}

func TestProxmoxPathwayDefinesOperationalStages(t *testing.T) {
	p, err := Lookup("proxmox")
	if err != nil {
		t.Fatal(err)
	}
	if p.ControlPlane != "Proxmox VE REST API" {
		t.Fatalf("unexpected control plane: %q", p.ControlPlane)
	}
	for _, stage := range []string{"api-token-validation", "storage-and-bridge-discovery", "disk-import-to-storage", "vm-create-or-restore", "readiness", "rollback"} {
		found := false
		for _, got := range p.Stages {
			if got == stage {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Proxmox pathway missing stage %q", stage)
		}
	}
}

func TestLookupRejectsUnknownProvider(t *testing.T) {
	if _, err := Lookup("not-a-provider"); err == nil {
		t.Fatal("expected unknown provider to be rejected")
	}
}
