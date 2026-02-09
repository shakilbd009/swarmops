// Package provider defines the interface for cloud infrastructure providers.
// Each cloud (AWS, Azure, GCP) implements this interface to give agents
// a unified way to observe and act on infrastructure.
package provider

import "context"

// Provider is the interface that cloud providers implement.
// It gives agents a unified way to interact with infrastructure
// regardless of the underlying cloud.
type Provider interface {
	// Name returns the provider identifier (aws, azure, gcp).
	Name() string

	// ListResources returns resources matching the given filter.
	ListResources(ctx context.Context, filter ResourceFilter) ([]Resource, error)

	// GetResource returns a specific resource by ID.
	GetResource(ctx context.Context, resourceID string) (*Resource, error)

	// GetSecurityGroups returns security group configurations.
	GetSecurityGroups(ctx context.Context) ([]SecurityGroup, error)

	// GetCostData returns cost and usage data for the given period.
	GetCostData(ctx context.Context, opts CostOptions) (*CostReport, error)

	// GetIAMPolicies returns IAM policies and their attachments.
	GetIAMPolicies(ctx context.Context) ([]IAMPolicy, error)
}

// ResourceFilter specifies which resources to list.
type ResourceFilter struct {
	Type   string            // resource type (instance, security_group, bucket, etc.)
	Region string            // cloud region
	Tags   map[string]string // tag filters
}

// Resource represents a cloud resource.
type Resource struct {
	ID       string            // provider-specific resource ID (ARN, resource ID, etc.)
	Type     string            // resource type
	Name     string            // human-readable name
	Region   string            // cloud region
	Provider string            // which provider (aws, azure, gcp)
	Tags     map[string]string // resource tags
	State    string            // running, stopped, etc.
	RawData  map[string]any    // provider-specific data
}

// SecurityGroup represents a network security group / firewall rule.
type SecurityGroup struct {
	ID          string
	Name        string
	Description string
	VPC         string
	Rules       []SecurityRule
}

// SecurityRule represents a single inbound or outbound rule.
type SecurityRule struct {
	Direction string // inbound | outbound
	Protocol  string // tcp, udp, icmp, all
	FromPort  int
	ToPort    int
	Source    string // CIDR, security group ID, etc.
	Action    string // allow | deny
}

// CostOptions specifies the time range and granularity for cost data.
type CostOptions struct {
	StartDate   string // YYYY-MM-DD
	EndDate     string // YYYY-MM-DD
	Granularity string // daily, monthly
	GroupBy     string // service, region, tag
}

// CostReport contains cost and usage data.
type CostReport struct {
	TotalCost float64
	Currency  string
	Items     []CostItem
}

// CostItem is a single line item in a cost report.
type CostItem struct {
	Service  string
	Region   string
	Cost     float64
	Currency string
	Usage    float64
	Unit     string
}

// IAMPolicy represents an IAM policy.
type IAMPolicy struct {
	ID          string
	Name        string
	Description string
	Document    string // policy JSON
	AttachedTo  []string // users, roles, groups this is attached to
}
