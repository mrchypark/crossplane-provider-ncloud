// SPDX-License-Identifier: Apache-2.0

package crdvalidation

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	apiextensionstest "k8s.io/apiextensions-apiserver/pkg/test"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/yaml"

	api "github.com/mrchypark/crossplane-provider-ncloud/apis/namespaced/transit/v1alpha1"
)

func TestTransitExamples(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := api.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob("../../examples/transit/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		d := yaml.NewYAMLOrJSONDecoder(bytes.NewReader(data), 4096)
		for {
			var obj unstructured.Unstructured
			if err := d.Decode(&obj); errors.Is(err, io.EOF) {
				break
			} else if err != nil {
				t.Fatalf("%s: %v", file, err)
			}
			if len(obj.Object) == 0 {
				continue
			}
			seen[obj.GetKind()] = true
			t.Run(obj.GetKind()+"/"+obj.GetName(), func(t *testing.T) {
				validateTransitExample(t, scheme, &obj)
			})
		}
	}
	if len(seen) != 5 {
		t.Errorf("expected examples for all five transit kinds; got %v", seen)
	}
}

func validateTransitExample(t *testing.T, scheme *runtime.Scheme, obj *unstructured.Unstructured) {
	t.Helper()
	typed, err := scheme.New(obj.GroupVersionKind())
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.DefaultUnstructuredConverter.FromUnstructuredWithValidation(obj.Object, typed, true); err != nil {
		t.Fatal(err)
	}
	path := "../../package/crds/" + api.CRDGroup + "_" + strings.ToLower(obj.GetKind()) + "s.yaml"
	validator, err := apiextensionstest.VersionValidatorFromFile(t, path, api.CRDVersion)
	if err != nil {
		t.Fatal(err)
	}
	if errs := validator(obj.Object, nil); len(errs) != 0 {
		t.Fatalf("CEL validation failed: %v", errs)
	}
}
