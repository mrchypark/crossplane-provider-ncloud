package clients

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	transit "github.com/mrchypark/crossplane-provider-ncloud/apis/namespaced/transit/v1alpha1"
	pc "github.com/mrchypark/crossplane-provider-ncloud/apis/namespaced/v1beta1"
)

func TestVPCProviderConfig(t *testing.T) {
	for site, host := range map[string]string{"public": "ncloud.apigw.ntruss.com", "gov": "ncloud.apigw.gov-ntruss.com", "fin": "ncloud.apigw.fin-ntruss.com"} {
		t.Run(site, func(t *testing.T) {
			scheme := runtime.NewScheme()
			for _, add := range []func(*runtime.Scheme) error{pc.SchemeBuilder.AddToScheme, transit.AddToScheme, corev1.AddToScheme} {
				if err := add(scheme); err != nil {
					t.Fatal(err)
				}
			}
			cfg := &pc.ProviderConfig{ObjectMeta: metav1.ObjectMeta{Name: "provider", Namespace: "team"}}
			cfg.Spec.Site = site
			cfg.Spec.Region = "KR"
			cfg.Spec.Credentials.Source = "Secret"
			cfg.Spec.Credentials.SecretRef = &xpv2.SecretKeySelector{SecretReference: xpv2.SecretReference{Name: "auth", Namespace: "team"}, Key: "keys"}
			secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "auth", Namespace: "team"}, Data: map[string][]byte{"keys": []byte(`{"access_key":"access","secret_key":"secret"}`)}}
			kube := &providerStore{scheme: scheme, cfg: cfg, secret: secret}
			mg := &transit.TransitVpc{ObjectMeta: metav1.ObjectMeta{Name: "vpc", Namespace: "team", UID: "uid"}}
			mg.SetGroupVersionKind(transit.CRDGroupVersion.WithKind("TransitVpc"))
			mg.SetProviderConfigReference(&xpv2.ProviderConfigReference{Name: "provider", Kind: "ProviderConfig"})
			for range 2 {
				c, err := NewVPC(t.Context(), kube, mg)
				if err != nil {
					t.Fatal(err)
				}
				checkVPCSignature(t, c, host)
			}
			if kube.usage == nil || kube.usage.GetResourceReference().Kind != "TransitVpc" || kube.usage.GetProviderConfigReference() != *mg.GetProviderConfigReference() {
				t.Fatalf("unexpected usage: %+v", kube.usage)
			}
		})
	}
}

func checkVPCSignature(t *testing.T, c *VPC, host string) {
	t.Helper()
	q := url.Values{"vpcName": {"test name"}, "regionCode": {"ignore"}}
	req, err := c.request(t.Context(), "createVpc", q, time.UnixMilli(1700000000123))
	if err != nil {
		t.Fatal(err)
	}
	if req.URL.Host != host || req.URL.Scheme != "https" || req.Header.Get("x-ncp-iam-access-key") != "access" || req.Header.Get("x-ncp-apigw-timestamp") != "1700000000123" || req.Header.Get("x-ncp-apigw-signature-v2") != "iNFpwN1fdm4BXFl0yUe0xkxVOagodp+aWwNdfB8QEMI=" {
		t.Error("incorrect gateway or signature")
	}
	if q.Get("regionCode") != "ignore" {
		t.Error("mutated parameters")
	}
}

func TestVPCResponses(t *testing.T) {
	for _, body := range []string{`{}`, `not json`, `{"createVpcResponse":{}}`, `{"otherResponse":{"returnCode":0}}`, `{"createVpcResponse":{"returnCode":"123"}}`} {
		if err := decodeVPC("createVpc", 200, []byte(body), nil); err == nil {
			t.Errorf("accepted %s", body)
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/vpc/v2/createVpc" {
			http.Redirect(w, r, "/vpc/v2/createVpc", http.StatusFound)
			return
		}
		_, _ = w.Write([]byte(`{"createVpcResponse":{"returnCode":"0","totalRows":1}}`))
	}))
	defer server.Close()
	c := VPC{gateway: server.URL}
	var out struct {
		CreateVpcResponse struct {
			TotalRows int `json:"totalRows"`
		} `json:"createVpcResponse"`
	}
	if err := c.Call(t.Context(), "createVpc", nil, &out); err != nil || out.CreateVpcResponse.TotalRows != 1 {
		t.Fatalf("unexpected response: %+v %v", out, err)
	}
	if err := c.Call(t.Context(), "redirect", nil, nil); err == nil {
		t.Error("followed redirect")
	}
}

type providerStore struct {
	client.Client
	scheme *runtime.Scheme
	cfg    *pc.ProviderConfig
	secret *corev1.Secret
	usage  *pc.ProviderConfigUsage
}

func (s *providerStore) Scheme() *runtime.Scheme { return s.scheme }
func (s *providerStore) Get(_ context.Context, key client.ObjectKey, obj client.Object, _ ...client.GetOption) error {
	switch dst := obj.(type) {
	case *pc.ProviderConfig:
		if key == client.ObjectKeyFromObject(s.cfg) {
			s.cfg.DeepCopyInto(dst)
			return nil
		}
	case *corev1.Secret:
		if key == client.ObjectKeyFromObject(s.secret) {
			s.secret.DeepCopyInto(dst)
			return nil
		}
	case *pc.ProviderConfigUsage:
		if s.usage != nil && key == client.ObjectKeyFromObject(s.usage) {
			s.usage.DeepCopyInto(dst)
			return nil
		}
	}
	return apierrors.NewNotFound(pc.SchemeGroupVersion.WithResource("providerconfigusages").GroupResource(), key.Name)
}
func (s *providerStore) Create(_ context.Context, obj client.Object, _ ...client.CreateOption) error {
	s.usage = obj.(*pc.ProviderConfigUsage).DeepCopy()
	return nil
}
