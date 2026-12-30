#!/bin/sh
# Keep the managed resource allowlist in sync with runtime provider routing.
# Data sources are schema metadata only, not managed resources.
set -eu
if [ "$#" -ne 2 ]; then
    echo "usage: $0 BASE_JSON OFFICIAL_JSON" >&2
    exit 2
fi

jq -ces '
    "registry.terraform.io/navercloudplatform/ncloud" as $addr |
    ["ncloud_server", "ncloud_nks_cluster", "ncloud_nks_node_pool"] as $managed |
    if length != 2 or any(.[]; .format_version != "1.0" or (.provider_schemas | keys) != [$addr])
    then error("expected two Terraform 1.0 format Ncloud schemas") else . end |
    .[1].provider_schemas[$addr] as $official |
    .[0] |
    .provider_schemas[$addr] |= (
        if .resource_schemas.ncloud_subaccount == null or .resource_schemas.ncloud_subaccount_access_key == null
        then error("expected CSAP schema as first input") else . end |
        def overlay($source; $names):
            reduce $names[] as $name (.;
                if .[$name] == null or $source[$name] == null
                then error("missing schema: \($name)")
                else .[$name] = $source[$name] end
            );
        .resource_schemas |= overlay($official.resource_schemas; $managed) |
        .data_source_schemas |= overlay($official.data_source_schemas; $managed + ["ncloud_nks_versions"])
    )
' "$1" "$2"
