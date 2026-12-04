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
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"

	"github.com/CiscoDevNet/terraform-provider-catalystcenter/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	cc "github.com/netascode/go-catalystcenter"
	"github.com/tidwall/gjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure provider defined types fully satisfy framework interfaces
var _ resource.Resource = &TemplateNetworkProfileAssignmentsResource{}
var _ resource.ResourceWithImportState = &TemplateNetworkProfileAssignmentsResource{}

func NewTemplateNetworkProfileAssignmentsResource() resource.Resource {
	return &TemplateNetworkProfileAssignmentsResource{}
}

type TemplateNetworkProfileAssignmentsResource struct {
	client                *cc.Client
	AllowExistingOnCreate bool
	cache                 *ThreadSafeCache
}

func (r *TemplateNetworkProfileAssignmentsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_template_network_profile_assignments"
}

func (r *TemplateNetworkProfileAssignmentsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("Manages the network profiles a CLI template is attached to. Use it to attach a Day-N or onboarding template to a wireless network profile, so the template is part of the profile and devices it is deployed to stay compliant. For switching profiles, prefer the `templates` attribute of `catalystcenter_network_profile` and do not manage the same template-profile pair with both resources. Templates must be committed before they can be attached.").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The id of the object",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"template_id": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("The ID of the template to attach to network profiles").String,
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"network_profiles": schema.SetNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("List of network profiles the template is attached to").String,
				Required:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Network profile ID").String,
							Required:            true,
						},
					},
				},
			},
		},
	}
}

func (r *TemplateNetworkProfileAssignmentsResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	r.client = req.ProviderData.(*CcProviderData).Client
	r.AllowExistingOnCreate = req.ProviderData.(*CcProviderData).AllowExistingOnCreate
	r.cache = req.ProviderData.(*CcProviderData).Cache
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin create

// TemplateNetworkProfileAssignmentsAssignmentMutex serializes all Create/Update/Delete operations of this resource type, so a
// detach of one instance cannot interleave with an attach of another on the same parent object. Writes also pass
// cc.UseMutex, which serializes them with every other resource that sets "mutex: true".
var TemplateNetworkProfileAssignmentsAssignmentMutex sync.Mutex

// memberIds returns the non-null member IDs of "network_profiles".
func (r *TemplateNetworkProfileAssignmentsResource) memberIds(ctx context.Context, data TemplateNetworkProfileAssignments) []string {
	var ids []string
	for _, item := range data.NetworkProfiles {
		if !item.Id.IsNull() && !item.Id.IsUnknown() {
			ids = append(ids, item.Id.ValueString())
		}
	}
	return ids
}

// withMembers returns a copy of data whose "network_profiles" only holds the given member IDs.
func (r *TemplateNetworkProfileAssignmentsResource) withMembers(ctx context.Context, data TemplateNetworkProfileAssignments, ids []string) TemplateNetworkProfileAssignments {
	keep := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		keep[id] = struct{}{}
	}
	var items []TemplateNetworkProfileAssignmentsNetworkProfiles
	for _, item := range data.NetworkProfiles {
		if _, ok := keep[item.Id.ValueString()]; ok {
			items = append(items, item)
		}
	}
	data.NetworkProfiles = items
	return data
}

// attachedMemberIds returns the member IDs currently assigned on the controller.
func (r *TemplateNetworkProfileAssignmentsResource) attachedMemberIds(ctx context.Context, data TemplateNetworkProfileAssignments) (map[string]struct{}, error) {
	res, err := r.client.Get(data.getPath() + "?limit=500")
	if err != nil && strings.Contains(err.Error(), "StatusCode 404") {
		return map[string]struct{}{}, nil // a parent without members may answer 404
	} else if err != nil {
		return nil, fmt.Errorf("%s, %s", err, res.String())
	}
	current := TemplateNetworkProfileAssignments{TemplateId: data.TemplateId}
	current.fromBody(ctx, res)
	ids := map[string]struct{}{}
	for _, id := range r.memberIds(ctx, current) {
		ids[id] = struct{}{}
	}
	return ids, nil
}

// attachMembers assigns every planned member that is not assigned on the controller yet. Members that are
// already assigned are never sent again, as some APIs reject re-assigning them.
func (r *TemplateNetworkProfileAssignmentsResource) attachMembers(ctx context.Context, plan TemplateNetworkProfileAssignments) error {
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
	body := r.withMembers(ctx, plan, missing).toBody(ctx, TemplateNetworkProfileAssignments{})
	res, err := r.client.Post(plan.getPathPost(), body, cc.UseMutex)
	if err != nil {
		return fmt.Errorf("%s, %s", err, res.String())
	}
	return nil
}

func (r *TemplateNetworkProfileAssignmentsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	applyProviderMeta(r.client, ctx, req.ProviderMeta)
	var plan TemplateNetworkProfileAssignments

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Create", plan.Id.ValueString()))

	TemplateNetworkProfileAssignmentsAssignmentMutex.Lock()
	defer TemplateNetworkProfileAssignmentsAssignmentMutex.Unlock()

	if err := r.attachMembers(ctx, plan); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (POST), got error: %s", err))
		return
	}
	plan.Id = types.StringValue(fmt.Sprint(plan.TemplateId.ValueString()))

	tflog.Debug(ctx, fmt.Sprintf("%s: Create finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end create

// Section below is generated&owned by "gen/generator.go". //template:begin read
func (r *TemplateNetworkProfileAssignmentsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	applyProviderMeta(r.client, ctx, req.ProviderMeta)
	var state TemplateNetworkProfileAssignments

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

func (r *TemplateNetworkProfileAssignmentsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	applyProviderMeta(r.client, ctx, req.ProviderMeta)
	var plan, state TemplateNetworkProfileAssignments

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

	TemplateNetworkProfileAssignmentsAssignmentMutex.Lock()
	defer TemplateNetworkProfileAssignmentsAssignmentMutex.Unlock()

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

func (r *TemplateNetworkProfileAssignmentsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	applyProviderMeta(r.client, ctx, req.ProviderMeta)
	var state TemplateNetworkProfileAssignments

	// Read state
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Delete", state.Id.ValueString()))

	TemplateNetworkProfileAssignmentsAssignmentMutex.Lock()
	defer TemplateNetworkProfileAssignmentsAssignmentMutex.Unlock()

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

// detachMember is the assignment_detach_hook of this resource (not generated).
//
// On Catalyst Center 2.3.7.x, detaching one template from a profile removes ALL templates from that profile,
// including templates managed by other resources or added in the UI. The profile's templates are therefore
// read before the DELETE, and the ones the controller removed along with it are attached again. The
// generated resource-type mutex (mutex: true) keeps other instances from attaching in between; changes made in
// that window by other resource types or in the UI can still be lost or reverted.
//
// A profile that no longer exists has no attachments left, so there is nothing to detach or restore.
func (r *TemplateNetworkProfileAssignmentsResource) detachMember(ctx context.Context, state TemplateNetworkProfileAssignments, profileId string) error {
	before, err := r.profileTemplateIds(profileId)
	if errors.Is(err, errProfileNotFound) {
		tflog.Debug(ctx, fmt.Sprintf("%s: network profile %s no longer exists, nothing to detach", state.Id.ValueString(), profileId))
		return nil
	} else if err != nil {
		return err
	}
	res, err := r.client.Delete(state.getPath()+"/"+url.PathEscape(profileId), cc.UseMutex)
	if err != nil && !strings.Contains(err.Error(), "StatusCode 404") && res.Get("response.errorCode").String() != "NCTP10507" {
		return fmt.Errorf("%s, %s", err, res.String())
	}
	after, err := r.profileTemplateIds(profileId)
	if errors.Is(err, errProfileNotFound) {
		return nil
	} else if err != nil {
		return err
	}
	for templateId := range before {
		if _, ok := after[templateId]; ok || templateId == state.TemplateId.ValueString() {
			continue
		}
		path := fmt.Sprintf("/dna/intent/api/v1/templates/%v/networkProfilesForSites", url.PathEscape(templateId))
		res, err := r.client.Post(path, fmt.Sprintf(`{"profileId":%q}`, profileId), cc.UseMutex)
		if err != nil && res.Get("response.errorCode").String() != "NCTP10508" {
			return fmt.Errorf("failed to re-attach template %s removed by the controller: %s, %s", templateId, err, res.String())
		}
	}
	return nil
}

// errProfileNotFound is returned by profileTemplateIds when the network profile does not exist. The legacy view
// answers 400 with an empty response (2.3.7.11) or 404 for an unknown profile ID.
var errProfileNotFound = errors.New("network profile not found")

// profileTemplateIds returns the IDs of all templates attached to a network profile. The legacy siteprofile
// view is used because the intent networkProfilesForSites/{id}/templates view lags behind on 2.3.7.x.
func (r *TemplateNetworkProfileAssignmentsResource) profileTemplateIds(profileId string) (map[string]struct{}, error) {
	res, err := r.client.Get("/api/v1/siteprofile/" + url.PathEscape(profileId) + "?populated=true")
	if err != nil && (strings.Contains(err.Error(), "StatusCode 404") ||
		strings.Contains(err.Error(), "StatusCode 400") && !res.Get("response.siteProfileUuid").Exists()) {
		return nil, errProfileNotFound
	} else if err != nil {
		return nil, fmt.Errorf("%s, %s", err, res.String())
	}
	ids := map[string]struct{}{}
	res.Get("response.profileAttributes").ForEach(func(_, attr gjson.Result) bool {
		if key := attr.Get("key").String(); key == "cli.templates" || key == "day0.templates" {
			attr.Get("attribs").ForEach(func(_, v gjson.Result) bool {
				if v.Get("key").String() == "template.id" {
					ids[v.Get("value").String()] = struct{}{}
				}
				return true
			})
		}
		return true
	})
	return ids, nil
}

// Section below is generated&owned by "gen/generator.go". //template:begin import
func (r *TemplateNetworkProfileAssignmentsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	idParts := strings.Split(req.ID, ",")

	if len(idParts) != 1 || idParts[0] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected import identifier with format: <template_id>. Got: %q", req.ID),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("template_id"), idParts[0])...)
}

// End of section. //template:end import

// Section below is generated&owned by "gen/generator.go". //template:begin readcache
func (r *TemplateNetworkProfileAssignmentsResource) ReadCache(ctx context.Context, req resource.ReadRequest, state TemplateNetworkProfileAssignments, params string) (cc.Res, error) {
	var err error
	cacheKey := "TemplateNetworkProfileAssignments::"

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
