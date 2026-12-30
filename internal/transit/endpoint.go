// SPDX-License-Identifier: Apache-2.0

package transit

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strconv"

	api "github.com/mrchypark/crossplane-provider-ncloud/apis/namespaced/transit/v1alpha1"
)

type endpointRouteTableHandler struct{}

func init() {
	Register(&api.EndpointRouteTable{}, endpointRouteTableHandler{})
}

type endpointCode struct {
	Code string `json:"code"`
}
type endpointTarget struct {
	CIDR string       `json:"destinationCidrBlock"`
	Type endpointCode `json:"targetType"`
	No   string       `json:"targetNo"`
}
type endpointTable struct {
	No           string           `json:"endpointRouteTableNo"`
	Name         string           `json:"endpointRouteTableName"`
	VPC          string           `json:"vpcNo"`
	Description  string           `json:"endpointRouteTableDescription"`
	Type         endpointCode     `json:"endpointRouteTableType"`
	Status       endpointCode     `json:"endpointRouteTableStatus"`
	Associations []endpointTarget `json:"associationList"`
	Routes       []endpointTarget `json:"routeList"`
}
type endpointResult struct {
	Total  *int            `json:"totalRows"`
	Tables []endpointTable `json:"endpointRouteTableList"`
}

const (
	endpointID          = "endpointRouteTableNo"
	endpointDescription = "endpointRouteTableDescription"
)

func (endpointRouteTableHandler) Create(ctx context.Context, c API, cr *api.EndpointRouteTable) (string, error) {
	p := &cr.Spec.ForProvider
	if err := validateEndpoint(p); err != nil {
		return "", err
	}
	q := url.Values{"vpcNo": {p.VPCNo}, "endpointRouteTableTypeCode": {p.EndpointRouteTableTypeCode}}
	if p.EndpointRouteTableName != "" {
		q.Set("endpointRouteTableName", p.EndpointRouteTableName)
	}
	if p.EndpointRouteTableDescription != nil {
		q.Set(endpointDescription, *p.EndpointRouteTableDescription)
	}
	var out struct {
		Result endpointResult `json:"createEndpointRouteTableResponse"`
	}
	if err := c.Call(ctx, "createEndpointRouteTable", q, &out); err != nil {
		return "", err
	}
	if len(out.Result.Tables) != 1 || out.Result.Tables[0].No == "" {
		return "", errors.New("expected one created endpoint route table with ID")
	}
	return out.Result.Tables[0].No, nil
}

// Use the exact ID filter for existence; only an explicit empty result
// means absent. Detail is authoritative for associations and static routes.
func readEndpoint(ctx context.Context, c API, id string) (*endpointTable, error) {
	var list struct {
		Result endpointResult `json:"getEndpointRouteTableListResponse"`
	}
	if err := c.Call(ctx, "getEndpointRouteTableList", url.Values{"endpointRouteTableNoList.1": {id}}, &list); err != nil {
		return nil, err
	}
	if list.Result.Total == nil || *list.Result.Total != len(list.Result.Tables) {
		return nil, errors.New("inconsistent endpoint route table list")
	}
	if *list.Result.Total == 0 {
		return nil, nil
	}
	if len(list.Result.Tables) != 1 || list.Result.Tables[0].No != id {
		return nil, fmt.Errorf("ambiguous endpoint route table %s", id)
	}
	return readEndpointDetail(ctx, c, id)
}

func readEndpointDetail(ctx context.Context, c API, id string) (*endpointTable, error) {
	var detail struct {
		Result endpointResult `json:"getEndpointRouteTableDetailResponse"`
	}
	if err := c.Call(ctx, "getEndpointRouteTableDetail", url.Values{endpointID: {id}}, &detail); err != nil {
		return nil, err
	}
	tables := detail.Result.Tables
	if len(tables) != 1 || tables[0].No != id || tables[0].Status.Code == "" {
		return nil, fmt.Errorf("invalid endpoint route table detail for %s", id)
	}
	return &tables[0], nil
}

