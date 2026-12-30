// SPDX-License-Identifier: Apache-2.0

package transit

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"net/url"

	api "github.com/mrchypark/crossplane-provider-ncloud/apis/namespaced/transit/v1alpha1"
)

type transitVpcHandler struct{}
type sfcSubnetHandler struct{}

func init() {
	Register(&api.TransitVpc{}, transitVpcHandler{})
	Register(&api.SfcSubnet{}, sfcSubnetHandler{})
}

func validateNetworkCIDR(s string) error {
	p, err := netip.ParsePrefix(s)
	if err != nil || !p.Addr().Is4() || !p.Addr().IsPrivate() || p.Bits() < 16 || p.Bits() > 28 || p != p.Masked() {
		return fmt.Errorf("expected a private IPv4 network with prefix /16 through /28, got %q", s)
	}
	return nil
}

type networkCode struct {
	Code string `json:"code"`
}

type networkVpc struct {
	VpcNo         string      `json:"vpcNo"`
	VpcName       string      `json:"vpcName"`
	IPv4CidrBlock string      `json:"ipv4CidrBlock"`
	VpcStatus     networkCode `json:"vpcStatus"`
	VpcType       networkCode `json:"vpcType"`
}

type networkSubnet struct {
	SubnetNo     string      `json:"subnetNo"`
	VpcNo        string      `json:"vpcNo"`
	ZoneCode     string      `json:"zoneCode"`
	SubnetName   string      `json:"subnetName"`
	Subnet       string      `json:"subnet"`
	NetworkAclNo string      `json:"networkAclNo"`
	SubnetStatus networkCode `json:"subnetStatus"`
	SubnetType   networkCode `json:"subnetType"`
	UsageType    networkCode `json:"usageType"`
}

func (s networkSubnet) matches(p api.SfcSubnetParameters) bool {
	return s.Subnet == p.Subnet && s.ZoneCode == p.ZoneCode &&
		s.NetworkAclNo == p.NetworkAclNo && (p.SubnetName == "" || s.SubnetName == p.SubnetName)
}

// Only an explicit empty detail result means absent. Never trigger a
// second creation on malformed, missing or ambiguous response data.
func networkResult[T any](rows []T, total *int) (*T, error) {
	if total != nil && *total != len(rows) {
		return nil, errors.New("network response totalRows does not match list")
	}
	switch len(rows) {
	case 0:
		if rows == nil && total == nil {
			return nil, errors.New("missing network response list")
		}
		return nil, nil
	case 1:
		return &rows[0], nil
	default:
		return nil, errors.New("ambiguous network response")
	}
}

func (transitVpcHandler) Create(ctx context.Context, c API, v *api.TransitVpc) (string, error) {
	p := v.Spec.ForProvider
	if err := validateNetworkCIDR(p.IPv4CidrBlock); err != nil {
		return "", err
	}
	q := url.Values{"ipv4CidrBlock": {p.IPv4CidrBlock}, "vpcTypeCode": {"TRANSIT"}}
	if p.VpcName != "" {
		q.Set("vpcName", p.VpcName)
	}
	var out struct {
		CreateVpcResponse struct{ VpcList []networkVpc }
	}
	if err := c.Call(ctx, "createVpc", q, &out); err != nil {
		return "", err
	}
	rows := out.CreateVpcResponse.VpcList
	if len(rows) != 1 || rows[0].VpcNo == "" {
		return "", errors.New("createVpc: expected one VPC number")
	}
	return rows[0].VpcNo, nil
}

