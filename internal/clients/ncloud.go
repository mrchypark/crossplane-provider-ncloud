package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane/upjet/v2/pkg/terraform"

	namespacedv1beta1 "github.com/mrchypark/crossplane-provider-ncloud/apis/namespaced/v1beta1"
)

const (
	credentialKeyAccessKey = "access_key"
	credentialKeySecretKey = "secret_key"
	defaultSite            = "public"
	siteGov                = "gov"
	siteFin                = "fin"

	// error messages
	errNoProviderConfig     = "no providerConfigRef provided"
	errGetProviderConfig    = "cannot get referenced ProviderConfig"
	errTrackUsage           = "cannot track ProviderConfig usage"
	errExtractCredentials   = "cannot extract credentials"
	errUnmarshalCredentials = "cannot unmarshal ncloud credentials as JSON"
	errMissingAccessKey     = "ncloud credentials must include access_key"
	errMissingSecretKey     = "ncloud credentials must include secret_key"
	errMissingRegion        = "provider config region is required"
)

// TerraformSetupBuilder pins each workspace to one of the mirrored binaries.
// Leave Scheduler nil: a shared provider process would bypass version selection.
func TerraformSetupBuilder(version, providerSource, providerVersion string) terraform.SetupFn {
	officialVersion := os.Getenv("TERRAFORM_OFFICIAL_VERSION")
	if officialVersion == "" {
		officialVersion = "4.0.7"
	}
	return func(ctx context.Context, client client.Client, mg resource.Managed) (terraform.Setup, error) {
		ps := terraform.Setup{
			Version: version,
			Requirement: terraform.ProviderRequirement{
				Source:  providerSource,
				Version: terraformProviderVersion(mg, providerVersion, officialVersion),
			},
		}

		pcSpec, err := resolveProviderConfig(ctx, client, mg)
		if err != nil {
			return terraform.Setup{}, errors.Wrap(err, "cannot resolve provider config")
		}

		data, err := resource.CommonCredentialExtractor(ctx, pcSpec.Credentials.Source, client, pcSpec.Credentials.CommonCredentialSelectors)
		if err != nil {
			return ps, errors.Wrap(err, errExtractCredentials)
		}
		creds := map[string]string{}
		if err := json.Unmarshal(data, &creds); err != nil {
			return ps, errors.Wrap(err, errUnmarshalCredentials)
		}

		cfg, err := terraformProviderConfiguration(pcSpec, creds)
		if err != nil {
			return ps, err
		}
		ps.Configuration = cfg
		return ps, nil
	}
}

func terraformProviderVersion(mg resource.Managed, defaultVersion, officialVersion string) string {
	// Native API clients also use this setup for credential resolution.
	if tf, ok := mg.(interface{ GetTerraformResourceType() string }); ok {
		switch tf.GetTerraformResourceType() {
		case "ncloud_server", "ncloud_nks_cluster", "ncloud_nks_node_pool":
			return officialVersion
		}
	}
	return defaultVersion
}

func terraformProviderConfiguration(pcSpec *namespacedv1beta1.ProviderConfigSpec, creds map[string]string) (map[string]any, error) {
	accessKey := creds[credentialKeyAccessKey]
	if accessKey == "" {
		return nil, errors.New(errMissingAccessKey)
	}
	secretKey := creds[credentialKeySecretKey]
	if secretKey == "" {
		return nil, errors.New(errMissingSecretKey)
	}
	if pcSpec.Region == "" {
		return nil, errors.New(errMissingRegion)
	}
	site := pcSpec.Site
	if site == "" {
		site = defaultSite
	}
	switch site {
	case defaultSite, siteGov, siteFin:
	default:
		return nil, fmt.Errorf("unsupported ncloud site %q", site)
	}

	return map[string]any{
		credentialKeyAccessKey: accessKey,
		credentialKeySecretKey: secretKey,
		"region":               pcSpec.Region,
		"site":                 site,
		"support_vpc":          true,
	}, nil
}

func resolveProviderConfig(ctx context.Context, crClient client.Client, mg resource.Managed) (*namespacedv1beta1.ProviderConfigSpec, error) {
	managed, ok := mg.(resource.ModernManaged)
	if !ok {
		return nil, errors.New("resource is not a managed resource")
	}
	return resolveModern(ctx, crClient, managed)
}

func resolveModern(ctx context.Context, crClient client.Client, mg resource.ModernManaged) (*namespacedv1beta1.ProviderConfigSpec, error) {
	configRef := mg.GetProviderConfigReference()
	if configRef == nil {
		return nil, errors.New(errNoProviderConfig)
	}

	pcRuntimeObj, err := crClient.Scheme().New(namespacedv1beta1.SchemeGroupVersion.WithKind(configRef.Kind))
	if err != nil {
		return nil, errors.Wrap(err, "unknown GVK for ProviderConfig")
	}
	pcObj, ok := pcRuntimeObj.(client.Object)
	if !ok {
		// This indicates a programming error, types are not properly generated
		return nil, errors.New(" is not an Object")
	}

	if err := crClient.Get(ctx, types.NamespacedName{Name: configRef.Name, Namespace: mg.GetNamespace()}, pcObj); err != nil {
		return nil, errors.Wrap(err, errGetProviderConfig)
	}

	var pcSpec namespacedv1beta1.ProviderConfigSpec
	pcu := &namespacedv1beta1.ProviderConfigUsage{}
	switch pc := pcObj.(type) {
	case *namespacedv1beta1.ProviderConfig:
		pcSpec = pc.Spec
	case *namespacedv1beta1.ClusterProviderConfig:
		pcSpec = pc.Spec
	default:
		return nil, errors.New("unknown provider config type")
	}
	t := resource.NewProviderConfigUsageTracker(crClient, pcu)
	if err := t.Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackUsage)
	}
	return &pcSpec, nil
}
