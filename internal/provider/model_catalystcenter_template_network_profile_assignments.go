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

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types
type TemplateNetworkProfileAssignments struct {
	Id              types.String                                       `tfsdk:"id"`
	TemplateId      types.String                                       `tfsdk:"template_id"`
	NetworkProfiles []TemplateNetworkProfileAssignmentsNetworkProfiles `tfsdk:"network_profiles"`
}

type TemplateNetworkProfileAssignmentsNetworkProfiles struct {
	Id types.String `tfsdk:"id"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin getPath
func (data TemplateNetworkProfileAssignments) getPath() string {
	return fmt.Sprintf("/dna/intent/api/v1/templates/%v/networkProfilesForSites", url.QueryEscape(data.TemplateId.ValueString()))
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin getFallbackPath

// End of section. //template:end getFallbackPath

// Section below is generated&owned by "gen/generator.go". //template:begin getPathDelete

// End of section. //template:end getPathDelete

// Section below is generated&owned by "gen/generator.go". //template:begin getPathGet

// End of section. //template:end getPathGet

// Section below is generated&owned by "gen/generator.go". //template:begin getPathPost

func (data TemplateNetworkProfileAssignments) getPathPost() string {
	return fmt.Sprintf("/dna/intent/api/v1/templates/%v/networkProfilesForSites/bulk", url.QueryEscape(data.TemplateId.ValueString()))
}

// End of section. //template:end getPathPost

// Section below is generated&owned by "gen/generator.go". //template:begin getPathPut

// End of section. //template:end getPathPut

// Section below is generated&owned by "gen/generator.go". //template:begin getPathIdQuery

// End of section. //template:end getPathIdQuery

// Section below is generated&owned by "gen/generator.go". //template:begin toBody
func (data TemplateNetworkProfileAssignments) toBody(ctx context.Context, state TemplateNetworkProfileAssignments) string {
	body := ""
	put := false
	if state.Id.ValueString() != "" {
		put = true
	}
	_ = put
	if len(data.NetworkProfiles) > 0 {
		body, _ = sjson.Set(body, "items", []interface{}{})
		for _, item := range data.NetworkProfiles {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "profileId", item.Id.ValueString())
			}
			body, _ = sjson.SetRaw(body, "items.-1", itemBody)
		}
	}
	return body
}

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody
func (data *TemplateNetworkProfileAssignments) fromBody(ctx context.Context, res gjson.Result) {
	// Retrieve the 'id' attribute, if Data Source doesn't require id
	data.Id = types.StringValue(fmt.Sprint(data.TemplateId.ValueString()))
	if value := res.Get("response"); value.Exists() && len(value.Array()) > 0 {
		data.NetworkProfiles = make([]TemplateNetworkProfileAssignmentsNetworkProfiles, 0)
		value.ForEach(func(k, v gjson.Result) bool {
			item := TemplateNetworkProfileAssignmentsNetworkProfiles{}
			if cValue := v.Get("id"); cValue.Exists() {
				item.Id = types.StringValue(cValue.String())
			} else {
				item.Id = types.StringNull()
			}
			data.NetworkProfiles = append(data.NetworkProfiles, item)
			return true
		})
	}
}

// End of section. //template:end fromBody

// Section below is generated&owned by "gen/generator.go". //template:begin updateFromBody
func (data *TemplateNetworkProfileAssignments) updateFromBody(ctx context.Context, res gjson.Result) {
	var final []TemplateNetworkProfileAssignmentsNetworkProfiles
	for i := range data.NetworkProfiles {
		keys := [...]string{"id"}
		keyValues := [...]string{data.NetworkProfiles[i].Id.ValueString()}

		var r gjson.Result
		res.Get("response").ForEach(
			func(_, v gjson.Result) bool {
				found := false
				for ik := range keys {
					if v.Get(keys[ik]).String() == keyValues[ik] {
						found = true
						continue
					}
					found = false
					break
				}
				if found {
					r = v
					return false
				}
				return true
			},
		)
		if value := r.Get("id"); value.Exists() && !data.NetworkProfiles[i].Id.IsNull() {
			data.NetworkProfiles[i].Id = types.StringValue(value.String())
		} else {
			data.NetworkProfiles[i].Id = types.StringNull()
		}
		if data.NetworkProfiles[i].Id != types.StringNull() {
			final = append(final, data.NetworkProfiles[i])
		}
	}
	// keep a configured empty set empty instead of null, or "[]" in the config would never converge
	if final == nil && data.NetworkProfiles != nil {
		final = []TemplateNetworkProfileAssignmentsNetworkProfiles{}
	}
	data.NetworkProfiles = final
}

// End of section. //template:end updateFromBody

// Section below is generated&owned by "gen/generator.go". //template:begin isNull
func (data *TemplateNetworkProfileAssignments) isNull(ctx context.Context, res gjson.Result) bool {
	if len(data.NetworkProfiles) > 0 {
		return false
	}
	return true
}

// End of section. //template:end isNull
