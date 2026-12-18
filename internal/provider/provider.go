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

// Section below is generated&owned by "gen/generator.go". //template:begin provider
import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/metaschema"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	cc "github.com/netascode/go-catalystcenter"
)

// CcProvider defines the provider implementation.
type CcProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// CcProviderModel describes the provider data model.
type CcProviderModel struct {
	Username              types.String `tfsdk:"username"`
	Password              types.String `tfsdk:"password"`
	URL                   types.String `tfsdk:"url"`
	Insecure              types.Bool   `tfsdk:"insecure"`
	Retries               types.Int64  `tfsdk:"retries"`
	MaxTimeout            types.Int64  `tfsdk:"max_timeout"`
	AllowExistingOnCreate types.Bool   `tfsdk:"allow_existing_on_create"`
}

// CcProviderData describes the data maintained by the provider.
type CcProviderData struct {
	Client                *cc.Client
	AllowExistingOnCreate bool
	Cache                 *ThreadSafeCache
}

// Metadata returns the provider type name.
func (p *CcProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "catalystcenter"
	resp.Version = p.version
}

func (p *CcProvider) MetaSchema(_ context.Context, _ provider.MetaSchemaRequest, resp *provider.MetaSchemaResponse) {
	resp.Schema = metaschema.Schema{
		Attributes: map[string]metaschema.Attribute{
			"module_name": metaschema.StringAttribute{
				MarkdownDescription: "Identifier a Network-as-Code module sets via `provider_meta` so Catalyst Center telemetry can attribute traffic to the module. Appended to the HTTP User-Agent. Not intended to be set directly by users.",
				Optional:            true,
			},
		},
	}
}

func (p *CcProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"username": schema.StringAttribute{
				MarkdownDescription: "Username for the Catalyst Center instance. This can also be set as the CC_USERNAME environment variable.",
				Optional:            true,
			},
			"password": schema.StringAttribute{
				MarkdownDescription: "Password for the Catalyst Center instance. This can also be set as the CC_PASSWORD environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
			"url": schema.StringAttribute{
				MarkdownDescription: "URL of the Catalyst Center instance. This can also be set as the CC_URL environment variable.",
				Optional:            true,
			},
			"insecure": schema.BoolAttribute{
				MarkdownDescription: "Allow insecure HTTPS client. This can also be set as the CC_INSECURE environment variable. Defaults to `true`.",
				Optional:            true,
			},
			"retries": schema.Int64Attribute{
				MarkdownDescription: "Number of retries for REST API calls. This can also be set as the CC_RETRIES environment variable. Defaults to `3`.",
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(0, 9),
				},
			},
			"max_timeout": schema.Int64Attribute{
				MarkdownDescription: "Timeout in seconds for asynchronous tasks. This can also be set as the CC_MAX_TIMEOUT environment variable. Defaults to `180`.",
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(0, 3600),
				},
			},
			"allow_existing_on_create": schema.BoolAttribute{
				MarkdownDescription: "**Experimental (use at your own risk).** Allow existing objects in Catalyst Center to be managed. If `true`, a POST request that attempts to create an already existing resource will trigger an update instead of failing. This behavior is not guaranteed and may not work for all resources. This can also be set as the CC_ALLOW_EXISTING_ON_CREATE environment variable. Defaults to `false`.",
				Optional:            true,
			},
		},
	}
}

