package e2e

import (
	"reflect"
	"testing"
)

func TestPlanCoversAllDestinationsDeterministically(t *testing.T) {
	input := []string{"gcp", "aws", "aws", "openstack", "azure", "hyperv", "kvm-libvirt", "nutanix", "proxmox", "vmware-vsphere"}
	plan, err := Plan(RequiredSource, input)
	if err != nil { t.Fatal(err) }
	if missing := MissingDestinations(plan); len(missing) != 0 {
		t.Fatalf("missing destinations: %v", missing)
	}
	got := make([]string, 0, len(plan))
	for _, scenario := range plan { got = append(got, scenario.Destination) }
	want := []string{"aws", "azure", "gcp", "hyperv", "kvm-libvirt", "nutanix", "openstack", "proxmox", "vmware-vsphere"}
	if !reflect.DeepEqual(got, want) { t.Fatalf("plan order = %v, want %v", got, want) }
}

func TestPlanRejectsNonOpenShiftSource(t *testing.T) {
	if _, err := Plan("aws", []string{"gcp"}); err == nil {
		t.Fatal("expected unsupported source rejection")
	}
}

func TestPlanRejectsUnknownDestination(t *testing.T) {
	if _, err := Plan(RequiredSource, []string{"unknown"}); err == nil {
		t.Fatal("expected unsupported destination rejection")
	}
}
