// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	v2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// TransitVpcParameters configures a VPC with vpcTypeCode TRANSIT.
type TransitVpcParameters struct {
	// VpcName is assigned by Ncloud if omitted.
	// +kubebuilder:validation:Pattern="^[a-zA-Z][a-zA-Z0-9-]{1,28}[a-zA-Z0-9]$"
	VpcName string `json:"vpcName,omitempty"`
	// IPv4CidrBlock is a private IPv4 network with a /16 through /28 prefix.
	// +kubebuilder:validation:MinLength=1
	IPv4CidrBlock string `json:"ipv4CidrBlock"`
}

type TransitVpcObservation struct {
	VpcNo         string `json:"vpcNo,omitempty"`
	VpcName       string `json:"vpcName,omitempty"`
	IPv4CidrBlock string `json:"ipv4CidrBlock,omitempty"`
	VpcStatus     string `json:"vpcStatus,omitempty"`
	VpcTypeCode   string `json:"vpcTypeCode,omitempty"`
}

type TransitVpcSpec struct {
	v2.ManagedResourceSpec `json:",inline"`
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="Transit VPC creation parameters are immutable"
	ForProvider TransitVpcParameters `json:"forProvider"`
}

type TransitVpcStatus struct {
	v2.ManagedResourceStatus `json:",inline"`
	AtProvider               TransitVpcObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,ncloud}

// TransitVpc manages a Transit VPC by its Ncloud VPC number.
type TransitVpc struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              TransitVpcSpec   `json:"spec"`
	Status            TransitVpcStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type TransitVpcList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []TransitVpc `json:"items"`
}

// SfcSubnetParameters configures a PUBLIC service function chain subnet.
type SfcSubnetParameters struct {
	// VpcNo identifies the parent Transit VPC.
	// +kubebuilder:validation:Pattern="^[0-9]+$"
	VpcNo string `json:"vpcNo"`
	// +kubebuilder:validation:MinLength=1
	ZoneCode string `json:"zoneCode"`
	// SubnetName is assigned by Ncloud if omitted.
	// +kubebuilder:validation:Pattern="^[a-z][a-z0-9-]{1,28}[a-z0-9]$"
	SubnetName string `json:"subnetName,omitempty"`
	// Subnet is a private IPv4 network within the Transit VPC (/16 through /28).
	// +kubebuilder:validation:MinLength=1
	Subnet string `json:"subnet"`
	// +kubebuilder:validation:Pattern="^[0-9]+$"
	NetworkAclNo string `json:"networkAclNo"`
}

type SfcSubnetObservation struct {
	VpcNo          string `json:"vpcNo,omitempty"`
	SubnetNo       string `json:"subnetNo,omitempty"`
	SubnetName     string `json:"subnetName,omitempty"`
	Subnet         string `json:"subnet,omitempty"`
	ZoneCode       string `json:"zoneCode,omitempty"`
	NetworkAclNo   string `json:"networkAclNo,omitempty"`
	SubnetStatus   string `json:"subnetStatus,omitempty"`
	SubnetTypeCode string `json:"subnetTypeCode,omitempty"`
	UsageTypeCode  string `json:"usageTypeCode,omitempty"`
}

type SfcSubnetSpec struct {
	v2.ManagedResourceSpec `json:",inline"`
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="SFC subnet creation parameters are immutable"
	ForProvider SfcSubnetParameters `json:"forProvider"`
}

type SfcSubnetStatus struct {
	v2.ManagedResourceStatus `json:",inline"`
	AtProvider               SfcSubnetObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,ncloud}

// SfcSubnet manages a public SFC subnet in a Transit VPC.
type SfcSubnet struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              SfcSubnetSpec   `json:"spec"`
	Status            SfcSubnetStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type SfcSubnetList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SfcSubnet `json:"items"`
}
