// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	v2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EndpointRoute directs an IPv4 prefix to an endpoint or service function chain.
// +kubebuilder:validation:XValidation:rule="(self.targetTypeCode == 'IGW') != has(self.targetNo)",message="targetNo is required except for IGW, where it must be omitted"
type EndpointRoute struct {
	DestinationCIDRBlock string `json:"destinationCidrBlock"`
	// +kubebuilder:validation:Enum=IGW;VGW;TRANSITVPCCONNECT;SFC;POGW;NATGW;OGW
	TargetTypeCode string `json:"targetTypeCode"`
	// +kubebuilder:validation:MinLength=1
	TargetNo string `json:"targetNo,omitempty"`
}

// EndpointPropagation identifies a source of propagated routes.
type EndpointPropagation struct {
	// +kubebuilder:validation:MinLength=1
	TargetTypeCode string `json:"targetTypeCode"`
	// +kubebuilder:validation:MinLength=1
	TargetNo string `json:"targetNo"`
}

// EndpointRouteTableParameters defines the desired table and optional managed sets.
// +kubebuilder:validation:XValidation:rule="!(self.endpointRouteTableTypeCode in ['IGW','POGW']) || !has(self.targetNoList)",message="IGW and POGW associations cannot be managed"
type EndpointRouteTableParameters struct {
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="vpcNo is immutable"
	VPCNo string `json:"vpcNo"`
	// +kubebuilder:validation:Enum=IGW;VGW;TRANSITVPCCONNECT;POGW;OGW;NATGW
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="endpointRouteTableTypeCode is immutable"
	EndpointRouteTableTypeCode string `json:"endpointRouteTableTypeCode"`
	// Assigned by Ncloud when omitted. Cannot be renamed.
	// +kubebuilder:validation:Pattern="^[a-z][a-z0-9-]{1,28}[a-z0-9]$"
	EndpointRouteTableName string `json:"endpointRouteTableName,omitempty"`
	// Omit to leave unmanaged; set to an empty string to clear. Maximum 1000 bytes.
	EndpointRouteTableDescription *string `json:"endpointRouteTableDescription,omitempty"`
	// Associated target numbers. Omit to leave unmanaged; [] detaches all.
	// +listType=set
	TargetNoList *[]string `json:"targetNoList,omitempty"`
	// Static routes. Omit to leave unmanaged; [] removes all.
	// +listType=map
	// +listMapKey=destinationCidrBlock
	RouteList *[]EndpointRoute `json:"routeList,omitempty"`
	// Propagation sources. Omit to leave unmanaged; [] removes all.
	// +listType=map
	// +listMapKey=targetTypeCode
	// +listMapKey=targetNo
	PropagationList *[]EndpointPropagation `json:"propagationList,omitempty"`
}

// EndpointRouteTableObservation reports the remote table and its current targets.
type EndpointRouteTableObservation struct {
	EndpointRouteTableNo          string                `json:"endpointRouteTableNo,omitempty"`
	EndpointRouteTableName        string                `json:"endpointRouteTableName,omitempty"`
	VPCNo                         string                `json:"vpcNo,omitempty"`
	EndpointRouteTableTypeCode    string                `json:"endpointRouteTableTypeCode,omitempty"`
	EndpointRouteTableStatusCode  string                `json:"endpointRouteTableStatusCode,omitempty"`
	EndpointRouteTableDescription string                `json:"endpointRouteTableDescription,omitempty"`
	TargetNoList                  []string              `json:"targetNoList,omitempty"`
	RouteList                     []EndpointRoute       `json:"routeList,omitempty"`
	PropagationList               []EndpointPropagation `json:"propagationList,omitempty"`
}

// EndpointRouteTableSpec defines the desired state.
type EndpointRouteTableSpec struct {
	v2.ManagedResourceSpec `json:",inline"`
	ForProvider            EndpointRouteTableParameters `json:"forProvider"`
}

// EndpointRouteTableStatus defines the observed state.
type EndpointRouteTableStatus struct {
	v2.ManagedResourceStatus `json:",inline"`
	AtProvider               EndpointRouteTableObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,ncloud}
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="ID",type="string",JSONPath=".status.atProvider.endpointRouteTableNo"

// EndpointRouteTable manages an Ncloud VPC endpoint route table.
type EndpointRouteTable struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              EndpointRouteTableSpec   `json:"spec"`
	Status            EndpointRouteTableStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// EndpointRouteTableList contains endpoint route tables.
type EndpointRouteTableList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []EndpointRouteTable `json:"items"`
}
