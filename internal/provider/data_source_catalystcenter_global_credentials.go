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

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	cc "github.com/netascode/go-catalystcenter"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &GlobalCredentialsDataSource{}
	_ datasource.DataSourceWithConfigure = &GlobalCredentialsDataSource{}
)

func NewGlobalCredentialsDataSource() datasource.DataSource {
	return &GlobalCredentialsDataSource{}
}

type GlobalCredentialsDataSource struct {
	client *cc.Client
}

func (d *GlobalCredentialsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_global_credentials"
}

func (d *GlobalCredentialsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: "Read the IDs and descriptions of global device credentials configured on Catalyst Center, grouped by credential type.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The id of the object",
				Computed:            true,
			},
			"cli_credentials": schema.ListNestedAttribute{
				MarkdownDescription: "Global CLI credentials.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "The credential ID.",
							Computed:            true,
						},
						"description": schema.StringAttribute{
							MarkdownDescription: "The description used to identify the credential.",
							Computed:            true,
						},
					},
				},
			},
			"snmpv2_read_credentials": schema.ListNestedAttribute{
				MarkdownDescription: "Global SNMPv2c read credentials.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "The credential ID.",
							Computed:            true,
						},
						"description": schema.StringAttribute{
							MarkdownDescription: "The description used to identify the credential.",
							Computed:            true,
						},
					},
				},
			},
			"snmpv2_write_credentials": schema.ListNestedAttribute{
				MarkdownDescription: "Global SNMPv2c write credentials.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "The credential ID.",
							Computed:            true,
						},
						"description": schema.StringAttribute{
							MarkdownDescription: "The description used to identify the credential.",
							Computed:            true,
						},
					},
				},
			},
			"snmpv3_credentials": schema.ListNestedAttribute{
				MarkdownDescription: "Global SNMPv3 credentials.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "The credential ID.",
							Computed:            true,
						},
						"description": schema.StringAttribute{
							MarkdownDescription: "The description used to identify the credential.",
							Computed:            true,
						},
					},
				},
			},
			"https_read_credentials": schema.ListNestedAttribute{
				MarkdownDescription: "Global HTTP(S) read credentials.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "The credential ID.",
							Computed:            true,
						},
						"description": schema.StringAttribute{
							MarkdownDescription: "The description used to identify the credential.",
							Computed:            true,
						},
					},
				},
			},
			"https_write_credentials": schema.ListNestedAttribute{
				MarkdownDescription: "Global HTTP(S) write credentials.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "The credential ID.",
							Computed:            true,
						},
						"description": schema.StringAttribute{
							MarkdownDescription: "The description used to identify the credential.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *GlobalCredentialsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	d.client = req.ProviderData.(*CcProviderData).Client
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin read
func (d *GlobalCredentialsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	applyProviderMeta(d.client, ctx, req.ProviderMeta)
	var config GlobalCredentials

	// Read config
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", config.Id.String()))

	params := ""
	res, err := d.client.Get(config.getPath() + params)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object, got error: %s", err))
		return
	}

	config.fromBody(ctx, res)

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", config.Id.ValueString()))

	diags = resp.State.Set(ctx, &config)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end read
