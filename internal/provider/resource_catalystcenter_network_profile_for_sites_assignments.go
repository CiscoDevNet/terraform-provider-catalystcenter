// Copyright © 2023 Cisco Systems, Inc. and its affiliates.
// All rights reserved.
//
// Licensed under the Mozilla Public License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://mozilla.org/MPL/2.0/
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: MPL-2.0

package provider

// Section below is generated&owned by "gen/generator.go". //template:begin imports
import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/CiscoDevNet/terraform-provider-catalystcenter/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	cc "github.com/netascode/go-catalystcenter"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure provider defined types fully satisfy framework interfaces
var _ resource.Resource = &NetworkProfileForSitesAssignmentsResource{}
var _ resource.ResourceWithImportState = &NetworkProfileForSitesAssignmentsResource{}

func NewNetworkProfileForSitesAssignmentsResource() resource.Resource {
	return &NetworkProfileForSitesAssignmentsResource{}
}

type NetworkProfileForSitesAssignmentsResource struct {
	client                *cc.Client
	AllowExistingOnCreate bool
	cache                 *ThreadSafeCache
}

func (r *NetworkProfileForSitesAssignmentsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_network_profile_for_sites_assignments"
}

func (r *NetworkProfileForSitesAssignmentsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("Manages Network Profile for Site Assignments").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The id of the object",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"network_profile_id": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Network-Profile Id to be associated").String,
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"items": schema.SetNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("List of sites where the network profile is assigned").String,
				Required:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Site Id").String,
							Required:            true,
						},
					},
				},
			},
		},
	}
}

func (r *NetworkProfileForSitesAssignmentsResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	r.client = req.ProviderData.(*CcProviderData).Client
	r.AllowExistingOnCreate = req.ProviderData.(*CcProviderData).AllowExistingOnCreate
	r.cache = req.ProviderData.(*CcProviderData).Cache
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin create

// memberIds returns the non-null member IDs of "items".
func (r *NetworkProfileForSitesAssignmentsResource) memberIds(ctx context.Context, data NetworkProfileForSitesAssignments) []string {
	var ids []string
	for _, item := range data.Items {
		if !item.Id.IsNull() && !item.Id.IsUnknown() {
			ids = append(ids, item.Id.ValueString())
		}
	}
	return ids
}

// withMembers returns a copy of data whose "items" only holds the given member IDs.
func (r *NetworkProfileForSitesAssignmentsResource) withMembers(ctx context.Context, data NetworkProfileForSitesAssignments, ids []string) NetworkProfileForSitesAssignments {
	keep := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		keep[id] = struct{}{}
	}
	var items []NetworkProfileForSitesAssignmentsItems
	for _, item := range data.Items {
		if _, ok := keep[item.Id.ValueString()]; ok {
			items = append(items, item)
		}
	}
	data.Items = items
	return data
}

// attachedMemberIds returns the member IDs currently assigned on the controller.
func (r *NetworkProfileForSitesAssignmentsResource) attachedMemberIds(ctx context.Context, data NetworkProfileForSitesAssignments) (map[string]struct{}, error) {
	res, err := r.client.Get(data.getPath() + "?limit=500")
	if err != nil && strings.Contains(err.Error(), "StatusCode 404") {
		return map[string]struct{}{}, nil // a parent without members may answer 404
	} else if err != nil {
		return nil, fmt.Errorf("%s, %s", err, res.String())
	}
	current := NetworkProfileForSitesAssignments{NetworkProfileId: data.NetworkProfileId}
	current.fromBody(ctx, res)
	ids := map[string]struct{}{}
	for _, id := range r.memberIds(ctx, current) {
		ids[id] = struct{}{}
	}
	return ids, nil
}

