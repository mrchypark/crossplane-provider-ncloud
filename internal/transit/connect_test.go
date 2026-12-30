// SPDX-License-Identifier: Apache-2.0

package transit

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"reflect"
	"strconv"
	"testing"

	api "github.com/mrchypark/crossplane-provider-ncloud/apis/namespaced/transit/v1alpha1"
)

type connectStep struct {
	op     string
	params url.Values
	body   string
}

type connectScript struct {
	t     *testing.T
	steps []connectStep
}

func connectionCalls(t *testing.T, steps ...connectStep) *connectScript {
	t.Helper()
	c := &connectScript{t, steps}
	t.Cleanup(func() {
		if len(c.steps) > 0 {
			t.Errorf("missing call %s", c.steps[0].op)
		}
	})
	return c
}

func (c *connectScript) Call(_ context.Context, op string, q url.Values, out any) error {
	c.t.Helper()
	if len(c.steps) == 0 {
		c.t.Fatalf("unexpected call %s", op)
	}
	want := c.steps[0]
	c.steps = c.steps[1:]
	if op != want.op || !reflect.DeepEqual(q, want.params) {
		c.t.Fatalf("got %s %v, want %s %v", op, q, want.op, want.params)
	}
	if want.body == "" {
		want.body = "{}"
	}
	return json.Unmarshal([]byte(fmt.Sprintf(`{"%sResponse":%s}`, op, want.body)), out)
}

func TestConnectLifecycle(t *testing.T) {
	h := connectHandler{}
	ctx := t.Context()
	m := &api.TransitVpcConnect{}
	d := "new"
	m.Spec.ForProvider = api.TransitVpcConnectParameters{TransitVpcNo: "1", NormalVpcNo: "2", TransitVpcLoginID: "owner@example.com", TransitVpcName: "hub", TransitVpcConnectName: "link", TransitVpcConnectDescription: &d}
	idQuery := url.Values{connectID: {"3"}}
	c := connectionCalls(t,
		connectStep{"getTransitVpcConnectInstanceList", url.Values{"normalVpcNo": {"2"}, "transitVpcNo": {"1"}}, `{"totalRows":0}`},
		connectStep{"createTransitVpcConnectInstance", url.Values{"normalVpcNo": {"2"}, "transitVpcNo": {"1"}, "transitVpcLoginId": {"owner@example.com"}, "transitVpcName": {"hub"}, "transitVpcConnectName": {"link"}, "transitVpcConnectDescription": {"new"}}, `{"transitVpcConnectInstanceList":[{"transitVpcConnectInstanceNo":"3"}]}`},
		connectStep{"getTransitVpcConnectInstanceDetail", idQuery, `{"transitVpcConnectInstanceList":[{"transitVpcConnectInstanceNo":"3","transitVpcNo":"1","normalVpcNo":"2","transitVpcName":"hub","transitVpcConnectName":"link","transitVpcConnectInstanceStatus":{"code":"RUN"}}]}`},
		connectStep{"setTransitVpcConnectDescription", url.Values{connectID: {"3"}, "transitVpcConnectDescription": {"new"}}, ""},
		connectStep{"deleteTransitVpcConnectInstance", idQuery, ""},
		connectStep{"getTransitVpcConnectInstanceDetail", idQuery, `{"totalRows":0}`},
	)
	id, err := h.Create(ctx, c, m)
	if err != nil || id != "3" {
		t.Fatalf("create: %s %v", id, err)
	}
	o, err := h.Observe(ctx, c, m, id)
	if err != nil || !o.Exists || !o.Ready || o.UpToDate {
		t.Fatalf("observe: %+v %v", o, err)
	}
	if err = h.Update(ctx, c, m, id); err != nil {
		t.Fatal(err)
	}
	if err = h.Delete(ctx, c, m, id); err != nil {
		t.Fatal(err)
	}
	if o, err = h.Observe(ctx, c, m, id); err != nil || o.Exists {
		t.Fatalf("deleted: %+v %v", o, err)
	}
}

