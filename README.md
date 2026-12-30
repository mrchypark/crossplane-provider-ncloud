# crossplane-provider-ncloud

`crossplane-provider-ncloud` is an Upjet-based Crossplane provider for NAVER Cloud Platform.

The provider generates Crossplane v2 namespaced managed resources from two pinned builds of `NaverCloudPlatform/ncloud`:

- [Official v4.0.7](https://github.com/NaverCloudPlatform/terraform-provider-ncloud/releases/tag/v4.0.7) serves only `ncloud_server`, `ncloud_nks_cluster`, and `ncloud_nks_node_pool`.
- [CSAP v4.0.6-csap.1](https://github.com/hiidy/terraform-provider-ncloud/releases/tag/v4.0.6-csap.1) serves all other Terraform resources, including the Sub Account resources from [upstream PR #594](https://github.com/NaverCloudPlatform/terraform-provider-ncloud/pull/594).

The runtime image installs both builds in a filesystem mirror after verifying the SHA-256 digests pinned in the Makefile. Each Terraform workspace selects its exact version without a shared plugin process. To inspect the raw schemas, run `make schema.base schema.official` and see `.work/terraform-{base,official}/schema.json`. Run `make config/schema.json` to merge them with `scripts/merge-schema.sh` (requires `jq`).

See the [Server](examples/namespaced/compute/server.yaml), [regional NKS cluster](examples/namespaced/nks/nkscluster.yaml) and [zonal node pool](examples/namespaced/nks/nksnodepool.yaml) examples for the new volume type, regional and zone options.

Five additional [Transit VPC resources](docs/transit.md) use the Ncloud VPC API directly, with the same ProviderConfig. They do not require a Terraform plugin.

## ProviderConfig

Credentials are read from a Secret whose `credentials` key contains JSON:

```json
{
  "access_key": "NCLOUD_ACCESS_KEY",
  "secret_key": "NCLOUD_SECRET_KEY"
}
```

The ProviderConfig supplies region and site. Shared credentials can use a cluster-wide `ClusterProviderConfig`:

```yaml
apiVersion: ncloud.crossplane.io/v1beta1
kind: ClusterProviderConfig
metadata:
  name: default
spec:
  region: KR
  site: public
  credentials:
    source: Secret
    secretRef:
      namespace: crossplane-system
      name: provider-secret
      key: credentials
```

Supported `site` values are `public`, `gov`, and `fin`. The provider always configures Terraform with `support_vpc: true` because the current Terraform provider no longer supports the classic environment.

## Development

Run the generation pipeline:

```console
make generate
```

Run tests:

```console
go test ./...
```

Build the provider binary:

```console
make build
```

Build the Crossplane package:

```console
make xpkg.build
```
