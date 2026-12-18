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

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types
type GlobalCredentials struct {
	Id                     types.String                              `tfsdk:"id"`
	CliCredentials         []GlobalCredentialsCliCredentials         `tfsdk:"cli_credentials"`
	Snmpv2ReadCredentials  []GlobalCredentialsSnmpv2ReadCredentials  `tfsdk:"snmpv2_read_credentials"`
	Snmpv2WriteCredentials []GlobalCredentialsSnmpv2WriteCredentials `tfsdk:"snmpv2_write_credentials"`
	Snmpv3Credentials      []GlobalCredentialsSnmpv3Credentials      `tfsdk:"snmpv3_credentials"`
	HttpsReadCredentials   []GlobalCredentialsHttpsReadCredentials   `tfsdk:"https_read_credentials"`
	HttpsWriteCredentials  []GlobalCredentialsHttpsWriteCredentials  `tfsdk:"https_write_credentials"`
}

type GlobalCredentialsCliCredentials struct {
	Id          types.String `tfsdk:"id"`
	Description types.String `tfsdk:"description"`
}

type GlobalCredentialsSnmpv2ReadCredentials struct {
	Id          types.String `tfsdk:"id"`
	Description types.String `tfsdk:"description"`
}

type GlobalCredentialsSnmpv2WriteCredentials struct {
	Id          types.String `tfsdk:"id"`
	Description types.String `tfsdk:"description"`
}

type GlobalCredentialsSnmpv3Credentials struct {
	Id          types.String `tfsdk:"id"`
	Description types.String `tfsdk:"description"`
}

type GlobalCredentialsHttpsReadCredentials struct {
	Id          types.String `tfsdk:"id"`
	Description types.String `tfsdk:"description"`
}