func readEndpointPropagation(ctx context.Context, c API, id string) ([]api.EndpointPropagation, error) {
	var out struct {
		Result struct {
			No      string           `json:"endpointRouteTableNo"`
			Total   *int             `json:"totalRows"`
			Targets []endpointTarget `json:"propagationList"`
		} `json:"getEndpointRouteTablePropagationListResponse"`
	}
	if err := c.Call(ctx, "getEndpointRouteTablePropagationList", url.Values{endpointID: {id}}, &out); err != nil {
		return nil, err
	}
	r := &out.Result
	if r.No != id || r.Total == nil || *r.Total != len(r.Targets) {
		return nil, fmt.Errorf("invalid propagation list for %s", id)
	}
	targets := make([]api.EndpointPropagation, len(r.Targets))
	for i := range r.Targets {
		t := &r.Targets[i]
		if t.Type.Code == "" || t.No == "" {
			return nil, errors.New("incomplete propagation target")
		}
		targets[i] = api.EndpointPropagation{TargetTypeCode: t.Type.Code, TargetNo: t.No}
	}
	return targets, nil
}

func (t *endpointTable) observation() api.EndpointRouteTableObservation {
	a := api.EndpointRouteTableObservation{
		EndpointRouteTableNo:          t.No,
		EndpointRouteTableName:        t.Name,
		VPCNo:                         t.VPC,
		EndpointRouteTableDescription: t.Description,
		EndpointRouteTableTypeCode:    t.Type.Code,
		EndpointRouteTableStatusCode:  t.Status.Code,
	}
	for i := range t.Associations {
		a.TargetNoList = append(a.TargetNoList, t.Associations[i].No)
	}
	for i := range t.Routes {
		r := &t.Routes[i]
		a.RouteList = append(a.RouteList, api.EndpointRoute{DestinationCIDRBlock: r.CIDR, TargetTypeCode: r.Type.Code, TargetNo: r.No})
	}
	return a
}

func (endpointRouteTableHandler) Observe(ctx context.Context, c API, cr *api.EndpointRouteTable, id string) (Observation, error) {
	t, err := readEndpoint(ctx, c, id)
	if err != nil || t == nil {
		return Observation{}, err
	}
	a := t.observation()
	if t.Status.Code == statusRunning && cr.GetDeletionTimestamp() == nil {
		a.PropagationList, err = readEndpointPropagation(ctx, c, id)
		if err != nil {
			return Observation{}, err
		}
	}
	cr.Status.AtProvider = a
	obs := Observation{Exists: true, UpToDate: true}
	if t.Status.Code != statusRunning || cr.GetDeletionTimestamp() != nil {
		return obs, nil
	}
	op, _, err := endpointChange(&cr.Spec.ForProvider, &a)
	if err != nil {
		return Observation{}, err
	}
	obs.Ready = true
	obs.UpToDate = op == ""
	return obs, nil
}

func (endpointRouteTableHandler) Update(ctx context.Context, c API, cr *api.EndpointRouteTable, id string) error {
	a := &cr.Status.AtProvider
	if a.EndpointRouteTableNo != id || a.EndpointRouteTableStatusCode != statusRunning {
		return errors.New("expected running endpoint route table observation")
	}
	op, q, err := endpointChange(&cr.Spec.ForProvider, a)
	if err != nil || op == "" {
		return err
	}
	q.Set(endpointID, id)
	return c.Call(ctx, op, q, &struct{}{})
}

func (endpointRouteTableHandler) Delete(ctx context.Context, c API, cr *api.EndpointRouteTable, id string) error {
	a := &cr.Status.AtProvider
	if a.EndpointRouteTableNo != id {
		return errors.New("missing endpoint route table observation")
	}
	if a.EndpointRouteTableStatusCode != statusRunning {
		return nil
	}
	p := &cr.Spec.ForProvider
	if err := checkEndpointIdentity(p, a); err != nil {
		return err
	}
	q := url.Values{endpointID: {id}}
	if len(a.TargetNoList) > 0 {
		if p.TargetNoList == nil || a.EndpointRouteTableTypeCode == internetGateway || a.EndpointRouteTableTypeCode == "POGW" {
			return errors.New("detach unmanaged endpoint route table associations before deletion")
		}
		for i, target := range a.TargetNoList {
			endpointAssociation(q, i+1, target)
		}
		return c.Call(ctx, "removeEndpointRouteTableAssociation", q, &struct{}{})
	}
	return c.Call(ctx, "deleteEndpointRouteTable", q, &struct{}{})
}

