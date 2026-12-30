// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	v2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type TransitCode struct {
	Code     string `json:"code,omitempty"`
	CodeName string `json:"codeName,omitempty"`
}

// +kubebuilder:validation:XValidation:rule="has(self.transitVpcLoginId) == has(self.transitVpcName)",message="provide both transitVpcLoginId and transitVpcName for cross-account requests"
type TransitVpcConnectParameters struct {
	// +kubebuilder:validation:MinLength=1
	NormalVpcNo string `json:"normalVpcNo"`
	// +kubebuilder:validation:MinLength=1
	TransitVpcNo string `json:"transitVpcNo"`
	// +kubebuilder:validation:Pattern="^[a-z][a-z0-9-]{1,28}[a-z0-9]$"
	TransitVpcConnectName        string  `json:"transitVpcConnectName,omitempty"`
	TransitVpcConnectDescription *string `json:"transitVpcConnectDescription,omitempty"`
	// Transit VPC owner's email for cross-account requests.
	TransitVpcLoginID string `json:"transitVpcLoginId,omitempty"`
	TransitVpcName    string `json:"transitVpcName,omitempty"`
	// Only for an imported request awaiting confirmation by the transit owner.
	// Omit to take no action; false explicitly rejects the request.
	IsAccept *bool `json:"isAccept,omitempty"`
}

type TransitVpcConnectObservation struct {
	TransitVpcConnectInstanceNo     string      `json:"transitVpcConnectInstanceNo,omitempty"`
	TransitVpcConnectName           string      `json:"transitVpcConnectName,omitempty"`
	TransitVpcConnectDescription    string      `json:"transitVpcConnectDescription,omitempty"`
	TransitVpcConnectInstanceStatus TransitCode `json:"transitVpcConnectInstanceStatus,omitempty"`
	NormalVpcNo                     string      `json:"normalVpcNo,omitempty"`
	NormalVpcName                   string      `json:"normalVpcName,omitempty"`
	TransitVpcNo                    string      `json:"transitVpcNo,omitempty"`
	TransitVpcName                  string      `json:"transitVpcName,omitempty"`
	RegionCode                      string      `json:"regionCode,omitempty"`
	IsWaitingConfirm                bool        `json:"isWaitingConfirm,omitempty"`
	IsCancelable                    bool        `json:"isCancelable,omitempty"`
}

type ServiceFunctionChainTarget struct {
	// +kubebuilder:validation:Enum=SVR;LB;TRANSITVPCCONNECT;IGW;VGW;POGW;NATGW;OGW
	TargetTypeCode string `json:"targetTypeCode"`
	// Required except for IGW.
	TargetNo string `json:"targetNo,omitempty"`
	// Required for SVR.
	IngressNetworkInterfaceNo string `json:"ingressNetworkInterfaceNo,omitempty"`
}

type ServiceFunctionChainParameters struct {
	// +kubebuilder:validation:MinLength=1
	ZoneCode string `json:"zoneCode"`
	// Transit VPC number.
	// +kubebuilder:validation:MinLength=1
	VpcNo string `json:"vpcNo"`
	// +kubebuilder:validation:Pattern="^[a-z][a-z0-9-]{1,28}[a-z0-9]$"
	ServiceFunctionChainName        string  `json:"serviceFunctionChainName,omitempty"`
	ServiceFunctionChainDescription *string `json:"serviceFunctionChainDescription,omitempty"`
	// Ordered SVR or LB hops followed by exactly one egress target.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=5
	ChainList []ServiceFunctionChainTarget `json:"chainList"`
	// Omit to leave destinations unmanaged. When supplied, replaces the whole list.
	// +kubebuilder:validation:MinItems=1
	DestinationCidrBlockList []string `json:"destinationCidrBlockList,omitempty"`
}

type ServiceFunctionChainObservation struct {
	ServiceFunctionChainNo          string                                  `json:"serviceFunctionChainNo,omitempty"`
	ServiceFunctionChainName        string                                  `json:"serviceFunctionChainName,omitempty"`
	ServiceFunctionChainDescription string                                  `json:"serviceFunctionChainDescription,omitempty"`
	ServiceFunctionChainStatus      TransitCode                             `json:"serviceFunctionChainStatus,omitempty"`
	RegionCode                      string                                  `json:"regionCode,omitempty"`
	ZoneCode                        string                                  `json:"zoneCode,omitempty"`
	VpcNo                           string                                  `json:"vpcNo,omitempty"`
	VpcName                         string                                  `json:"vpcName,omitempty"`
	ChainList                       []ServiceFunctionChainTargetObservation `json:"chainList,omitempty"`
	DestinationCidrBlockList        []string                                `json:"destinationCidrBlockList,omitempty"`
}

type ServiceFunctionChainTargetObservation struct {
	Order                     int32       `json:"order,omitempty"`
	TargetType                TransitCode `json:"targetType,omitempty"`
	TargetNo                  string      `json:"targetNo,omitempty"`
	TargetName                string      `json:"targetName,omitempty"`
	IngressNetworkInterfaceNo string      `json:"ingressNetworkInterfaceNo,omitempty"`
}

type TransitVpcConnectSpec struct {
	v2.ManagedResourceSpec `json:",inline"`
	ForProvider            TransitVpcConnectParameters `json:"forProvider"`
}

type TransitVpcConnectStatus struct {
	v2.ManagedResourceStatus `json:",inline"`
	AtProvider               TransitVpcConnectObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,ncloud}
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
type TransitVpcConnect struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              TransitVpcConnectSpec   `json:"spec"`
	Status            TransitVpcConnectStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type TransitVpcConnectList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []TransitVpcConnect `json:"items"`
}

type ServiceFunctionChainSpec struct {
	v2.ManagedResourceSpec `json:",inline"`
	ForProvider            ServiceFunctionChainParameters `json:"forProvider"`
}

type ServiceFunctionChainStatus struct {
	v2.ManagedResourceStatus `json:",inline"`
	AtProvider               ServiceFunctionChainObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,ncloud}
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
type ServiceFunctionChain struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              ServiceFunctionChainSpec   `json:"spec"`
	Status            ServiceFunctionChainStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type ServiceFunctionChainList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ServiceFunctionChain `json:"items"`
}
