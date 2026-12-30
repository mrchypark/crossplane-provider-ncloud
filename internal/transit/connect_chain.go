// SPDX-License-Identifier: Apache-2.0

package transit

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"slices"
	"strconv"

	api "github.com/mrchypark/crossplane-provider-ncloud/apis/namespaced/transit/v1alpha1"
)

func validateChainTarget(t api.ServiceFunctionChainTarget, i int, last bool) error {
	switch t.TargetTypeCode {
	case "SVR", "LB", "TRANSITVPCCONNECT", internetGateway, virtualGateway, "POGW", "NATGW", "OGW":
	default:
		return fmt.Errorf("chainList.%d: unknown target type", i+1)
	}
	hop := t.TargetTypeCode == "SVR" || t.TargetTypeCode == "LB"
	if hop == last {
		return errors.New("only SVR or LB may precede the final non-SVR, non-LB target")
	}
	if (t.TargetTypeCode == internetGateway) != (t.TargetNo == "") {
		return fmt.Errorf("chainList.%d: targetNo is required except for IGW, where it must be omitted", i+1)
	}
	if t.TargetTypeCode == "SVR" && t.IngressNetworkInterfaceNo == "" {
		return fmt.Errorf("chainList.%d: SVR requires ingressNetworkInterfaceNo", i+1)
	}
	return nil
}

func validateChain(p api.ServiceFunctionChainParameters) error {
	if p.VpcNo == "" || p.ZoneCode == "" || len(p.ChainList) < 1 || len(p.ChainList) > 5 {
		return errors.New("a transit VPC, zone and 1-5 targets are required")
	}
	for i, t := range p.ChainList {
		if err := validateChainTarget(t, i, i == len(p.ChainList)-1); err != nil {
			return err
		}
	}
	if err := validateDestinations(p.DestinationCidrBlockList); err != nil {
		return err
	}
	return checkDescription(p.ServiceFunctionChainDescription)
}

func validateDestinations(blocks []string) error {
	if blocks != nil && len(blocks) == 0 {
		return errors.New("empty destinations cannot be submitted; omit to leave unmanaged")
	}
	for _, block := range blocks {
		prefix, err := netip.ParsePrefix(block)
		if err != nil || !prefix.Addr().Is4() {
			return fmt.Errorf("invalid IPv4 destination %q", block)
		}
	}
	return nil
}

// Replacement is per list. Do not send unchanged lists, especially when
// destinations are omitted and managed outside Crossplane.
func chainChanges(p api.ServiceFunctionChainParameters, a api.ServiceFunctionChainObservation) url.Values {
	q := url.Values{}
	if !slices.EqualFunc(p.ChainList, a.ChainList, func(t api.ServiceFunctionChainTarget, o api.ServiceFunctionChainTargetObservation) bool {
		return t.TargetTypeCode == o.TargetType.Code && t.TargetNo == o.TargetNo && t.IngressNetworkInterfaceNo == o.IngressNetworkInterfaceNo
	}) {
		for i, t := range p.ChainList {
			key := "chainList." + strconv.Itoa(i+1) + "."
			q.Set(key+"targetTypeCode", t.TargetTypeCode)
			putOptional(q, key+"targetNo", t.TargetNo)
			putOptional(q, key+"ingressNetworkInterfaceNo", t.IngressNetworkInterfaceNo)
		}
	}
	if len(p.DestinationCidrBlockList) > 0 && !slices.Equal(slices.Sorted(slices.Values(p.DestinationCidrBlockList)), slices.Sorted(slices.Values(a.DestinationCidrBlockList))) {
		for i, d := range p.DestinationCidrBlockList {
			q.Set("destinationCidrBlockList."+strconv.Itoa(i+1), d)
		}
	}
	return q
}

