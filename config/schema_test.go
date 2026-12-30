package config_test

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"k8s.io/apimachinery/pkg/util/yaml"

	compute "github.com/mrchypark/crossplane-provider-ncloud/apis/namespaced/compute/v1alpha1"
	nks "github.com/mrchypark/crossplane-provider-ncloud/apis/namespaced/nks/v1alpha1"
)

func TestProviderExamples(t *testing.T) {
	for _, tc := range []struct {
		file     string
		resource interface {
			GetParameters() (map[string]any, error)
		}
		key  string
		want any
	}{
		{"compute/server", &compute.Server{}, "base_block_storage_volume_type", "CB1"},
		{"nks/nkscluster", &nks.NksCluster{}, "regional", true},
		{"nks/nksnodepool", &nks.NksNodePool{}, "zone", "KR-1"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			data, err := os.ReadFile("../examples/namespaced/" + tc.file + ".yaml")
			if err != nil {
				t.Fatal(err)
			}
			raw, err := yaml.ToJSON(data)
			if err != nil {
				t.Fatal(err)
			}
			dec := json.NewDecoder(bytes.NewReader(raw))
			dec.DisallowUnknownFields()
			if err := dec.Decode(tc.resource); err != nil {
				t.Fatal(err)
			}
			params, err := tc.resource.GetParameters()
			if err != nil {
				t.Fatal(err)
			}
			if got := params[tc.key]; got != tc.want {
				t.Errorf("%s = %v; want %v", tc.key, got, tc.want)
			}
			if tc.key == "regional" && params["zone"] != nil {
				t.Error("regional example must not require a cluster zone")
			}
		})
	}
}

func TestRegionalClusterZoneOptional(t *testing.T) {
	data, err := os.ReadFile("../package/crds/nks.ncloud.crossplane.io_nksclusters.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte("spec.forProvider.zone is a required parameter")) {
		t.Error("cluster CRD still requires zone unconditionally")
	}
}