func (transitVpcHandler) Observe(ctx context.Context, c API, v *api.TransitVpc, id string) (Observation, error) {
	var out struct {
		GetVpcDetailResponse struct {
			VpcList   []networkVpc
			TotalRows *int
		}
	}
	if err := c.Call(ctx, "getVpcDetail", url.Values{"vpcNo": {id}}, &out); err != nil {
		return Observation{}, err
	}
	r := out.GetVpcDetailResponse
	row, err := networkResult(r.VpcList, r.TotalRows)
	if err != nil || row == nil {
		return Observation{}, err
	}
	// The documented Vpc detail model does not always include vpcType.
	if row.VpcNo != id || (row.VpcType.Code != "" && row.VpcType.Code != "TRANSIT") {
		return Observation{}, fmt.Errorf("getVpcDetail: expected Transit VPC %q", id)
	}
	v.Status.AtProvider = api.TransitVpcObservation{
		VpcNo: row.VpcNo, VpcName: row.VpcName, IPv4CidrBlock: row.IPv4CidrBlock,
		VpcStatus: row.VpcStatus.Code, VpcTypeCode: row.VpcType.Code,
	}
	p := v.Spec.ForProvider
	match := row.IPv4CidrBlock == p.IPv4CidrBlock && (p.VpcName == "" || row.VpcName == p.VpcName)
	return Observation{Exists: true, Ready: row.VpcStatus.Code == statusRunning, UpToDate: match}, nil
}

func (transitVpcHandler) Update(context.Context, API, *api.TransitVpc, string) error {
	return errors.New("transit VPC parameters are immutable; create a new TransitVpc to change them")
}

func (transitVpcHandler) Delete(ctx context.Context, c API, _ *api.TransitVpc, id string) error {
	return c.Call(ctx, "deleteVpc", url.Values{"vpcNo": {id}}, &struct{}{})
}

func (sfcSubnetHandler) Create(ctx context.Context, c API, v *api.SfcSubnet) (string, error) {
	p := v.Spec.ForProvider
	if err := validateNetworkCIDR(p.Subnet); err != nil {
		return "", err
	}
	q := url.Values{
		"vpcNo": {p.VpcNo}, "zoneCode": {p.ZoneCode}, "subnet": {p.Subnet},
		"networkAclNo": {p.NetworkAclNo}, "subnetTypeCode": {"PUBLIC"}, "usageTypeCode": {serviceChain},
	}
	if p.SubnetName != "" {
		q.Set("subnetName", p.SubnetName)
	}
	var out struct {
		CreateSubnetResponse struct{ SubnetList []networkSubnet }
	}
	if err := c.Call(ctx, "createSubnet", q, &out); err != nil {
		return "", err
	}
	rows := out.CreateSubnetResponse.SubnetList
	if len(rows) != 1 || rows[0].SubnetNo == "" {
		return "", errors.New("createSubnet: expected one subnet number")
	}
	return rows[0].SubnetNo, nil
}

func (sfcSubnetHandler) Observe(ctx context.Context, c API, v *api.SfcSubnet, id string) (Observation, error) {
	var out struct {
		GetSubnetDetailResponse struct {
			SubnetList []networkSubnet
			TotalRows  *int
		}
	}
	if err := c.Call(ctx, "getSubnetDetail", url.Values{"subnetNo": {id}}, &out); err != nil {
		return Observation{}, err
	}
	r := out.GetSubnetDetailResponse
	row, err := networkResult(r.SubnetList, r.TotalRows)
	if err != nil || row == nil {
		return Observation{}, err
	}
	p := v.Spec.ForProvider
	if row.SubnetNo != id || row.VpcNo != p.VpcNo || row.SubnetType.Code != "PUBLIC" || row.UsageType.Code != serviceChain {
		return Observation{}, fmt.Errorf("getSubnetDetail: expected public SFC subnet %q in VPC %q", id, p.VpcNo)
	}
	v.Status.AtProvider = api.SfcSubnetObservation{
		SubnetNo: row.SubnetNo, VpcNo: row.VpcNo, SubnetName: row.SubnetName, Subnet: row.Subnet,
		ZoneCode: row.ZoneCode, NetworkAclNo: row.NetworkAclNo, SubnetStatus: row.SubnetStatus.Code,
		SubnetTypeCode: row.SubnetType.Code, UsageTypeCode: row.UsageType.Code,
	}
	return Observation{Exists: true, Ready: row.SubnetStatus.Code == statusRunning, UpToDate: row.matches(p)}, nil
}

func (sfcSubnetHandler) Update(context.Context, API, *api.SfcSubnet, string) error {
	return errors.New("SFC subnet parameters are immutable; create a new SfcSubnet to change them")
}

func (sfcSubnetHandler) Delete(ctx context.Context, c API, _ *api.SfcSubnet, id string) error {
	return c.Call(ctx, "deleteSubnet", url.Values{"subnetNo": {id}}, &struct{}{})
}