func (p *CcProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	// Retrieve provider data from configuration
	var config CcProviderModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// User must provide a username to the provider
	var username string
	if config.Username.IsUnknown() {
		// Cannot connect to client with an unknown value
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as username",
		)
		return
	}

	if config.Username.IsNull() {
		username = os.Getenv("CC_USERNAME")
	} else {
		username = config.Username.ValueString()
	}

	if username == "" {
		// Error vs warning - empty value must stop execution
		resp.Diagnostics.AddError(
			"Unable to find username",
			"Username cannot be an empty string",
		)
		return
	}

	// User must provide a password to the provider
	var password string
	if config.Password.IsUnknown() {
		// Cannot connect to client with an unknown value
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as password",
		)
		return
	}

	if config.Password.IsNull() {
		password = os.Getenv("CC_PASSWORD")
	} else {
		password = config.Password.ValueString()
	}

	if password == "" {
		// Error vs warning - empty value must stop execution
		resp.Diagnostics.AddError(
			"Unable to find password",
			"Password cannot be an empty string",
		)
		return
	}

	// User must provide a username to the provider
	var url string
	if config.URL.IsUnknown() {
		// Cannot connect to client with an unknown value
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as url",
		)
		return
	}

	if config.URL.IsNull() {
		url = os.Getenv("CC_URL")
	} else {
		url = config.URL.ValueString()
	}

	if url == "" {
		// Error vs warning - empty value must stop execution
		resp.Diagnostics.AddError(
			"Unable to find url",
			"URL cannot be an empty string",
		)
		return
	}

	var insecure bool
	if config.Insecure.IsUnknown() {
		// Cannot connect to client with an unknown value
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as insecure",
		)
		return
	}

	if config.Insecure.IsNull() {
		insecureStr := os.Getenv("CC_INSECURE")
		if insecureStr == "" {
			insecure = true
		} else {
			insecure, _ = strconv.ParseBool(insecureStr)
		}
	} else {
		insecure = config.Insecure.ValueBool()
	}

	var allow_existing_on_create bool
	if config.AllowExistingOnCreate.IsUnknown() {
		// Cannot connect to client with an unknown value
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as allow_existing_on_create",
		)
		return
	}

	if config.AllowExistingOnCreate.IsNull() {
		allow_existing_on_createStr := os.Getenv("CC_ALLOW_EXISTING_ON_CREATE")
		if allow_existing_on_createStr == "" {
			allow_existing_on_create = false
		} else {
			allow_existing_on_create, _ = strconv.ParseBool(allow_existing_on_createStr)
		}
	} else {
		allow_existing_on_create = config.AllowExistingOnCreate.ValueBool()
	}

	var retries int64
	if config.Retries.IsUnknown() {
		// Cannot connect to client with an unknown value
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as retries",
		)
		return
	}

	if config.Retries.IsNull() {
		retriesStr := os.Getenv("CC_RETRIES")
		if retriesStr == "" {
			retries = 3
		} else {
			retries, _ = strconv.ParseInt(retriesStr, 0, 64)
		}
	} else {
		retries = config.Retries.ValueInt64()
	}

	var maxTimeout int64
	if config.MaxTimeout.IsUnknown() {
		// Cannot connect to client with an unknown value
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as max_timeout",
		)
		return
	}

	if config.MaxTimeout.IsNull() {
		maxTimeoutStr := os.Getenv("CC_MAX_TIMEOUT")
		if maxTimeoutStr == "" {
			maxTimeout = 180
		} else {
			maxTimeout, _ = strconv.ParseInt(maxTimeoutStr, 0, 64)
		}
	} else {
		maxTimeout = config.MaxTimeout.ValueInt64()
	}

	// Create a new catalyst center client and set it to the provider client
	c, err := cc.NewClient(url, username, password, cc.Insecure(insecure), cc.MaxRetries(int(retries)), cc.DefaultMaxAsyncWaitTime(int(maxTimeout)), cc.UserAgent(fmt.Sprintf("CatalystCenterTerraform/%s Cisco", p.version)))
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to create client",
			"Unable to create catalyst center client:\n\n"+err.Error(),
		)
		return
	}

	data := CcProviderData{Client: &c, AllowExistingOnCreate: allow_existing_on_create, Cache: NewThreadSafeCache()}
	resp.DataSourceData = &data
	resp.ResourceData = &data
}

