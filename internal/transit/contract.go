// Package transit reconciles native Ncloud VPC resources.
package transit

import (
	"context"
	"net/url"

	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
)

// API calls a bare operation name (e.g. createVpc). Region and responseFormat
// are injected. Pass a pointer to the full JSON response including its wrapper.
type API interface {
	Call(ctx context.Context, operation string, params url.Values, out any) error
}

// Observation describes remote state. Populate typed Status.AtProvider in
// Observe. The framework sets Ready, persists external name and handles
// an empty external name as absent (no Observe). Return errors on ambiguity.
type Observation struct {
	Exists   bool
	Ready    bool
	UpToDate bool
}

// Handler implementations are stateless. Register in init with
// Register(&v1alpha1.TransitVpc{}, transitVpcHandler{}).
// Define Kind, KindList, Spec (inline v2.ManagedResourceSpec, ForProvider)
// and Status (inline v2.ManagedResourceStatus, AtProvider) following
// network/v1alpha1/zz_vpc_types.go, including registration in AddToScheme.
// Handler owners test operation parameters and lifecycle; framework owns
// controller setup, generation, signing and shared tests.
type Handler[T resource.ModernManaged] interface {
	Observe(context.Context, API, T, string) (Observation, error)
	Create(context.Context, API, T) (string, error)
	Update(context.Context, API, T, string) error
	Delete(context.Context, API, T, string) error
}

const (
	statusRunning   = "RUN"
	internetGateway = "IGW"
	virtualGateway  = "VGW"
	serviceChain    = "SFC"
)
