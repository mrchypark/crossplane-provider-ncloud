# Transit VPC resources

The namespaced group `transit.ncloud.crossplane.io/v1alpha1` uses the [Ncloud VPC API](https://api.ncloud-docs.com/docs/networking-vpc-releasenote) directly. Use the existing [ProviderConfig](../README.md#providerconfig) for credentials, region and site. Public, Gov and Finance gateways are selected by site; check service availability and permissions in the target region before provisioning. The examples use placeholders, not working cloud IDs.

## Provision in dependency order

1. Create a [TransitVpc](../examples/transit/network.yaml) with a private IPv4 CIDR. It sends `vpcTypeCode=TRANSIT`. Wait for Ready and use `status.atProvider.vpcNo` in dependent resources. For normal VPCs continue using the network group.
2. If needed, create an SfcSubnet in that VPC with an ACL from the same VPC. It requests a public subnet with `usageTypeCode=SFC`. The VPC and subnet creation parameters cannot be changed in place.
3. Create a [TransitVpcConnect](../examples/transit/connect.yaml) between the transit and normal VPCs. For a cross-account request, specify the transit owner's login ID and VPC name together. The owner can import a pending request by setting `crossplane.io/external-name` to the connection number and explicitly setting `isAccept` to true or false. Use Observe and Update policies only for this decision; do not let two resources both create or delete the connection.
4. Define a ServiceFunctionChain with an ordered list of targets. A server hop requires its ingress network interface number. The final target is not a server or load balancer. Omit the destination CIDR list if another system manages it.
5. Create an [EndpointRouteTable](../examples/transit/endpoint.yaml). Replace target numbers with actual IDs from the preceding steps. Omit any of `targetNoList`, `routeList` and `propagationList` to leave that set unmanaged. **An explicit empty list removes all entries in that set.** IGW and POGW associations are not mutable. The controller applies one change at a time and waits for the table to return to RUN.

Delete in reverse order. Detach any unmanaged associations before deleting a table. Do not manage a single external resource through both Terraform and this group.

## API coverage

| Kind | Operations from the November 2026 VPC release |
| --- | --- |
| TransitVpcConnect | Create, list, detail, set description, accept/reject, delete |
| ServiceFunctionChain | Create, list, detail, change configuration, set description, delete |
| EndpointRouteTable | Create, list, detail, set description, delete; add/remove associations, routes and propagation sources; list propagation sources |

List and detail calls are used during reconciliation, not exposed as standalone Kubernetes resources. The external name is the Ncloud resource number. The controllers do not create a normal VPC, ACL, appliance or load balancer implicitly.
