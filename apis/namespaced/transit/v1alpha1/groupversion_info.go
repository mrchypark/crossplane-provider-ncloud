// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

// +kubebuilder:object:generate=true
// +groupName=transit.ncloud.crossplane.io
// +versionName=v1alpha1
package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// Package type metadata.
const (
	CRDGroup   = "transit.ncloud.crossplane.io"
	CRDVersion = "v1alpha1"
)

var CRDGroupVersion = schema.GroupVersion{Group: CRDGroup, Version: CRDVersion}

// AddToScheme registers the managed resources and their corresponding lists.
func AddToScheme(s *runtime.Scheme) error {
	s.AddKnownTypes(CRDGroupVersion,
		&TransitVpc{}, &TransitVpcList{}, &SfcSubnet{}, &SfcSubnetList{},
		&TransitVpcConnect{}, &TransitVpcConnectList{},
		&ServiceFunctionChain{}, &ServiceFunctionChainList{},
		&EndpointRouteTable{}, &EndpointRouteTableList{})
	metav1.AddToGroupVersion(s, CRDGroupVersion)
	return nil
}
