// SPDX-License-Identifier: Apache-2.0

package transit

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"testing"

	"k8s.io/apimachinery/pkg/util/yaml"

	api "github.com/mrchypark/crossplane-provider-ncloud/apis/namespaced/transit/v1alpha1"
)

func TestEndpointExample(t *testing.T) {
	data, err := os.ReadFile("../../examples/transit/endpoint.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var cr api.EndpointRouteTable
	if err := yaml.UnmarshalStrict(data, &cr); err != nil {
		t.Fatal(err)
	}
	if err := validateEndpoint(&cr.Spec.ForProvider); err != nil {
		t.Fatal(err)
	}
}

func TestEndpointUnmanagedAssociations(t *testing.T) {
	h := endpointRouteTableHandler{}
	cr := &api.EndpointRouteTable{}
	cr.Status.AtProvider = api.EndpointRouteTableObservation{
		EndpointRouteTableNo:         "85",
		EndpointRouteTableStatusCode: statusRunning,
		TargetNoList:                 []string{"60"},
	}
	client := expectEndpoint(t)
	if err := h.Update(t.Context(), client, cr, "85"); err != nil {
		t.Fatal(err)
	}
	if err := h.Delete(t.Context(), client, cr, "85"); err == nil {
		t.Fatal("expected deletion to block on an unmanaged association")
	}
}

type endpointCall struct {
	op     string
	params url.Values
	body   string
}

type endpointClient struct {
	t     *testing.T
	calls []endpointCall
}

func expectEndpoint(t *testing.T, calls ...endpointCall) *endpointClient {
	t.Helper()
	c := &endpointClient{t, calls}
	t.Cleanup(func() {
		if len(c.calls) > 0 {
			t.Errorf("missing %s", c.calls[0].op)
		}
	})
	return c
}

func (c *endpointClient) Call(_ context.Context, op string, q url.Values, out any) error {
	c.t.Helper()
	if len(c.calls) == 0 {
		c.t.Fatalf("unexpected %s %v", op, q)
	}
	next := c.calls[0]
	c.calls = c.calls[1:]
	if op != next.op || q.Encode() != next.params.Encode() {
		c.t.Fatalf("got %s %v, want %s %v", op, q, next.op, next.params)
	}
	if next.body == "" {
		return nil
	}
	return json.Unmarshal([]byte(next.body), out)
}

func TestEndpointLifecycle(t *testing.T) {
	ctx := t.Context()
	h := endpointRouteTableHandler{}
	cr := &api.EndpointRouteTable{}
	desc := "hello"
	p := &cr.Spec.ForProvider
	p.VPCNo = "38"
	p.EndpointRouteTableName = "test"
	p.EndpointRouteTableTypeCode = "TRANSITVPCCONNECT"
	p.EndpointRouteTableDescription = &desc
	p.TargetNoList = &[]string{"61", "60"}
	p.RouteList = &[]api.EndpointRoute{{DestinationCIDRBlock: "10.98.0.0/16", TargetTypeCode: internetGateway}}
	p.PropagationList = &[]api.EndpointPropagation{{TargetTypeCode: virtualGateway, TargetNo: "23"}}
	q := url.Values{"endpointRouteTableNo": {"85"}}
	list := endpointCall{"getEndpointRouteTableList", url.Values{"endpointRouteTableNoList.1": {"85"}}, `{"getEndpointRouteTableListResponse":{"totalRows":1,"endpointRouteTableList":[{"endpointRouteTableNo":"85"}]}}`}
	client := expectEndpoint(t,
		endpointCall{"createEndpointRouteTable", url.Values{"vpcNo": {"38"}, "endpointRouteTableTypeCode": {"TRANSITVPCCONNECT"}, "endpointRouteTableName": {"test"}, "endpointRouteTableDescription": {"hello"}}, `{"createEndpointRouteTableResponse":{"totalRows":1,"endpointRouteTableList":[{"endpointRouteTableNo":"85"}]}}`},
		list, endpointCall{"getEndpointRouteTableDetail", q, `{"getEndpointRouteTableDetailResponse":{"totalRows":1,"endpointRouteTableList":[{"endpointRouteTableNo":"85","endpointRouteTableStatus":{"code":"SET"}}]}}`},
		list, endpointCall{"getEndpointRouteTableDetail", q, `{"getEndpointRouteTableDetailResponse":{"totalRows":1,"endpointRouteTableList":[{
 "endpointRouteTableNo":"85","vpcNo":"38","endpointRouteTableName":"test","endpointRouteTableType":{"code":"TRANSITVPCCONNECT"},
 "endpointRouteTableStatus":{"code":"RUN"},"endpointRouteTableDescription":"hello",
 "associationList":[{"targetNo":"60"},{"targetNo":"61"}],
 "routeList":[{"destinationCidrBlock":"10.98.0.0/16","targetType":{"code":"IGW"},"targetNo":""}]
 }]}}`},
		endpointCall{"getEndpointRouteTablePropagationList", q, `{"getEndpointRouteTablePropagationListResponse":{"endpointRouteTableNo":"85","totalRows":1,"propagationList":[{"targetType":{"code":"VGW"},"targetNo":"23"}]}}`},
		endpointCall{"removeEndpointRouteTableAssociation", url.Values{endpointID: {"85"}, "targetNoList.1": {"60"}, "targetNoList.2": {"61"}}, ""},
		endpointCall{"deleteEndpointRouteTable", q, ""},
		endpointCall{list.op, list.params, `{"getEndpointRouteTableListResponse":{"totalRows":0,"endpointRouteTableList":[]}}`},
	)
	id, err := h.Create(ctx, client, cr)
	if err != nil || id != "85" {
		t.Fatalf("create: %q %v", id, err)
	}
	for _, ready := range []bool{false, true} {
		obs, err := h.Observe(ctx, client, cr, id)
		if err != nil || !obs.Exists || obs.Ready != ready || !obs.UpToDate {
			t.Fatalf("observe: %+v %v", obs, err)
		}
	}
	if err := h.Update(ctx, client, cr, id); err != nil {
		t.Fatal(err)
	}
	if err := h.Delete(ctx, client, cr, id); err != nil {
		t.Fatal(err)
	}
	cr.Status.AtProvider.TargetNoList = nil
	if err := h.Delete(ctx, client, cr, id); err != nil {
		t.Fatal(err)
	}
	if obs, err := h.Observe(ctx, client, cr, id); err != nil || obs.Exists {
		t.Fatalf("after deletion: %+v %v", obs, err)
	}
}

func TestEndpointChanges(t *testing.T) {
	h := endpointRouteTableHandler{}
	cr := &api.EndpointRouteTable{}
	a := &cr.Status.AtProvider
	a.EndpointRouteTableNo = "85"
	a.EndpointRouteTableStatusCode = statusRunning
	a.EndpointRouteTableDescription = "old"
	a.TargetNoList = []string{"1", "2"}
	a.RouteList = []api.EndpointRoute{{DestinationCIDRBlock: testCIDR, TargetTypeCode: virtualGateway, TargetNo: "3"}}
	a.PropagationList = []api.EndpointPropagation{{TargetTypeCode: virtualGateway, TargetNo: "4"}}
	empty := ""
	for _, tc := range []struct {
		op string
		p  api.EndpointRouteTableParameters
		q  url.Values
	}{
		{"setEndpointRouteTableDescription", api.EndpointRouteTableParameters{EndpointRouteTableDescription: &empty}, url.Values{endpointDescription: {""}}},
		{"addEndpointRouteTableAssociation", api.EndpointRouteTableParameters{TargetNoList: &[]string{"1", "5", "2", "6"}}, url.Values{"targetNoList.1": {"5"}, "targetNoList.2": {"6"}}},
		{"removeEndpointRouteTableAssociation", api.EndpointRouteTableParameters{TargetNoList: &[]string{"1"}}, url.Values{"targetNoList.1": {"2"}}},
		{"removeEndpointRouteTableRoute", api.EndpointRouteTableParameters{RouteList: &[]api.EndpointRoute{{DestinationCIDRBlock: testCIDR, TargetTypeCode: internetGateway}}}, url.Values{"routeList.1.destinationCidrBlock": {testCIDR}, "routeList.1.targetTypeCode": {virtualGateway}, "routeList.1.targetNo": {"3"}}},
		{"addEndpointRouteTableRoute", api.EndpointRouteTableParameters{RouteList: &[]api.EndpointRoute{a.RouteList[0], {DestinationCIDRBlock: "0.0.0.0/0", TargetTypeCode: internetGateway}, {DestinationCIDRBlock: "10.1.0.0/16", TargetTypeCode: serviceChain, TargetNo: "63"}}}, url.Values{"routeList.1.destinationCidrBlock": {"0.0.0.0/0"}, "routeList.1.targetTypeCode": {internetGateway}, "routeList.2.destinationCidrBlock": {"10.1.0.0/16"}, "routeList.2.targetTypeCode": {serviceChain}, "routeList.2.targetNo": {"63"}}},
		{"removeEndpointRouteTablePropagation", api.EndpointRouteTableParameters{PropagationList: &[]api.EndpointPropagation{}}, url.Values{"propagationList.1.targetTypeCode": {virtualGateway}, "propagationList.1.targetNo": {"4"}}},
		{"addEndpointRouteTablePropagation", api.EndpointRouteTableParameters{PropagationList: &[]api.EndpointPropagation{a.PropagationList[0], {TargetTypeCode: virtualGateway, TargetNo: "5"}}}, url.Values{"propagationList.1.targetTypeCode": {virtualGateway}, "propagationList.1.targetNo": {"5"}}},
	} {
		t.Run(tc.op, func(t *testing.T) {
			tc.q.Set(endpointID, "85")
			cr.Spec.ForProvider = tc.p
			if err := h.Update(t.Context(), expectEndpoint(t, endpointCall{tc.op, tc.q, ""}), cr, "85"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestEndpointRejectInvalid(t *testing.T) {
	for _, p := range []api.EndpointRouteTableParameters{
		{EndpointRouteTableTypeCode: "POGW", TargetNoList: &[]string{"5"}},
		{RouteList: &[]api.EndpointRoute{{DestinationCIDRBlock: "0.0.0.0/0", TargetTypeCode: internetGateway, TargetNo: "5"}}},
		{RouteList: &[]api.EndpointRoute{{DestinationCIDRBlock: "0.0.0.0/0", TargetTypeCode: serviceChain}}},
		{RouteList: &[]api.EndpointRoute{{DestinationCIDRBlock: "::/0", TargetTypeCode: internetGateway}}},
	} {
		if err := validateEndpoint(&p); err == nil {
			t.Errorf("accepted %+v", p)
		}
	}
	for _, body := range []string{`{}`, `{"getEndpointRouteTableListResponse":{"totalRows":1,"endpointRouteTableList":[]}}`, `{"getEndpointRouteTableListResponse":{"totalRows":1,"endpointRouteTableList":[{"endpointRouteTableNo":"999"}]}}`} {
		c := expectEndpoint(t, endpointCall{"getEndpointRouteTableList", url.Values{"endpointRouteTableNoList.1": {"85"}}, body})
		if _, err := readEndpoint(t.Context(), c, "85"); err == nil {
			t.Errorf("accepted %s", body)
		}
	}
}
