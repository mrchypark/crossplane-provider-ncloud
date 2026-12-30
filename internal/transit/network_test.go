// SPDX-License-Identifier: Apache-2.0

package transit

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"

	api "github.com/mrchypark/crossplane-provider-ncloud/apis/namespaced/transit/v1alpha1"
)

type networkCall struct {
	t                   *testing.T
	op, query, response string
}

func (c networkCall) Call(_ context.Context, op string, q url.Values, out any) error {
	c.t.Helper()
	if op != c.op || q.Encode() != c.query {
		c.t.Fatalf("got %s?%s, want %s?%s", op, q.Encode(), c.op, c.query)
	}
	if c.response == "" {
		return errors.New("call failed")
	}
	return json.Unmarshal([]byte(c.response), out)
}

func TestNetworkTransitVpc(t *testing.T) {
	ctx := t.Context()
	h := transitVpcHandler{}
	v := &api.TransitVpc{}
	v.Spec.ForProvider.IPv4CidrBlock = "10.20.0.0/16"
	create := networkCall{t, "createVpc", "ipv4CidrBlock=10.20.0.0%2F16&vpcTypeCode=TRANSIT", `{"createVpcResponse":{"vpcList":[{"vpcNo":"42"}]}}`}
	id, err := h.Create(ctx, create, v)
	if err != nil || id != "42" {
		t.Fatalf("create: %q, %v", id, err)
	}
	detail := networkCall{t, "getVpcDetail", "vpcNo=42", `{"getVpcDetailResponse":{"totalRows":1,"vpcList":[{"vpcNo":"42","vpcName":"generated","ipv4CidrBlock":"10.20.0.0/16","vpcStatus":{"code":"RUN"}}]}}`}
	o, err := h.Observe(ctx, detail, v, id)
	if err != nil || o != (Observation{Exists: true, Ready: true, UpToDate: true}) || v.Status.AtProvider.VpcName != "generated" || v.Status.AtProvider.VpcNo != id {
		t.Fatalf("observe: %+v, %+v, %v", o, v.Status.AtProvider, err)
	}
	v.Spec.ForProvider.VpcName = "changed"
	if o, err = h.Observe(ctx, detail, v, id); err != nil || o.UpToDate || h.Update(ctx, nil, v, id) == nil {
		t.Fatalf("immutable drift: %+v, %v", o, err)
	}
	for _, bad := range []string{"", "{}", `{"getVpcDetailResponse":{"totalRows":1}}`, `{"getVpcDetailResponse":{"vpcList":[{},{}]}}`, `{"getVpcDetailResponse":{"vpcList":[{"vpcNo":"41"}]}}`, `{"getVpcDetailResponse":{"vpcList":[{"vpcNo":"42","vpcType":{"code":"NORMAL"}}]}}`} {
		detail.response = bad
		if _, err = h.Observe(ctx, detail, v, id); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
	if err = h.Delete(ctx, networkCall{t, "deleteVpc", "vpcNo=42", `{"deleteVpcResponse":{}}`}, v, id); err != nil {
		t.Fatal(err)
	}
	detail.response = `{"getVpcDetailResponse":{"totalRows":0}}`
	if o, err = h.Observe(ctx, detail, v, id); err != nil || o.Exists {
		t.Fatalf("deleted: %+v, %v", o, err)
	}
}

func TestNetworkSfcSubnet(t *testing.T) {
	ctx := t.Context()
	h := sfcSubnetHandler{}
	v := &api.SfcSubnet{}
	v.Spec.ForProvider = api.SfcSubnetParameters{VpcNo: "42", ZoneCode: "KR-1", SubnetName: "sfc", Subnet: "10.20.1.0/24", NetworkAclNo: "11"}
	create := networkCall{t, "createSubnet", "networkAclNo=11&subnet=10.20.1.0%2F24&subnetName=sfc&subnetTypeCode=PUBLIC&usageTypeCode=SFC&vpcNo=42&zoneCode=KR-1", `{"createSubnetResponse":{"subnetList":[{"subnetNo":"43"}]}}`}
	id, err := h.Create(ctx, create, v)
	if err != nil || id != "43" {
		t.Fatalf("create: %q, %v", id, err)
	}
	create.response = `{"createSubnetResponse":{"subnetList":[{}]}}`
	if _, err = h.Create(ctx, create, v); err == nil {
		t.Fatal("accepted missing subnet number")
	}
	detail := networkCall{t, "getSubnetDetail", "subnetNo=43", `{"getSubnetDetailResponse":{"totalRows":1,"subnetList":[{"subnetNo":"43","vpcNo":"42","zoneCode":"KR-1","subnetName":"sfc","subnet":"10.20.1.0/24","networkAclNo":"11","usageType":{"code":"SFC"},"subnetType":{"code":"PUBLIC"},"subnetStatus":{"code":"CREATING"}}]}}`}
	o, err := h.Observe(ctx, detail, v, id)
	if err != nil || o != (Observation{Exists: true, UpToDate: true}) || v.Status.AtProvider.SubnetNo != id {
		t.Fatalf("creating: %+v, %v", o, err)
	}
	detail.response = strings.ReplaceAll(detail.response, "CREATING", "RUN")
	if o, err = h.Observe(ctx, detail, v, id); err != nil || !o.Ready || !o.UpToDate || v.Status.AtProvider.UsageTypeCode != "SFC" {
		t.Fatalf("ready: %+v, %v", o, err)
	}
	for _, token := range []string{"SFC", "PUBLIC", "42", "43"} {
		bad := detail
		bad.response = strings.ReplaceAll(detail.response, token, "other")
		if _, err = h.Observe(ctx, bad, v, id); err == nil {
			t.Errorf("accepted mismatched %s", token)
		}
	}
	v.Spec.ForProvider.NetworkAclNo = "12"
	if o, err = h.Observe(ctx, detail, v, id); err != nil || o.UpToDate || h.Update(ctx, nil, v, id) == nil {
		t.Fatalf("immutable drift: %+v, %v", o, err)
	}
	if err = h.Delete(ctx, networkCall{t, "deleteSubnet", "subnetNo=43", `{"deleteSubnetResponse":{}}`}, v, id); err != nil {
		t.Fatal(err)
	}
	detail.response = `{"getSubnetDetailResponse":{"subnetList":[]}}`
	if o, err = h.Observe(ctx, detail, v, id); err != nil || o.Exists {
		t.Fatalf("deleted: %+v, %v", o, err)
	}
}

func TestNetworkCIDR(t *testing.T) {
	for _, s := range []string{"", "::1/16", "8.8.0.0/16", "10.1.1.1/24", "172.16.0.0/15", "192.168.0.0/29"} {
		if validateNetworkCIDR(s) == nil {
			t.Errorf("accepted %q", s)
		}
	}
	for _, s := range []string{"10.1.0.0/16", "172.31.0.0/28", "192.168.1.0/24"} {
		if err := validateNetworkCIDR(s); err != nil {
			t.Error(err)
		}
	}
}
