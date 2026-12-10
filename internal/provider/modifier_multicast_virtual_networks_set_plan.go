package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type multicastVirtualNetworksSetPlanModifier struct{}

func (m multicastVirtualNetworksSetPlanModifier) Description(context.Context) string {
	return "Retains controller-assigned IDs and rendezvous point addresses for matching multicast virtual networks."
}

func (m multicastVirtualNetworksSetPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m multicastVirtualNetworksSetPlanModifier) PlanModifySet(ctx context.Context, req planmodifier.SetRequest, resp *planmodifier.SetResponse) {
	if req.PlanValue.IsNull() || req.PlanValue.IsUnknown() {
		return
	}
	var configured types.Set
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, req.Path, &configured)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// An unknown in the configuration may resolve to an RP set during apply.
	// Only normalize a missing set when its configuration is known to omit it.
	omittedRPs := make(map[multicastVirtualNetworkKey]bool)
	for _, element := range configured.Elements() {
		attributes := element.(types.Object).Attributes()
		if key, valid := multicastVirtualNetworkIdentity(attributes); valid {
			omittedRPs[key] = attributes["multicast_rps"].IsNull()
		}
	}

	// Terraform can reorder set elements. Match by the fields whose changes recreate a member.
	state := make(map[multicastVirtualNetworkKey]map[string]attr.Value)
	for _, element := range req.StateValue.Elements() {
		attributes := element.(types.Object).Attributes()
		key, valid := multicastVirtualNetworkIdentity(attributes)
		if !valid {
			continue
		}
		if _, duplicate := state[key]; duplicate {
			state[key] = nil
			continue
		}
		state[key] = attributes
	}

	elementType := req.PlanValue.ElementType(ctx).(types.ObjectType)
	elements := req.PlanValue.Elements()
	changed := false
	for i, element := range elements {
		attributes := element.(types.Object).Attributes()
		if attributes == nil {
			continue
		}
		var prior map[string]attr.Value
		key, valid := multicastVirtualNetworkIdentity(attributes)
		if valid {
			prior = state[key]
		}
		id := attributes["id"]
		if priorID := prior["id"]; id.IsUnknown() && priorID != nil && !priorID.IsNull() && !priorID.IsUnknown() {
			attributes["id"] = priorID
		}
		plannedRPs := attributes["multicast_rps"].(types.Set)
		priorRPs, _ := prior["multicast_rps"].(types.Set)
		updatedRPs, diags := planMulticastRPAddresses(ctx, plannedRPs, priorRPs, valid && omittedRPs[key])
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		if id.Equal(attributes["id"]) && plannedRPs.Equal(updatedRPs) {
			continue
		}
		attributes["multicast_rps"] = updatedRPs
		updated, diags := types.ObjectValue(elementType.AttrTypes, attributes)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		elements[i] = updated
		changed = true
	}
	if changed {
		updated, diags := types.SetValue(elementType, elements)
		resp.Diagnostics.Append(diags...)
		if !resp.Diagnostics.HasError() {
			resp.PlanValue = updated
		}
	}
}

type multicastVirtualNetworkKey struct {
	fabricID, name, pool string
}

func multicastVirtualNetworkIdentity(attributes map[string]attr.Value) (multicastVirtualNetworkKey, bool) {
	if attributes == nil {
		return multicastVirtualNetworkKey{}, false
	}
	fabricID := attributes["fabric_id"].(types.String)
	name := attributes["virtual_network_name"].(types.String)
	pool := attributes["ip_pool_name"].(types.String)
	return multicastVirtualNetworkKey{fabricID.ValueString(), name.ValueString(), pool.ValueString()},
		!fabricID.IsNull() && !fabricID.IsUnknown() && !name.IsNull() && !name.IsUnknown() && !pool.IsNull() && !pool.IsUnknown()
}

func planMulticastRPAddresses(ctx context.Context, planned, prior types.Set, omitted bool) (types.Set, diag.Diagnostics) {
	if planned.IsNull() || (planned.IsUnknown() && omitted) {
		return types.SetValue(planned.ElementType(ctx), nil)
	}
	if planned.IsUnknown() {
		return planned, nil
	}

	elementType := planned.ElementType(ctx).(types.ObjectType)
	elements := planned.Elements()
	priorElements := prior.Elements()
	changed := false
	for i, element := range elements {
		attributes := element.(types.Object).Attributes()
		if attributes == nil || !attributes["rp_device_location"].Equal(types.StringValue("FABRIC")) {
			continue
		}
		ipv4, ipv6 := attributes["ipv4_address"], attributes["ipv6_address"]
		if (!ipv4.IsNull() && !ipv4.IsUnknown()) || (!ipv6.IsNull() && !ipv6.IsUnknown()) {
			continue
		}

		// The controller supplies addresses for new fabric RPs. An existing RP can have only IPv4.
		attributes["ipv4_address"] = types.StringUnknown()
		attributes["ipv6_address"] = types.StringUnknown()
		devices := attributes["network_device_ids"]
		for _, priorElement := range priorElements {
			priorRP := priorElement.(types.Object).Attributes()
			if priorRP != nil && attributes["rp_device_location"].Equal(priorRP["rp_device_location"]) && devices.Equal(priorRP["network_device_ids"]) {
				attributes["ipv4_address"] = priorRP["ipv4_address"]
				attributes["ipv6_address"] = priorRP["ipv6_address"]
				break
			}
		}
		if ipv4.Equal(attributes["ipv4_address"]) && ipv6.Equal(attributes["ipv6_address"]) {
			continue
		}
		updated, diags := types.ObjectValue(elementType.AttrTypes, attributes)
		if diags.HasError() {
			return planned, diags
		}
		elements[i] = updated
		changed = true
	}
	if !changed {
		return planned, nil
	}
	return types.SetValue(elementType, elements)
}