func checkChainName(ctx context.Context, c API, p api.ServiceFunctionChainParameters) error {
	if p.ServiceFunctionChainName != "" {
		existing, err := fetchChains(ctx, c, "getServiceFunctionChainList", url.Values{"serviceFunctionChainName": {p.ServiceFunctionChainName}})
		if err != nil {
			return err
		}
		// The name filter is a substring match.
		for _, a := range existing {
			if a.ServiceFunctionChainName == p.ServiceFunctionChainName && a.VpcNo == p.VpcNo && a.ZoneCode == p.ZoneCode {
				return errors.New("chain already exists; import by external name")
			}
		}
	}
	return nil
}

func (chainHandler) Create(ctx context.Context, c API, m *api.ServiceFunctionChain) (string, error) {
	p := m.Spec.ForProvider
	if err := validateChain(p); err != nil {
		return "", err
	}
	if err := checkChainName(ctx, c, p); err != nil {
		return "", err
	}
	q := chainChanges(p, api.ServiceFunctionChainObservation{})
	q.Set("zoneCode", p.ZoneCode)
	q.Set("vpcNo", p.VpcNo)
	putOptional(q, "serviceFunctionChainName", p.ServiceFunctionChainName)
	if p.ServiceFunctionChainDescription != nil {
		q.Set(chainDesc, *p.ServiceFunctionChainDescription)
	}
	items, err := fetchChains(ctx, c, "createServiceFunctionChain", q)
	if err != nil {
		return "", err
	}
	if len(items) != 1 || items[0].ServiceFunctionChainNo == "" {
		return "", errors.New("expected one new chain with a chain number")
	}
	return items[0].ServiceFunctionChainNo, nil
}

func matchesChain(p api.ServiceFunctionChainParameters, a api.ServiceFunctionChainObservation, id string) bool {
	return a.ServiceFunctionChainNo == id && a.VpcNo == p.VpcNo && a.ZoneCode == p.ZoneCode &&
		(p.ServiceFunctionChainName == "" || a.ServiceFunctionChainName == p.ServiceFunctionChainName)
}

func (chainHandler) Observe(ctx context.Context, c API, m *api.ServiceFunctionChain, id string) (Observation, error) {
	items, err := fetchChains(ctx, c, "getServiceFunctionChainDetail", url.Values{chainID: {id}})
	if err != nil || len(items) == 0 {
		return Observation{}, err
	}
	p := m.Spec.ForProvider
	a := items[0]
	if len(items) != 1 || !matchesChain(p, a, id) {
		return Observation{}, errors.New("chain identity does not match immutable VPC, zone, name or external name")
	}
	slices.SortStableFunc(a.ChainList, func(x, y api.ServiceFunctionChainTargetObservation) int { return cmp.Compare(x.Order, y.Order) })
	m.Status.AtProvider = a
	ready := a.ServiceFunctionChainStatus.Code == statusRunning
	description := descriptionChanged(p.ServiceFunctionChainDescription, a.ServiceFunctionChainDescription)
	return Observation{Exists: true, Ready: ready, UpToDate: !ready || (!description && len(chainChanges(p, a)) == 0)}, nil
}

func (chainHandler) Update(ctx context.Context, c API, m *api.ServiceFunctionChain, id string) error {
	p, a := m.Spec.ForProvider, m.Status.AtProvider
	if a.ServiceFunctionChainStatus.Code != statusRunning {
		return nil
	}
	if err := validateChain(p); err != nil {
		return err
	}
	if q := chainChanges(p, a); len(q) > 0 {
		q.Set(chainID, id)
		return c.Call(ctx, "changeServiceFunctionChainConfiguration", q, &struct{}{})
	}
	if d := p.ServiceFunctionChainDescription; d != nil && *d != a.ServiceFunctionChainDescription {
		return c.Call(ctx, "setServiceFunctionChainDescription", url.Values{chainID: {id}, chainDesc: {*d}}, &struct{}{})
	}
	return nil
}

func (chainHandler) Delete(ctx context.Context, c API, m *api.ServiceFunctionChain, id string) error {
	if m.Status.AtProvider.ServiceFunctionChainStatus.Code == "TERMTING" {
		return nil
	}
	return c.Call(ctx, "deleteServiceFunctionChain", url.Values{chainID: {id}}, &struct{}{})
}