func TestConnectDecision(t *testing.T) {
	h := connectHandler{}
	for _, decision := range []bool{false, true} {
		t.Run(strconv.FormatBool(decision), func(t *testing.T) {
			m := &api.TransitVpcConnect{}
			m.Spec.ForProvider = api.TransitVpcConnectParameters{TransitVpcNo: "1", NormalVpcNo: "2"}
			detail := connectStep{"getTransitVpcConnectInstanceDetail", url.Values{connectID: {"3"}}, `{"transitVpcConnectInstanceList":[{"transitVpcConnectInstanceNo":"3","transitVpcNo":"1","normalVpcNo":"2","isWaitingConfirm":true}]}`}
			c := connectionCalls(t, detail, detail, connectStep{"acceptOrRejectTransitVpcConnect", url.Values{"transitVpcConnectInstanceNo": {"3"}, "isAccept": {strconv.FormatBool(decision)}}, ""})
			ctx := t.Context()
			if o, err := h.Observe(ctx, c, m, "3"); err != nil || o.Ready || !o.UpToDate {
				t.Fatalf("no decision: %+v %v", o, err)
			}
			m.Spec.ForProvider.IsAccept = &decision
			if _, err := h.Create(ctx, c, m); err == nil {
				t.Fatal("created instead of requiring import")
			}
			if o, err := h.Observe(ctx, c, m, "3"); err != nil || o.Ready || o.UpToDate {
				t.Fatalf("pending: %+v %v", o, err)
			}
			if err := h.Update(ctx, c, m, "3"); err != nil {
				t.Fatal(err)
			}
			m.Status.AtProvider.IsWaitingConfirm = false
			if err := h.Update(ctx, c, m, "3"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestChainLifecycle(t *testing.T) {
	h := chainHandler{}
	ctx := t.Context()
	m := &api.ServiceFunctionChain{}
	d := "note"
	m.Spec.ForProvider = api.ServiceFunctionChainParameters{ZoneCode: "KR-1", VpcNo: "1", ServiceFunctionChainName: "flow", ServiceFunctionChainDescription: &d,
		ChainList:                []api.ServiceFunctionChainTarget{{TargetTypeCode: "SVR", TargetNo: "5", IngressNetworkInterfaceNo: "6"}, {TargetTypeCode: internetGateway}},
		DestinationCidrBlockList: []string{testCIDR}}
	idQuery := url.Values{"serviceFunctionChainNo": {"4"}}
	detail := connectStep{"getServiceFunctionChainDetail", idQuery, `{"serviceFunctionChainList":[{"serviceFunctionChainNo":"4","zoneCode":"KR-1","vpcNo":"1","serviceFunctionChainName":"flow","serviceFunctionChainStatus":{"code":"RUN"},"chainList":[{"order":2,"targetType":{"code":"IGW"}},{"order":1,"targetType":{"code":"SVR"},"targetNo":"5","ingressNetworkInterfaceNo":"6"}]}]}`}
	c := connectionCalls(t,
		connectStep{"getServiceFunctionChainList", url.Values{"serviceFunctionChainName": {"flow"}}, `{"serviceFunctionChainList":[{"serviceFunctionChainName":"flow-other","vpcNo":"1","zoneCode":"KR-1"}]}`},
		connectStep{"createServiceFunctionChain", url.Values{"serviceFunctionChainName": {"flow"}, "serviceFunctionChainDescription": {"note"}, "zoneCode": {"KR-1"}, "vpcNo": {"1"}, "chainList.1.targetTypeCode": {"SVR"}, "chainList.1.targetNo": {"5"}, "chainList.1.ingressNetworkInterfaceNo": {"6"}, "chainList.2.targetTypeCode": {internetGateway}, "destinationCidrBlockList.1": {testCIDR}}, `{"serviceFunctionChainList":[{"serviceFunctionChainNo":"4"}]}`},
		detail,
		connectStep{"changeServiceFunctionChainConfiguration", url.Values{"serviceFunctionChainNo": {"4"}, "destinationCidrBlockList.1": {testCIDR}}, ""},
		connectStep{"setServiceFunctionChainDescription", url.Values{"serviceFunctionChainNo": {"4"}, "serviceFunctionChainDescription": {"note"}}, ""},
		connectStep{"changeServiceFunctionChainConfiguration", url.Values{"serviceFunctionChainNo": {"4"}, "chainList.1.targetTypeCode": {"TRANSITVPCCONNECT"}, "chainList.1.targetNo": {"3"}}, ""},
		connectStep{"deleteServiceFunctionChain", idQuery, ""},
	)
	id, err := h.Create(ctx, c, m)
	if err != nil || id != "4" {
		t.Fatalf("create: %s %v", id, err)
	}
	o, err := h.Observe(ctx, c, m, id)
	if err != nil || !o.Exists || !o.Ready || o.UpToDate {
		t.Fatalf("observe: %+v %v", o, err)
	}
	if err = h.Update(ctx, c, m, id); err != nil {
		t.Fatal(err)
	}
	m.Status.AtProvider.DestinationCidrBlockList = m.Spec.ForProvider.DestinationCidrBlockList
	if err = h.Update(ctx, c, m, id); err != nil {
		t.Fatal(err)
	}
	m.Spec.ForProvider.DestinationCidrBlockList = nil
	m.Spec.ForProvider.ChainList = []api.ServiceFunctionChainTarget{{TargetTypeCode: "TRANSITVPCCONNECT", TargetNo: "3"}}
	if err = h.Update(ctx, c, m, id); err != nil {
		t.Fatal(err)
	}
	if err = h.Delete(ctx, c, m, id); err != nil {
		t.Fatal(err)
	}
}

func TestChainValidation(t *testing.T) {
	for _, targets := range [][]api.ServiceFunctionChainTarget{
		nil, {{TargetTypeCode: "SVR"}, {TargetTypeCode: internetGateway}}, {{TargetTypeCode: "SVR", TargetNo: "1"}, {TargetTypeCode: internetGateway}}, {{TargetTypeCode: internetGateway, TargetNo: "1"}}, {{TargetTypeCode: "LB", TargetNo: "1"}}, {{TargetTypeCode: internetGateway}, {TargetTypeCode: internetGateway}}, {{TargetTypeCode: virtualGateway}},
	} {
		if err := validateChain(api.ServiceFunctionChainParameters{ZoneCode: "KR-1", VpcNo: "1", ChainList: targets}); err == nil {
			t.Errorf("accepted invalid targets: %v", targets)
		}
	}
}

func TestConnectMalformedResult(t *testing.T) {
	for _, body := range []string{`{}`, `{"totalRows":1}`, `{"transitVpcConnectInstanceList":[{},{}]}`, `{"transitVpcConnectInstanceList":[{"transitVpcConnectInstanceNo":"other"}]}`} {
		c := connectionCalls(t, connectStep{"getTransitVpcConnectInstanceDetail", url.Values{connectID: {"3"}}, body})
		if _, err := (connectHandler{}).Observe(t.Context(), c, &api.TransitVpcConnect{}, "3"); err == nil {
			t.Errorf("accepted malformed response %s", body)
		}
	}
}

const testCIDR = "10.0.0.0/8"