// attachMembers assigns every planned member that is not assigned on the controller yet. Members that are
// already assigned are never sent again, as some APIs reject re-assigning them.
func (r *NetworkProfileForSitesAssignmentsResource) attachMembers(ctx context.Context, plan NetworkProfileForSitesAssignments) error {
	attached, err := r.attachedMemberIds(ctx, plan)
	if err != nil {
		return err
	}
	var missing []string
	for _, id := range r.memberIds(ctx, plan) {
		if _, ok := attached[id]; !ok {
			missing = append(missing, id)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	body := r.withMembers(ctx, plan, missing).toBody(ctx, NetworkProfileForSitesAssignments{})
	res, err := r.client.Post(plan.getPathPost(), body)
	if err != nil {
		return fmt.Errorf("%s, %s", err, res.String())
	}
	return nil
}

func (r *NetworkProfileForSitesAssignmentsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	applyProviderMeta(r.client, ctx, req.ProviderMeta)
	var plan NetworkProfileForSitesAssignments

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Create", plan.Id.ValueString()))

	if err := r.attachMembers(ctx, plan); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (POST), got error: %s", err))
		return
	}
	plan.Id = types.StringValue(fmt.Sprint(plan.NetworkProfileId.ValueString()))

	tflog.Debug(ctx, fmt.Sprintf("%s: Create finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end create

// Section below is generated&owned by "gen/generator.go". //template:begin read
func (r *NetworkProfileForSitesAssignmentsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	applyProviderMeta(r.client, ctx, req.ProviderMeta)
	var state NetworkProfileForSitesAssignments

	// Read state
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", state.Id.String()))

	params := ""
	params += "?limit=500"
	res, err := r.client.Get(state.getPath() + params)
	if err != nil && (strings.Contains(err.Error(), "StatusCode 404") || strings.Contains(err.Error(), "StatusCode 406") || strings.Contains(err.Error(), "StatusCode 500") || strings.Contains(err.Error(), "StatusCode 400")) {
		resp.State.RemoveResource(ctx)
		return
	} else if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (GET), got error: %s, %s", err, res.String()))
		return
	}

	// Import (no ID yet) reads every member; afterwards only managed members are refreshed. An emptied member set
	// must not switch back to the import path, or members attached outside Terraform would be adopted and removed.
	if state.Id.IsNull() {
		state.fromBody(ctx, res)
	} else {
		state.updateFromBody(ctx, res)
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", state.Id.ValueString()))

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end read

// Section below is generated&owned by "gen/generator.go". //template:begin update

func (r *NetworkProfileForSitesAssignmentsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	applyProviderMeta(r.client, ctx, req.ProviderMeta)
	var plan, state NetworkProfileForSitesAssignments

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Read state
	diags = req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Update", plan.Id.ValueString()))

	// Detach members that are in state but no longer in the plan
	planIds := map[string]struct{}{}
	for _, id := range r.memberIds(ctx, plan) {
		planIds[id] = struct{}{}
	}
	for _, id := range r.memberIds(ctx, state) {
		if _, ok := planIds[id]; !ok {
			if err := r.detachMember(ctx, state, id); err != nil {
				resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to remove member %s (DELETE), got error: %s", id, err))
				return
			}
		}
	}

	// Attach planned members that are not assigned on the controller
	if err := r.attachMembers(ctx, plan); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (POST), got error: %s", err))
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Update finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end update

// Section below is generated&owned by "gen/generator.go". //template:begin delete

// detachMember removes one member from the parent object; a member that is already gone is not an error.
func (r *NetworkProfileForSitesAssignmentsResource) detachMember(ctx context.Context, state NetworkProfileForSitesAssignments, memberId string) error {
	res, err := r.client.Delete(state.getPath() + "/" + url.PathEscape(memberId))
	if err != nil && !strings.Contains(err.Error(), "StatusCode 404") {
		return fmt.Errorf("%s, %s", err, res.String())
	}
	return nil
}

func (r *NetworkProfileForSitesAssignmentsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	applyProviderMeta(r.client, ctx, req.ProviderMeta)
	var state NetworkProfileForSitesAssignments

	// Read state
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Delete", state.Id.ValueString()))

	for _, id := range r.memberIds(ctx, state) {
		if err := r.detachMember(ctx, state, id); err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to remove member %s (DELETE), got error: %s", id, err))
			return
		}
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Delete finished successfully", state.Id.ValueString()))

	resp.State.RemoveResource(ctx)
}

// End of section. //template:end delete

// Section below is generated&owned by "gen/generator.go". //template:begin import
func (r *NetworkProfileForSitesAssignmentsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	idParts := strings.Split(req.ID, ",")

	if len(idParts) != 1 || idParts[0] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected import identifier with format: <network_profile_id>. Got: %q", req.ID),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("network_profile_id"), idParts[0])...)
}

// End of section. //template:end import

// Section below is generated&owned by "gen/generator.go". //template:begin readcache
func (r *NetworkProfileForSitesAssignmentsResource) ReadCache(ctx context.Context, req resource.ReadRequest, state NetworkProfileForSitesAssignments, params string) (cc.Res, error) {
	var err error
	cacheKey := "NetworkProfileForSitesAssignments::"

	_, cacheSuffix, found := strings.Cut(params, "?")
	queryPart, err := url.ParseQuery(cacheSuffix)
	if err == nil {
		delete(queryPart, "id")
		newQuery := queryPart.Encode()
		cacheSuffix = "?" + newQuery
		cacheKey += cacheSuffix
	}

	cachedValue, found := r.cache.Get(cacheKey)
	if found {
		tflog.Debug(ctx, fmt.Sprintf("hit cache for %s", cacheKey))
		ccRes, ok := cachedValue.(cc.Res)
		if ok {
			return ccRes, nil
		}
		tflog.Info(ctx, fmt.Sprintf("Invalid cache entry type for %s", cacheKey))
		r.cache.Delete(cacheKey)
	}
	res, err := r.client.Get(state.getPath() + params)
	singleRes := res
	if err == nil {
		tflog.Debug(ctx, fmt.Sprintf("set cache for %s", cacheKey))
		r.cache.Set(cacheKey, res)
	}
	return singleRes, err
}

// End of section. //template:end readcache
