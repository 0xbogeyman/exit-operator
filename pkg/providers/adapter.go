// Package providers defines the common lifecycle contract implemented by destination adapters.
package providers

import (
	"context"
	"time"
)

// Connection contains references to credentials, never credential material.
// Adapters must resolve the referenced Secret through an authorized Kubernetes client.
type Connection struct {
	Endpoint        string
	SecretNamespace string
	SecretName      string
	CredentialKey   string
	CASecretName    string
}

// Scope selects the destination tenancy or resource boundary for discovery.
type Scope struct {
	Region       string
	Project      string
	Datacenter   string
	Cluster      string
	Node         string
	Folder       string
	ResourcePool string
}

// Inventory is a normalized, read-only view of destination resources.
type Inventory struct {
	Compute  []ComputeTarget
	Storage  []StorageTarget
	Networks []NetworkTarget
}

// ComputeTarget describes a destination compute placement.
type ComputeTarget struct {
	ID       string
	Name     string
	Capacity map[string]int64
}

// StorageTarget describes a storage target and its supported disk formats.
type StorageTarget struct {
	ID             string
	Name           string
	AvailableBytes int64
	DiskFormats    []string
	Shared         bool
}

// NetworkTarget describes a network, bridge, port group or subnet target.
type NetworkTarget struct {
	ID      string
	Name    string
	MTU     int
	Segment string
}

// MigrationPlan is an immutable, reviewable mapping from source workload to destination.
type MigrationPlan struct {
	SourceWorkloadID string
	ComputeTargetID  string
	Disks            []DiskMapping
	Networks         []NetworkMapping
	Firmware         string
	MachineType      string
	CPUModel         string
	MemoryBytes      int64
	VCPUs            int32
}

// DiskMapping defines source-to-target disk conversion and placement.
type DiskMapping struct {
	SourceID        string
	TargetStorageID string
	TargetFormat    string
	SizeBytes       int64
}

// NetworkMapping defines source-to-destination network translation.
type NetworkMapping struct {
	SourceNetworkID string
	TargetNetworkID string
	VLAN             int
	MTU              int
}

// Artifact identifies staged disk/image data.
// The transfer engine must verify its size and SHA-256 before provisioning.
type Artifact struct {
	URI      string
	Format   string
	SizeBytes int64
	SHA256   string
}

// ProvisionedResource is the provider's durable identifier for a created VM or instance.
type ProvisionedResource struct {
	ID   string
	Name string
}

// Readiness captures provider and guest readiness evidence.
type Readiness struct {
	Ready      bool
	Conditions map[string]string
	ObservedAt time.Time
}

// Adapter is the lifecycle contract for provider-specific implementations.
// Methods must be safe to retry; Provision and Rollback must be idempotent.
type Adapter interface {
	ProviderID() string
	ValidateConnection(context.Context, Connection) error
	Discover(context.Context, Connection, Scope) (Inventory, error)
	BuildPlan(context.Context, Inventory, MigrationPlan) (MigrationPlan, error)
	Stage(context.Context, Connection, MigrationPlan) ([]Artifact, error)
	Provision(context.Context, Connection, MigrationPlan, []Artifact) (ProvisionedResource, error)
	Verify(context.Context, Connection, ProvisionedResource) (Readiness, error)
	Rollback(context.Context, Connection, ProvisionedResource) error
}