func (p *CcProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewAAASettingsResource,
		NewAccessPointConfigurationResource,
		NewAnchorGroupResource,
		NewAnycastGatewayResource,
		NewAnycastGatewaysResource,
		NewAPProfileResource,
		NewApplicationResource,
		NewApplicationSetResource,
		NewApplyPendingFabricEventsResource,
		NewAreaResource,
		NewAreasResource,
		NewAssignAnchorManagedAPLocationsResource,
		NewAssignCredentialsResource,
		NewAssignDeviceToSiteResource,
		NewAssignDevicesToTagResource,
		NewAssignManagedAPLocationsResource,
		NewAssignPlannedAccessPointsResource,
		NewAssignTemplatesToTagResource,
		NewAuthenticationPolicyServerResource,
		NewBannerSettingsResource,
		NewBuildingResource,
		NewBuildingsResource,
		NewCredentialsCLIResource,
		NewCredentialsHTTPSReadResource,
		NewCredentialsHTTPSWriteResource,
		NewCredentialsSNMPv2ReadResource,
		NewCredentialsSNMPv2WriteResource,
		NewCredentialsSNMPv3Resource,
		NewDeployTemplateResource,
		NewDeviceResource,
		NewDeviceReplacementResource,
		NewDeviceReplacementWorkflowResource,
		NewDeviceRoleResource,
		NewDHCPSettingsResource,
		NewDiscoveryResource,
		NewDNSSettingsResource,
		NewDot11beProfileResource,
		NewExternalAuthenticationResource,
		NewExternalAuthenticationAAAAttributeResource,
		NewExtranetPolicyResource,
		NewFabricDeviceResource,
		NewFabricDevicesResource,
		NewFabricEWLCResource,
		NewFabricExtendedNodeResource,
		NewFabricL2HandoffResource,
		NewFabricL2VirtualNetworkResource,
		NewFabricL3HandoffIPTransitResource,
		NewFabricL3HandoffIPTransitsResource,
		NewFabricL3HandoffSDATransitResource,
		NewFabricL3VirtualNetworkResource,
		NewFabricMulticastReplicationModeResource,
		NewFabricMulticastVirtualNetworkResource,
		NewFabricMulticastVirtualNetworksResource,
		NewFabricPortAssignmentsResource,
		NewFabricPortChannelResource,
		NewFabricSiteResource,
		NewFabricVLANToSSIDResource,
		NewFabricZoneResource,
		NewFloorResource,
		NewFloorImageResource,
		NewFloorsResource,
		NewGlobalCredentialNETCONFResource,
		NewImageResource,
		NewImageActivationResource,
		NewImageDistributionResource,
		NewIntegrateISEResource,
		NewIPPoolResource,
		NewIPPoolReservationResource,
		NewLANAutomationResource,
		NewLANAutomationLinkResource,
		NewMapArchiveImportResource,
		NewNetworkProfileResource,
		NewNetworkProfileForSitesAssignmentsResource,
		NewNTPSettingsResource,
		NewPlannedAccessPointPositionResource,
		NewPNPConfigPreviewResource,
		NewPnPDeviceResource,
		NewPnPDeviceClaimSiteResource,
		NewPnPImportDevicesResource,
		NewPnPNetworkDeviceClaimResource,
		NewPowerProfileResource,
		NewProjectResource,
		NewProvisionAccessPointsResource,
		NewProvisionDeviceResource,
		NewProvisionDevicesResource,
		NewQoSPolicySettingResource,
		NewRoleResource,
		NewSPProfileResource,
		NewSyncDeviceCredentialResource,
		NewTagResource,
		NewTelemetrySettingsResource,
		NewTemplateResource,
		NewTemplateNetworkProfileAssignmentsResource,
		NewTemplateVersionResource,
		NewTimeZoneSettingsResource,
		NewTransitNetworkResource,
		NewUpdateAuthenticationProfileResource,
		NewUpdateDeviceManagementAddressResource,
		NewUserResource,
		NewVirtualNetworkToFabricSiteResource,
		NewWirelessCleanAirConfigurationResource,
		NewWirelessDeviceProvisionResource,
		NewWirelessFabricMulticastResource,
		NewWirelessInterfaceResource,
		NewWirelessPreAuthACLResource,
		NewWirelessProfileResource,
		NewWirelessProfilePolicyTagResource,
		NewWirelessProfileSiteTagResource,
		NewWirelessRFProfileResource,
		NewWirelessRRMFRAConfigurationResource,
		NewWirelessSSIDResource,
	}
}