func validateEndpoint(p *api.EndpointRouteTableParameters) error {
	if p.EndpointRouteTableDescription != nil && len(*p.EndpointRouteTableDescription) > 1000 {
		return errors.New("endpoint route table description exceeds 1000 bytes")
	}
	if p.TargetNoList != nil {
		if p.EndpointRouteTableTypeCode == internetGateway || p.EndpointRouteTableTypeCode == "POGW" {
			return errors.New("IGW and POGW associations are immutable")
		}
		for _, no := range *p.TargetNoList {
			if no == "" {
				return errors.New("empty association target number")
			}
		}
	}
	if p.RouteList != nil {
		return validateEndpointRoutes(*p.RouteList)
	}
	return nil
}

func validateEndpointRoutes(routes []api.EndpointRoute) error {
	for i := range routes {
		r := &routes[i]
		prefix, err := netip.ParsePrefix(r.DestinationCIDRBlock)
		if err != nil || !prefix.Addr().Is4() || prefix.Masked() != prefix {
			return fmt.Errorf("invalid IPv4 network %q", r.DestinationCIDRBlock)
		}
		if (r.TargetTypeCode == internetGateway) != (r.TargetNo == "") {
			return errors.New("route target number required except for IGW, where it must be omitted")
		}
	}
	return nil
}

func checkEndpointIdentity(p *api.EndpointRouteTableParameters, a *api.EndpointRouteTableObservation) error {
	if p.VPCNo != a.VPCNo || p.EndpointRouteTableTypeCode != a.EndpointRouteTableTypeCode || (p.EndpointRouteTableName != "" && p.EndpointRouteTableName != a.EndpointRouteTableName) {
		return errors.New("endpoint route table VPC, type and name cannot be changed")
	}
	return nil
}

// Each mutation may transition RUN to SET. Apply one batch and observe
// again before the next mutation, removing obsolete routes before replacing.
func endpointChange(p *api.EndpointRouteTableParameters, a *api.EndpointRouteTableObservation) (string, url.Values, error) {
	if err := validateEndpoint(p); err != nil {
		return "", nil, err
	}
	if err := checkEndpointIdentity(p, a); err != nil {
		return "", nil, err
	}
	if d := p.EndpointRouteTableDescription; d != nil && *d != a.EndpointRouteTableDescription {
		return "setEndpointRouteTableDescription", url.Values{endpointDescription: {*d}}, nil
	}
	if op, q := endpointDelta("Association", p.TargetNoList, a.TargetNoList, endpointAssociation); op != "" {
		return op, q, nil
	}
	if op, q := endpointDelta("Route", p.RouteList, a.RouteList, endpointRouteParams); op != "" {
		return op, q, nil
	}
	op, q := endpointDelta("Propagation", p.PropagationList, a.PropagationList, endpointPropagationParams)
	return op, q, nil
}

func endpointDelta[T comparable](kind string, want *[]T, have []T, encode func(url.Values, int, T)) (string, url.Values) {
	if want == nil {
		return "", nil
	}
	for _, step := range []struct {
		verb     string
		from, to []T
	}{{"remove", have, *want}, {"add", *want, have}} {
		skip := make(map[T]bool, len(step.to))
		for _, v := range step.to {
			skip[v] = true
		}
		q := url.Values{}
		n := 0
		for _, v := range step.from {
			if !skip[v] {
				n++
				encode(q, n, v)
				skip[v] = true
			}
		}
		if n > 0 {
			return step.verb + "EndpointRouteTable" + kind, q
		}
	}
	return "", nil
}

func endpointAssociation(q url.Values, i int, no string) { q.Set("targetNoList."+strconv.Itoa(i), no) }
func endpointRouteParams(q url.Values, i int, r api.EndpointRoute) {
	key := "routeList." + strconv.Itoa(i) + "."
	q.Set(key+"destinationCidrBlock", r.DestinationCIDRBlock)
	q.Set(key+"targetTypeCode", r.TargetTypeCode)
	if r.TargetNo != "" {
		q.Set(key+"targetNo", r.TargetNo)
	}
}
func endpointPropagationParams(q url.Values, i int, t api.EndpointPropagation) {
	key := "propagationList." + strconv.Itoa(i) + "."
	q.Set(key+"targetTypeCode", t.TargetTypeCode)
	q.Set(key+"targetNo", t.TargetNo)
}