type GlobalCredentialsHttpsWriteCredentials struct {
	Id          types.String `tfsdk:"id"`
	Description types.String `tfsdk:"description"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin getPath
func (data GlobalCredentials) getPath() string {
	return "/dna/intent/api/v2/global-credential"
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin getFallbackPath

// End of section. //template:end getFallbackPath

// Section below is generated&owned by "gen/generator.go". //template:begin getPathDelete

// End of section. //template:end getPathDelete

// Section below is generated&owned by "gen/generator.go". //template:begin getPathGet

// End of section. //template:end getPathGet

// Section below is generated&owned by "gen/generator.go". //template:begin getPathPost

// End of section. //template:end getPathPost

// Section below is generated&owned by "gen/generator.go". //template:begin getPathPut

// End of section. //template:end getPathPut

// Section below is generated&owned by "gen/generator.go". //template:begin getPathIdQuery

// End of section. //template:end getPathIdQuery

// Section below is generated&owned by "gen/generator.go". //template:begin toBody
func (data GlobalCredentials) toBody(ctx context.Context, state GlobalCredentials) string {
	body := ""
	put := false
	if state.Id.ValueString() != "" {
		put = true
	}
	_ = put
	if len(data.CliCredentials) > 0 {
		body, _ = sjson.Set(body, "response.cliCredential", []interface{}{})
		for _, item := range data.CliCredentials {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "id", item.Id.ValueString())
			}
			if !item.Description.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "description", item.Description.ValueString())
			}
			body, _ = sjson.SetRaw(body, "response.cliCredential.-1", itemBody)
		}
	}
	if len(data.Snmpv2ReadCredentials) > 0 {
		body, _ = sjson.Set(body, "response.snmpV2cRead", []interface{}{})
		for _, item := range data.Snmpv2ReadCredentials {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "id", item.Id.ValueString())
			}
			if !item.Description.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "description", item.Description.ValueString())
			}
			body, _ = sjson.SetRaw(body, "response.snmpV2cRead.-1", itemBody)
		}
	}
	if len(data.Snmpv2WriteCredentials) > 0 {
		body, _ = sjson.Set(body, "response.snmpV2cWrite", []interface{}{})
		for _, item := range data.Snmpv2WriteCredentials {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "id", item.Id.ValueString())
			}
			if !item.Description.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "description", item.Description.ValueString())
			}
			body, _ = sjson.SetRaw(body, "response.snmpV2cWrite.-1", itemBody)
		}
	}
	if len(data.Snmpv3Credentials) > 0 {
		body, _ = sjson.Set(body, "response.snmpV3", []interface{}{})
		for _, item := range data.Snmpv3Credentials {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "id", item.Id.ValueString())
			}
			if !item.Description.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "description", item.Description.ValueString())
			}
			body, _ = sjson.SetRaw(body, "response.snmpV3.-1", itemBody)
		}
	}
	if len(data.HttpsReadCredentials) > 0 {
		body, _ = sjson.Set(body, "response.httpsRead", []interface{}{})
		for _, item := range data.HttpsReadCredentials {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "id", item.Id.ValueString())
			}
			if !item.Description.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "description", item.Description.ValueString())
			}
			body, _ = sjson.SetRaw(body, "response.httpsRead.-1", itemBody)
		}
	}
	if len(data.HttpsWriteCredentials) > 0 {
		body, _ = sjson.Set(body, "response.httpsWrite", []interface{}{})
		for _, item := range data.HttpsWriteCredentials {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "id", item.Id.ValueString())
			}
			if !item.Description.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "description", item.Description.ValueString())
			}
			body, _ = sjson.SetRaw(body, "response.httpsWrite.-1", itemBody)
		}
	}
	return body
}

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody
func (data *GlobalCredentials) fromBody(ctx context.Context, res gjson.Result) {
	// Retrieve the 'id' attribute, if Data Source doesn't require id
	if value := res.Get(""); value.Exists() {
		data.Id = types.StringValue(value.String())
	} else {
		data.Id = types.StringNull()
	}
	if value := res.Get("response.cliCredential"); value.Exists() && len(value.Array()) > 0 {
		data.CliCredentials = make([]GlobalCredentialsCliCredentials, 0)
		value.ForEach(func(k, v gjson.Result) bool {
			item := GlobalCredentialsCliCredentials{}
			if cValue := v.Get("id"); cValue.Exists() {
				item.Id = types.StringValue(cValue.String())
			} else {
				item.Id = types.StringNull()
			}
			if cValue := v.Get("description"); cValue.Exists() {
				item.Description = types.StringValue(cValue.String())
			} else {
				item.Description = types.StringNull()
			}
			data.CliCredentials = append(data.CliCredentials, item)
			return true
		})
	}
	if value := res.Get("response.snmpV2cRead"); value.Exists() && len(value.Array()) > 0 {
		data.Snmpv2ReadCredentials = make([]GlobalCredentialsSnmpv2ReadCredentials, 0)
		value.ForEach(func(k, v gjson.Result) bool {
			item := GlobalCredentialsSnmpv2ReadCredentials{}
			if cValue := v.Get("id"); cValue.Exists() {
				item.Id = types.StringValue(cValue.String())
			} else {
				item.Id = types.StringNull()
			}
			if cValue := v.Get("description"); cValue.Exists() {
				item.Description = types.StringValue(cValue.String())
			} else {
				item.Description = types.StringNull()
			}
			data.Snmpv2ReadCredentials = append(data.Snmpv2ReadCredentials, item)
			return true
		})
	}
	if value := res.Get("response.snmpV2cWrite"); value.Exists() && len(value.Array()) > 0 {
		data.Snmpv2WriteCredentials = make([]GlobalCredentialsSnmpv2WriteCredentials, 0)
		value.ForEach(func(k, v gjson.Result) bool {
			item := GlobalCredentialsSnmpv2WriteCredentials{}
			if cValue := v.Get("id"); cValue.Exists() {
				item.Id = types.StringValue(cValue.String())
			} else {
				item.Id = types.StringNull()
			}
			if cValue := v.Get("description"); cValue.Exists() {
				item.Description = types.StringValue(cValue.String())
			} else {
				item.Description = types.StringNull()
			}
			data.Snmpv2WriteCredentials = append(data.Snmpv2WriteCredentials, item)
			return true
		})
	}
	if value := res.Get("response.snmpV3"); value.Exists() && len(value.Array()) > 0 {
		data.Snmpv3Credentials = make([]GlobalCredentialsSnmpv3Credentials, 0)
		value.ForEach(func(k, v gjson.Result) bool {
			item := GlobalCredentialsSnmpv3Credentials{}
			if cValue := v.Get("id"); cValue.Exists() {
				item.Id = types.StringValue(cValue.String())
			} else {
				item.Id = types.StringNull()
			}
			if cValue := v.Get("description"); cValue.Exists() {
				item.Description = types.StringValue(cValue.String())
			} else {
				item.Description = types.StringNull()
			}
			data.Snmpv3Credentials = append(data.Snmpv3Credentials, item)
			return true
		})
	}
	if value := res.Get("response.httpsRead"); value.Exists() && len(value.Array()) > 0 {
		data.HttpsReadCredentials = make([]GlobalCredentialsHttpsReadCredentials, 0)
		value.ForEach(func(k, v gjson.Result) bool {
			item := GlobalCredentialsHttpsReadCredentials{}
			if cValue := v.Get("id"); cValue.Exists() {
				item.Id = types.StringValue(cValue.String())
			} else {
				item.Id = types.StringNull()
			}
			if cValue := v.Get("description"); cValue.Exists() {
				item.Description = types.StringValue(cValue.String())
			} else {
				item.Description = types.StringNull()
			}
			data.HttpsReadCredentials = append(data.HttpsReadCredentials, item)
			return true
		})
	}
	if value := res.Get("response.httpsWrite"); value.Exists() && len(value.Array()) > 0 {
		data.HttpsWriteCredentials = make([]GlobalCredentialsHttpsWriteCredentials, 0)
		value.ForEach(func(k, v gjson.Result) bool {
			item := GlobalCredentialsHttpsWriteCredentials{}
			if cValue := v.Get("id"); cValue.Exists() {
				item.Id = types.StringValue(cValue.String())
			} else {
				item.Id = types.StringNull()
			}
			if cValue := v.Get("description"); cValue.Exists() {
				item.Description = types.StringValue(cValue.String())
			} else {
				item.Description = types.StringNull()
			}
			data.HttpsWriteCredentials = append(data.HttpsWriteCredentials, item)
			return true
		})
	}
}

// End of section. //template:end fromBody

// Section below is generated&owned by "gen/generator.go". //template:begin updateFromBody
func (data *GlobalCredentials) updateFromBody(ctx context.Context, res gjson.Result) {
	for i := range data.CliCredentials {
		keys := [...]string{"id", "description"}
		keyValues := [...]string{data.CliCredentials[i].Id.ValueString(), data.CliCredentials[i].Description.ValueString()}

		var r gjson.Result
		res.Get("response.cliCredential").ForEach(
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
		if value := r.Get("id"); value.Exists() && !data.CliCredentials[i].Id.IsNull() {
			data.CliCredentials[i].Id = types.StringValue(value.String())
		} else {
			data.CliCredentials[i].Id = types.StringNull()
		}
		if value := r.Get("description"); value.Exists() && !data.CliCredentials[i].Description.IsNull() {
			data.CliCredentials[i].Description = types.StringValue(value.String())
		} else {
			data.CliCredentials[i].Description = types.StringNull()
		}
	}
	for i := range data.Snmpv2ReadCredentials {
		keys := [...]string{"id", "description"}
		keyValues := [...]string{data.Snmpv2ReadCredentials[i].Id.ValueString(), data.Snmpv2ReadCredentials[i].Description.ValueString()}

		var r gjson.Result
		res.Get("response.snmpV2cRead").ForEach(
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
		if value := r.Get("id"); value.Exists() && !data.Snmpv2ReadCredentials[i].Id.IsNull() {
			data.Snmpv2ReadCredentials[i].Id = types.StringValue(value.String())
		} else {
			data.Snmpv2ReadCredentials[i].Id = types.StringNull()
		}
		if value := r.Get("description"); value.Exists() && !data.Snmpv2ReadCredentials[i].Description.IsNull() {
			data.Snmpv2ReadCredentials[i].Description = types.StringValue(value.String())
		} else {
			data.Snmpv2ReadCredentials[i].Description = types.StringNull()
		}
	}
	for i := range data.Snmpv2WriteCredentials {
		keys := [...]string{"id", "description"}
		keyValues := [...]string{data.Snmpv2WriteCredentials[i].Id.ValueString(), data.Snmpv2WriteCredentials[i].Description.ValueString()}

		var r gjson.Result
		res.Get("response.snmpV2cWrite").ForEach(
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
		if value := r.Get("id"); value.Exists() && !data.Snmpv2WriteCredentials[i].Id.IsNull() {
			data.Snmpv2WriteCredentials[i].Id = types.StringValue(value.String())
		} else {
			data.Snmpv2WriteCredentials[i].Id = types.StringNull()
		}
		if value := r.Get("description"); value.Exists() && !data.Snmpv2WriteCredentials[i].Description.IsNull() {
			data.Snmpv2WriteCredentials[i].Description = types.StringValue(value.String())
		} else {
			data.Snmpv2WriteCredentials[i].Description = types.StringNull()
		}
	}
	for i := range data.Snmpv3Credentials {
		keys := [...]string{"id", "description"}
		keyValues := [...]string{data.Snmpv3Credentials[i].Id.ValueString(), data.Snmpv3Credentials[i].Description.ValueString()}

		var r gjson.Result
		res.Get("response.snmpV3").ForEach(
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
		if value := r.Get("id"); value.Exists() && !data.Snmpv3Credentials[i].Id.IsNull() {
			data.Snmpv3Credentials[i].Id = types.StringValue(value.String())
		} else {
			data.Snmpv3Credentials[i].Id = types.StringNull()
		}
		if value := r.Get("description"); value.Exists() && !data.Snmpv3Credentials[i].Description.IsNull() {
			data.Snmpv3Credentials[i].Description = types.StringValue(value.String())
		} else {
			data.Snmpv3Credentials[i].Description = types.StringNull()
		}
	}
	for i := range data.HttpsReadCredentials {
		keys := [...]string{"id", "description"}
		keyValues := [...]string{data.HttpsReadCredentials[i].Id.ValueString(), data.HttpsReadCredentials[i].Description.ValueString()}

		var r gjson.Result
		res.Get("response.httpsRead").ForEach(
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
		if value := r.Get("id"); value.Exists() && !data.HttpsReadCredentials[i].Id.IsNull() {
			data.HttpsReadCredentials[i].Id = types.StringValue(value.String())
		} else {
			data.HttpsReadCredentials[i].Id = types.StringNull()
		}
		if value := r.Get("description"); value.Exists() && !data.HttpsReadCredentials[i].Description.IsNull() {
			data.HttpsReadCredentials[i].Description = types.StringValue(value.String())
		} else {
			data.HttpsReadCredentials[i].Description = types.StringNull()
		}
	}
	for i := range data.HttpsWriteCredentials {
		keys := [...]string{"id", "description"}
		keyValues := [...]string{data.HttpsWriteCredentials[i].Id.ValueString(), data.HttpsWriteCredentials[i].Description.ValueString()}

		var r gjson.Result
		res.Get("response.httpsWrite").ForEach(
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
		if value := r.Get("id"); value.Exists() && !data.HttpsWriteCredentials[i].Id.IsNull() {
			data.HttpsWriteCredentials[i].Id = types.StringValue(value.String())
		} else {
			data.HttpsWriteCredentials[i].Id = types.StringNull()
		}
		if value := r.Get("description"); value.Exists() && !data.HttpsWriteCredentials[i].Description.IsNull() {
			data.HttpsWriteCredentials[i].Description = types.StringValue(value.String())
		} else {
			data.HttpsWriteCredentials[i].Description = types.StringNull()
		}
	}
}

// End of section. //template:end updateFromBody

// Section below is generated&owned by "gen/generator.go". //template:begin isNull
func (data *GlobalCredentials) isNull(ctx context.Context, res gjson.Result) bool {
	if len(data.CliCredentials) > 0 {
		return false
	}
	if len(data.Snmpv2ReadCredentials) > 0 {
		return false
	}
	if len(data.Snmpv2WriteCredentials) > 0 {
		return false
	}
	if len(data.Snmpv3Credentials) > 0 {
		return false
	}
	if len(data.HttpsReadCredentials) > 0 {
		return false
	}
	if len(data.HttpsWriteCredentials) > 0 {
		return false
	}
	return true
}

// End of section. //template:end isNull