func (p *CcProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewNetworkDevicesDataSource,   // manually maintained
		NewSitesDataSource,            // manually maintained
		NewFabricSitesDataSource,      // manually maintained
		NewIPPoolsDataSource,          // manually maintained
		NewTemplateVersionsDataSource, // manually maintained
		NewImagesDataSource,           // manually maintained
		NewAAASettingsDataSource,
		NewAnchorGroupDataSource,
		NewAnycastGatewayDataSource,
		NewAnycastGatewaysDataSource,
		NewAPProfileDataSource,
		NewApplicationDataSource,
		NewApplicationSetDataSource,
		NewAreaDataSource,
		NewAssignCredentialsDataSource,
		NewAssignDeviceToSiteDataSource,
		NewAssignDevicesToTagDataSource,
		NewAssignTemplatesToTagDataSource,
		NewAuthenticationPolicyServerDataSource,
		NewBannerSettingsDataSource,
		NewBuildingDataSource,
		NewCredentialsCLIDataSource,
		NewCredentialsHTTPSReadDataSource,
		NewCredentialsHTTPSWriteDataSource,
		NewCredentialsSNMPv2ReadDataSource,
		NewCredentialsSNMPv2WriteDataSource,
		NewCredentialsSNMPv3DataSource,
		NewDeviceDetailDataSource,
		NewDeviceReplacementDataSource,
		NewDHCPSettingsDataSource,
		NewDiscoveryDataSource,
		NewDNSSettingsDataSource,
		NewDot11beProfileDataSource,
		NewExternalAuthenticationDataSource,
		NewExternalAuthenticationAAAAttributeDataSource,
		NewExtranetPolicyDataSource,
		NewFabricDeviceDataSource,
		NewFabricDevicesDataSource,
		NewFabricL2HandoffDataSource,
		NewFabricL2VirtualNetworkDataSource,
		NewFabricL3HandoffIPTransitDataSource,
		NewFabricL3HandoffIPTransitsDataSource,
		NewFabricL3HandoffSDATransitDataSource,
		NewFabricL3VirtualNetworkDataSource,
		NewFabricMulticastReplicationModeDataSource,
		NewFabricMulticastVirtualNetworkDataSource,
		NewFabricMulticastVirtualNetworksDataSource,
		NewFabricPortAssignmentsDataSource,
		NewFabricPortChannelDataSource,
		NewFabricSiteDataSource,
		NewFabricVLANToSSIDDataSource,
		NewFabricZoneDataSource,
		NewFloorDataSource,
		NewGlobalCredentialNETCONFDataSource,
		NewGlobalCredentialsDataSource,
		NewIPPoolDataSource,
		NewIPPoolReservationDataSource,
		NewLANAutomationDataSource,
		NewNetworkProfileDataSource,
		NewNetworkProfileForSitesAssignmentsDataSource,
		NewNTPSettingsDataSource,
		NewPlannedAccessPointPositionDataSource,
		NewPnPDeviceDataSource,
		NewPowerProfileDataSource,
		NewProjectDataSource,
		NewProvisionDeviceDataSource,
		NewProvisionDevicesDataSource,
		NewQoSPolicySettingDataSource,
		NewRoleDataSource,
		NewSiteDataSource,
		NewSPProfileDataSource,
		NewTagDataSource,
		NewTelemetrySettingsDataSource,
		NewTemplateDataSource,
		NewTemplateNetworkProfileAssignmentsDataSource,
		NewTimeZoneSettingsDataSource,
		NewTransitNetworkDataSource,
		NewUpdateAuthenticationProfileDataSource,
		NewUserDataSource,
		NewVirtualNetworkToFabricSiteDataSource,
		NewWirelessCleanAirConfigurationDataSource,
		NewWirelessFabricMulticastDataSource,
		NewWirelessInterfaceDataSource,
		NewWirelessPreAuthACLDataSource,
		NewWirelessProfileDataSource,
		NewWirelessProfilePolicyTagDataSource,
		NewWirelessProfileSiteTagDataSource,
		NewWirelessRFProfileDataSource,
		NewWirelessRRMFRAConfigurationDataSource,
		NewWirelessSSIDDataSource,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &CcProvider{
			version: version,
		}
	}
}

type ThreadSafeCache struct {
	mu    sync.RWMutex
	items map[string]interface{}
}

// NewThreadSafeCache creates and returns a new initialized ThreadSafeCache.
func NewThreadSafeCache() *ThreadSafeCache {
	return &ThreadSafeCache{
		items: make(map[string]interface{}),
	}
}

// Set adds or updates an item in the cache.
func (c *ThreadSafeCache) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = value
}

// Get retrieves an item from the cache.
func (c *ThreadSafeCache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	item, found := c.items[key]
	return item, found
}

// Delete removes an item from the cache.
func (c *ThreadSafeCache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
}

// DeletePattern removes all items from the cache matching the pattern.
func (c *ThreadSafeCache) DeletePattern(pattern string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for key := range c.items {
		if strings.Contains(key, pattern) {
			delete(c.items, key)
		}
	}
}

// End of section. //template:end provider
