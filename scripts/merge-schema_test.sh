#!/bin/sh
# Deliberately diverge every schema so accidental broad overlays are visible.
set -eu
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

jq '.provider_schemas[] |= (
    .provider.version = 999 |
    .resource_schemas[].version = 999 |
    .data_source_schemas[].version = 999
)' config/schema.json > "$tmp/official.json"
scripts/merge-schema.sh config/schema.json "$tmp/official.json" > "$tmp/result.json"
jq -e --slurpfile base config/schema.json '
    ($base[0] | .provider_schemas[] |= (
        .resource_schemas.ncloud_server.version = 999 |
        .resource_schemas.ncloud_nks_cluster.version = 999 |
        .resource_schemas.ncloud_nks_node_pool.version = 999 |
        .data_source_schemas.ncloud_server.version = 999 |
        .data_source_schemas.ncloud_nks_cluster.version = 999 |
        .data_source_schemas.ncloud_nks_node_pool.version = 999 |
        .data_source_schemas.ncloud_nks_versions.version = 999
    )) == .
' "$tmp/result.json" > /dev/null

jq 'del(.provider_schemas[].resource_schemas.ncloud_server)' "$tmp/official.json" > "$tmp/missing.json"
if scripts/merge-schema.sh config/schema.json "$tmp/missing.json" > /dev/null 2>&1; then
    echo "merge accepted a missing official resource" >&2
    exit 1
fi
