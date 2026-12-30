// SPDX-License-Identifier: Apache-2.0

package transit

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"

	api "github.com/mrchypark/crossplane-provider-ncloud/apis/namespaced/transit/v1alpha1"
)

type connectHandler struct{}
type chainHandler struct{}

func init() {
	Register(&api.TransitVpcConnect{}, connectHandler{})
	Register(&api.ServiceFunctionChain{}, chainHandler{})
}

const (
	connectID   = "transitVpcConnectInstanceNo"
	connectDesc = "transitVpcConnectDescription"
	chainID     = "serviceFunctionChainNo"
	chainDesc   = "serviceFunctionChainDescription"
)

type connectRows struct {
	TotalRows *int                               `json:"totalRows"`
	Items     []api.TransitVpcConnectObservation `json:"transitVpcConnectInstanceList"`
}

type chainRows struct {
	TotalRows *int                                  `json:"totalRows"`
	Items     []api.ServiceFunctionChainObservation `json:"serviceFunctionChainList"`
}

// Never interpret a missing wrapper or a truncated, unpaged result as absence.
func fetchTransitRows[R any](ctx context.Context, c API, op string, q url.Values, rows func(R) (*int, int)) (R, error) {
	var response map[string]R
	var zero R
	if err := c.Call(ctx, op, q, &response); err != nil {
		return zero, err
	}
	r, ok := response[op+"Response"]
	count, n := rows(r)
	if !ok || (count == nil && n == 0) || (count != nil && *count != n) {
		return zero, fmt.Errorf("%s: incomplete result", op)
	}
	return r, nil
}

func fetchConnections(ctx context.Context, c API, op string, q url.Values) ([]api.TransitVpcConnectObservation, error) {
	r, err := fetchTransitRows(ctx, c, op, q, func(r connectRows) (*int, int) { return r.TotalRows, len(r.Items) })
	return r.Items, err
}

func fetchChains(ctx context.Context, c API, op string, q url.Values) ([]api.ServiceFunctionChainObservation, error) {
	r, err := fetchTransitRows(ctx, c, op, q, func(r chainRows) (*int, int) { return r.TotalRows, len(r.Items) })
	return r.Items, err
}

func putOptional(q url.Values, key, value string) {
	if value != "" {
		q.Set(key, value)
	}
}

func checkDescription(description *string) error {
	if description != nil && len(*description) > 1000 {
		return errors.New("description exceeds 1000 bytes")
	}
	return nil
}

func validateConnection(p api.TransitVpcConnectParameters) error {
	if p.IsAccept != nil {
		return errors.New("isAccept requires importing a pending connection by external name")
	}
	if p.TransitVpcNo == "" || p.NormalVpcNo == "" || (p.TransitVpcName == "") != (p.TransitVpcLoginID == "") {
		return errors.New("both VPC numbers and paired cross-account parameters are required")
	}
	return checkDescription(p.TransitVpcConnectDescription)
}

func (connectHandler) Create(ctx context.Context, c API, m *api.TransitVpcConnect) (string, error) {
	p := m.Spec.ForProvider
	if err := validateConnection(p); err != nil {
		return "", err
	}
	q := url.Values{"transitVpcNo": {p.TransitVpcNo}, "normalVpcNo": {p.NormalVpcNo}}
	existing, err := fetchConnections(ctx, c, "getTransitVpcConnectInstanceList", q)
	if err != nil {
		return "", err
	}
	if len(existing) > 0 {
		return "", errors.New("connection already exists for this VPC pair; import by external name")
	}
	putOptional(q, "transitVpcConnectName", p.TransitVpcConnectName)
	putOptional(q, "transitVpcName", p.TransitVpcName)
	putOptional(q, "transitVpcLoginId", p.TransitVpcLoginID)
	if p.TransitVpcConnectDescription != nil {
		q.Set(connectDesc, *p.TransitVpcConnectDescription)
	}
	items, err := fetchConnections(ctx, c, "createTransitVpcConnectInstance", q)
	if err != nil {
		return "", err
	}
	if len(items) != 1 || items[0].TransitVpcConnectInstanceNo == "" {
		return "", errors.New("expected one new connection with an instance number")
	}
	return items[0].TransitVpcConnectInstanceNo, nil
}

func matchesConnection(p api.TransitVpcConnectParameters, a api.TransitVpcConnectObservation, id string) bool {
	return a.TransitVpcConnectInstanceNo == id && a.NormalVpcNo == p.NormalVpcNo && a.TransitVpcNo == p.TransitVpcNo &&
		(p.TransitVpcConnectName == "" || a.TransitVpcConnectName == p.TransitVpcConnectName) &&
		(p.TransitVpcName == "" || a.TransitVpcName == p.TransitVpcName)
}

func (connectHandler) Observe(ctx context.Context, c API, m *api.TransitVpcConnect, id string) (Observation, error) {
	items, err := fetchConnections(ctx, c, "getTransitVpcConnectInstanceDetail", url.Values{connectID: {id}})
	if err != nil || len(items) == 0 {
		return Observation{}, err
	}
	p := m.Spec.ForProvider
	a := items[0]
	if len(items) != 1 || !matchesConnection(p, a, id) {
		return Observation{}, errors.New("connection identity does not match immutable VPC pair, name or external name")
	}
	m.Status.AtProvider = a
	ready := a.TransitVpcConnectInstanceStatus.Code == statusRunning && !a.IsWaitingConfirm
	decision := a.IsWaitingConfirm && p.IsAccept != nil
	description := ready && descriptionChanged(p.TransitVpcConnectDescription, a.TransitVpcConnectDescription)
	return Observation{Exists: true, Ready: ready, UpToDate: !decision && !description}, nil
}

func descriptionChanged(d *string, current string) bool {
	return d != nil && *d != current
}

func (connectHandler) Update(ctx context.Context, c API, m *api.TransitVpcConnect, id string) error {
	p, a := m.Spec.ForProvider, m.Status.AtProvider
	q := url.Values{connectID: {id}}
	if a.IsWaitingConfirm && p.IsAccept != nil {
		q.Set("isAccept", strconv.FormatBool(*p.IsAccept))
		return c.Call(ctx, "acceptOrRejectTransitVpcConnect", q, &struct{}{})
	}
	d := p.TransitVpcConnectDescription
	if a.IsWaitingConfirm || a.TransitVpcConnectInstanceStatus.Code != statusRunning || d == nil || *d == a.TransitVpcConnectDescription {
		return nil
	}
	if err := checkDescription(d); err != nil {
		return err
	}
	q.Set(connectDesc, *d)
	return c.Call(ctx, "setTransitVpcConnectDescription", q, &struct{}{})
}

func (connectHandler) Delete(ctx context.Context, c API, m *api.TransitVpcConnect, id string) error {
	if m.Status.AtProvider.TransitVpcConnectInstanceStatus.Code == "TERMTING" {
		return nil
	}
	return c.Call(ctx, "deleteTransitVpcConnectInstance", url.Values{connectID: {id}}, &struct{}{})
}
