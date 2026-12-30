package transit

import (
	"context"
	"errors"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/event"
	"github.com/crossplane/crossplane-runtime/v2/pkg/feature"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/ratelimiter"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	"github.com/crossplane/crossplane-runtime/v2/pkg/statemetrics"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"k8s.io/apimachinery/pkg/runtime/schema"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"

	api "github.com/mrchypark/crossplane-provider-ncloud/apis/namespaced/transit/v1alpha1"
	"github.com/mrchypark/crossplane-provider-ncloud/internal/clients"
)

type registration struct {
	object    resource.ModernManaged
	connector func(ctrl.Manager) managed.ReconcilerOption
}

var registrations []registration

// Register binds a single managed Kind to its typed operations at init time.
func Register[T resource.ModernManaged](object T, h Handler[T]) {
	registrations = append(registrations, registration{object: object, connector: func(mgr ctrl.Manager) managed.ReconcilerOption {
		return managed.WithTypedExternalConnector[T](managed.TypedExternalConnectorFn[T](func(ctx context.Context, obj T) (managed.TypedExternalClient[T], error) {
			c, err := clients.NewVPC(ctx, mgr.GetClient(), obj)
			if err != nil {
				return nil, err
			}
			return &external[T]{client: c, handler: h}, nil
		}))
	}})
}

// Setup registers the scheme unconditionally, but waits for each individual
// CRD before creating watches and metrics recorders when SafeStart is enabled.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	if err := api.AddToScheme(mgr.GetScheme()); err != nil {
		return err
	}
	for _, reg := range registrations {
		gvk, err := apiutil.GVKForObject(reg.object, mgr.GetScheme())
		if err != nil {
			return err
		}
		if o.Gate != nil {
			o.Gate.Register(func() {
				if err := reg.start(mgr, o, gvk); err != nil {
					mgr.GetLogger().Error(err, "cannot start transit controller", "gvk", gvk)
				}
			}, gvk)
			continue
		}
		if err := reg.start(mgr, o, gvk); err != nil {
			return err
		}
	}
	return nil
}

func (reg registration) start(mgr ctrl.Manager, o controller.Options, gvk schema.GroupVersionKind) error {
	name := managed.ControllerName(gvk.String())
	opts := []managed.ReconcilerOption{
		reg.connector(mgr),
		// The external name is a server-assigned ID, not metadata.name.
		managed.WithInitializers(),
		managed.WithCreationGracePeriod(2 * time.Minute),
		managed.WithLogger(o.Logger.WithValues("controller", name)),
		managed.WithRecorder(event.NewAPIRecorder(mgr.GetEventRecorderFor(name))), //nolint:staticcheck // Crossplane APIRecorder requires the legacy record.EventRecorder.
		managed.WithPollInterval(o.PollInterval),
	}
	if o.Features.Enabled(feature.EnableBetaManagementPolicies) {
		opts = append(opts, managed.WithManagementPolicies())
	}
	if o.Features.Enabled(feature.EnableAlphaChangeLogs) {
		opts = append(opts, managed.WithChangeLogger(o.ChangeLogOptions.ChangeLogger))
	}
	if m := o.MetricOptions; m != nil {
		opts = append(opts, managed.WithMetricRecorder(m.MRMetrics))
		if m.MRStateMetrics != nil {
			obj, err := mgr.GetScheme().New(gvk.GroupVersion().WithKind(gvk.Kind + "List"))
			if err != nil {
				return err
			}
			if err := mgr.Add(statemetrics.NewMRStateRecorder(mgr.GetClient(), o.Logger, m.MRStateMetrics, obj.(resource.ManagedList), m.PollStateMetricInterval)); err != nil {
				return err
			}
		}
	}
	r := managed.NewReconciler(mgr, resource.ManagedKind(gvk), opts...)
	return ctrl.NewControllerManagedBy(mgr).Named(name).WithOptions(o.ForControllerRuntime()).
		WithEventFilter(resource.DesiredStateChanged()).For(reg.object).
		Complete(ratelimiter.NewReconciler(name, r, o.GlobalRateLimiter))
}

type external[T resource.ModernManaged] struct {
	client  API
	handler Handler[T]
}

func (e *external[T]) Observe(ctx context.Context, obj T) (managed.ExternalObservation, error) {
	id := meta.GetExternalName(obj)
	if id == "" {
		return managed.ExternalObservation{}, nil
	}
	state, err := e.handler.Observe(ctx, e.client, obj, id)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if state.Exists && state.Ready {
		obj.SetConditions(xpv2.Available())
	} else {
		obj.SetConditions(xpv2.Unavailable())
	}
	return managed.ExternalObservation{ResourceExists: state.Exists, ResourceUpToDate: state.UpToDate}, nil
}

func (e *external[T]) Create(ctx context.Context, obj T) (managed.ExternalCreation, error) {
	id, err := e.handler.Create(ctx, e.client, obj)
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	if id == "" {
		return managed.ExternalCreation{}, errors.New("missing external ID in creation response")
	}
	meta.SetExternalName(obj, id)
	return managed.ExternalCreation{}, nil
}

func (e *external[T]) Update(ctx context.Context, obj T) (managed.ExternalUpdate, error) {
	return managed.ExternalUpdate{}, e.handler.Update(ctx, e.client, obj, meta.GetExternalName(obj))
}

func (e *external[T]) Delete(ctx context.Context, obj T) (managed.ExternalDelete, error) {
	return managed.ExternalDelete{}, e.handler.Delete(ctx, e.client, obj, meta.GetExternalName(obj))
}

func (e *external[T]) Disconnect(context.Context) error { return nil }
