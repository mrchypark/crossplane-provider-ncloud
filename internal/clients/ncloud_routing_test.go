package clients

import (
	"context"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	compute "github.com/mrchypark/crossplane-provider-ncloud/apis/namespaced/compute/v1alpha1"
	network "github.com/mrchypark/crossplane-provider-ncloud/apis/namespaced/network/v1alpha1"
	nks "github.com/mrchypark/crossplane-provider-ncloud/apis/namespaced/nks/v1alpha1"
	subaccount "github.com/mrchypark/crossplane-provider-ncloud/apis/namespaced/subaccount/v1alpha1"
	pc "github.com/mrchypark/crossplane-provider-ncloud/apis/namespaced/v1beta1"
)

type routingClient struct {
	client.Client
	scheme *runtime.Scheme
	config *pc.ProviderConfig
}

func (c routingClient) Scheme() *runtime.Scheme { return c.scheme }

func (c routingClient) Get(_ context.Context, _ client.ObjectKey, obj client.Object, _ ...client.GetOption) error {
	switch out := obj.(type) {
	case *pc.ProviderConfig:
		c.config.DeepCopyInto(out)
	case *pc.ProviderConfigUsage:
		out.SetProviderConfigReference(xpv2.ProviderConfigReference{Name: c.config.Name, Kind: pc.ProviderConfigKind})
	}
	return nil
}

func TestTerraformSetupBuilderRouting(t *testing.T) {
	const (
		base     = "4.0.6-csap.1"
		official = "4.0.7"
		source   = "NaverCloudPlatform/ncloud"
	)
	t.Setenv("TERRAFORM_OFFICIAL_VERSION", "")
	t.Setenv("TEST_NCLOUD_CREDENTIALS", `{"access_key":"test","secret_key":"test"}`)
	scheme := runtime.NewScheme()
	if err := pc.SchemeBuilder.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	config := &pc.ProviderConfig{}
	config.SetName("test")
	config.SetNamespace("default")
	config.Spec.Region = "KR"
	config.Spec.Credentials.Source = xpv2.CredentialsSourceEnvironment
	config.Spec.Credentials.Env = &xpv2.EnvSelector{Name: "TEST_NCLOUD_CREDENTIALS"}
	setup := TerraformSetupBuilder("1.5.7", source, base)
	for _, tc := range []struct {
		name string
		mg   resource.ModernManaged
		want string
	}{
		{"server", &compute.Server{}, official},
		{"subaccount", &subaccount.Subaccount{}, base},
		{"cluster", &nks.NksCluster{}, official},
		{"vpc", &network.Vpc{}, base},
		{"nodepool", &nks.NksNodePool{}, official},
		{"accesskey", &subaccount.SubaccountAccessKey{}, base},
		{"storage", &compute.BlockStorage{}, base},
	} {
		t.Run(tc.name, func(t *testing.T) {
			kube := routingClient{scheme: scheme, config: config}
			tc.mg.SetName(tc.name)
			tc.mg.SetUID("test")
			tc.mg.SetNamespace(config.GetNamespace())
			tc.mg.SetProviderConfigReference(&xpv2.ProviderConfigReference{Name: config.GetName(), Kind: pc.ProviderConfigKind})
			got, err := setup(t.Context(), kube, tc.mg)
			if err != nil {
				t.Fatal(err)
			}
			if got.Requirement.Source != source || got.Requirement.Version != tc.want || got.Scheduler != nil {
				t.Errorf("got %+v, scheduler %T; want %s %s with no shared scheduler", got.Requirement, got.Scheduler, source, tc.want)
			}
		})
	}
}
