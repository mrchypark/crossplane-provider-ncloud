// SPDX-License-Identifier: Apache-2.0

package transit

import (
	"context"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	ctrl "sigs.k8s.io/controller-runtime"

	api "github.com/mrchypark/crossplane-provider-ncloud/apis/namespaced/transit/v1alpha1"
)

// With no installed CRDs, startup must need nothing beyond the scheme.
type schemeManager struct {
	ctrl.Manager
	scheme *runtime.Scheme
}

func (m schemeManager) GetScheme() *runtime.Scheme { return m.scheme }

type pendingGate struct {
	controller.Gate
	waiting map[schema.GroupVersionKind]int
}

func (g pendingGate) Register(_ func(), gvks ...schema.GroupVersionKind) {
	if len(gvks) == 1 {
		g.waiting[gvks[0]]++
	}
}

func TestSafeStart(t *testing.T) {
	mgr := schemeManager{scheme: runtime.NewScheme()}
	gate := pendingGate{waiting: map[schema.GroupVersionKind]int{}}
	if err := Setup(mgr, controller.Options{Gate: gate}); err != nil {
		t.Fatal(err)
	}
	if len(gate.waiting) != 5 {
		t.Fatalf("unexpected gates: %v", gate.waiting)
	}
	for _, kind := range []string{"TransitVpc", "SfcSubnet", "TransitVpcConnect", "ServiceFunctionChain", "EndpointRouteTable"} {
		gvk := api.CRDGroupVersion.WithKind(kind)
		if gate.waiting[gvk] != 1 {
			t.Errorf("expected exactly one registration for %s", gvk)
		}
		list, err := mgr.scheme.New(api.CRDGroupVersion.WithKind(kind + "List"))
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := list.(resource.ManagedList); !ok {
			t.Errorf("%s list is not managed", kind)
		}
	}
}

type lifecycle struct {
	observed, updated, deleted string
	ready                      bool
}

func (l *lifecycle) Observe(_ context.Context, _ API, _ *api.TransitVpc, id string) (Observation, error) {
	l.observed = id
	return Observation{Exists: true, Ready: l.ready, UpToDate: l.ready}, nil
}
func (*lifecycle) Create(context.Context, API, *api.TransitVpc) (string, error) { return "123", nil }
func (l *lifecycle) Update(_ context.Context, _ API, _ *api.TransitVpc, id string) error {
	l.updated = id
	l.ready = true
	return nil
}
func (l *lifecycle) Delete(_ context.Context, _ API, _ *api.TransitVpc, id string) error {
	l.deleted = id
	return nil
}

func TestExternalLifecycle(t *testing.T) {
	h := &lifecycle{}
	e := external[*api.TransitVpc]{handler: h}
	ctx := t.Context()
	obj := &api.TransitVpc{}
	if state, err := e.Observe(ctx, obj); err != nil || state.ResourceExists {
		t.Fatalf("initial state %v: %v", state, err)
	}
	if _, err := e.Create(ctx, obj); err != nil || meta.GetExternalName(obj) != "123" {
		t.Fatalf("missing external ID: %v", err)
	}
	if state, err := e.Observe(ctx, obj); err != nil || !state.ResourceExists || state.ResourceUpToDate || !obj.GetCondition(xpv2.TypeReady).Equal(xpv2.Unavailable()) {
		t.Fatalf("pending state %v: %v", state, err)
	}
	if _, err := e.Update(ctx, obj); err != nil {
		t.Fatal(err)
	}
	if state, err := e.Observe(ctx, obj); err != nil || !state.ResourceUpToDate || !obj.GetCondition(xpv2.TypeReady).Equal(xpv2.Available()) {
		t.Fatalf("ready state %v: %v", state, err)
	}
	if _, err := e.Delete(ctx, obj); err != nil {
		t.Fatal(err)
	}
	if h.observed != "123" || h.updated != "123" || h.deleted != "123" {
		t.Errorf("incorrect lifecycle: %+v", h)
	}
}
