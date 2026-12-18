---
subcategory: "Guides"
page_title: "Changelog"
description: |-
    Changelog
---

# Changelog

## 0.6.12 (unreleased)

- Add `sensitive` attribute to the `template_params` of the `catalystcenter_template` resource and data source to mark a template parameter as sensitive; updating a template no longer clears the sensitive flag of its parameters when `sensitive` is set

## 0.6.11

- Fix `catalystcenter_device` destroy failing with `ResourceNotFound` when the device was already removed from the inventory
- Add `catalystcenter_template_network_profile_assignments` resource and data source to manage and read CLI template assignments to network profiles, including wireless profiles
- Fix `catalystcenter_assign_templates_to_tag` and `catalystcenter_assign_devices_to_tag` rejecting empty member lists
- Fix `catalystcenter_network_profile_for_sites_assignments` dropping the building assignment when changing from an area and its building to the building alone
- Fix `catalystcenter_sync_device_credential` resource failing with `NCND00050` when several credentials are applied at once
- Fix `catalystcenter_sync_device_credential` resource to show the reason for each device when the apply fails with `NCIM11014`
- Fix `catalystcenter_anycast_gateway` and `catalystcenter_anycast_gateways` update failing on an anchoring site of an anchored Layer 3 virtual network when `additional_ip_pools` is not set

## 0.6.10

- Add `catalystcenter_fabric_extended_node` resource to adopt the fabric membership of an extended node or policy extended node that Catalyst Center onboarded, and to remove it from the fabric on destroy. Creating it never writes to Catalyst Center
- Add `catalystcenter_assign_planned_access_points` resource to assign planned APs on a floor, referenced by name, to operational APs from the inventory
- Add `access_point_id` attribute to the `catalystcenter_planned_access_point_position` resource to assign an operational AP to the planned AP
- Fix `catalystcenter_deploy_template` resource assuming that a failed or timed-out deployment succeeded when its status could not be read
- Fix `catalystcenter_planned_access_point_position` resource destroy failing with `NCMP00102` when the planned AP no longer exists

## 0.6.9

- Add `catalystcenter_map_archive_import` resource to import a map archive (floor images, walls and planned APs) onto existing sites

## 0.6.8

- Add `skip_unreachable_targets` attribute to the `catalystcenter_deploy_template` resource to deploy to the reachable targets when a target is unreachable
- Fix `catalystcenter_deploy_template` resource to show the error code when a template deployment task fails, and for `NCDP10000` to name the unreachable targets
- Fix `catalystcenter_deploy_template` resource not redeploying failed targets on the next apply when `redeploy` is `NEVER` or the deployment is composite
- Fix `catalystcenter_deploy_template` resource saving targets as deployed when Catalyst Center skips them as not applicable to the template; they are now reported in a warning and redeployed on the next apply
- Fix `catalystcenter_provision_device` and `catalystcenter_provision_devices` resources ignoring failed provisioning; `catalystcenter_provision_device` now returns an error and `catalystcenter_provision_devices` a warning
- Fix `catalystcenter_wireless_device_provision` resource reprovisioning to include configured `interfaces` and other provisioning options

## 0.6.7

- Fix `catalystcenter_fabric_vlan_to_ssid` resource delete running in parallel with other fabric changes, which made deletes on the same fabric site, such as `catalystcenter_fabric_port_assignments`, fail with `NCSP11051`; the delete now runs one at a time like create and update
- Fix `catalystcenter_template_version` resource to commit one at a time with template creates, updates and deletes, so composite templates created in the same apply no longer fail with `NCTP10045`
- Fix `catalystcenter_authentication_policy_server` resource to create, update and delete servers one at a time, as deleting several servers in parallel could leave a deleted server in the Catalyst Center external authentication server list
- Fix `catalystcenter_wireless_device_provision` resource delete failing when the wireless controller has already been deleted from Catalyst Center
- Fix `catalystcenter_pnp_import_devices` resource silently ignoring devices that Catalyst Center rejects; rejected devices, such as invalid or duplicate serial numbers, are now reported as a warning, and changing `devices` now re-creates the resource so corrected devices are imported

## 0.6.6

- Fix `catalystcenter_floors` resource showing a permanent difference when floors use different `units_of_measure`; Catalyst Center returns all floors in the unit requested on read, so floors are now read once per unit they use
- Fix `catalystcenter_areas` resource failing with `NCGR10012` when an update removes nested areas; removed areas are now deleted children first, as on destroy
- Fix `catalystcenter_wireless_profile_site_tag` resource failing with `NCND11185` when `flex_profile_name` changes; Catalyst Center does not allow modifying it, so a change now replaces the site tag
- Fix `catalystcenter_wireless_profile_site_tag` and `catalystcenter_wireless_profile_policy_tag` resources losing tag changes when several tags of the same Wireless Profile are changed in one apply
- Fix `catalystcenter_deploy_template` resource to redeploy only the failed targets after a failed template deployment
- Fix `catalystcenter_template` resource failing with `NCTP10008` when composite templates that share a member template are created in the same apply; template creates, updates and deletes now run one at a time
- Fix `catalystcenter_fabric_l2_virtual_network` resource failing with NCHS20499 on update when vlan_id is not configured; changing vlan_id on an existing virtual network is no longer done by replacing it, as Catalyst Center does not allow modifying it
- Add `catalystcenter_pnp_network_device_claim` resource to claim Plug and Play devices, including StackWise Virtual (SVL) pairs; requires Catalyst Center 3.2.3 or later

## 0.6.5

- Add `catalystcenter_application` resource and data_source
- Add `catalystcenter_qos_policy_setting` resource and data_source
- Add `catalystcenter_application_set` resource and data_source
- Add `secret_params` to `catalystcenter_deploy_template` for write-only template parameters with per-parameter rotation versions, including composite template deployments; requires Terraform 1.11 or later
- Fix `catalystcenter_wireless_pre_auth_acl` resource sending `0-65535` for `source_ports` and `destination_ports` when unset, which Catalyst Center rejects on TCP and UDP rules; both are now omitted when not configured
- Fix `catalystcenter_wireless_pre_auth_acl` resource showing a permanent difference on rules whose ports Catalyst Center normalizes; ACL rules are now matched by source, destination and protocol only
- Fix `catalystcenter_assign_device_to_site` resource failing with `NCIM80106` when `device_ids` includes already provisioned devices. Create and update now adopt existing assignments to the requested site and retry devices that still need assignment; devices provisioned at another site remain rejected with an error identifying the device and its current site
- Fix `catalystcenter_assign_device_to_site` resource leaving removable devices assigned when a provisioned device causes batch unassignment to fail. Unassignment now retries device by device during destroy and removal from `device_ids`; provisioned devices are skipped and remain assigned

## 0.6.4

- Add support for module identification through `provider_meta.module_name`, including the module name and version in the User-Agent header for API requests
- Add `deployment_timeout` attribute to the `catalystcenter_deploy_template` resource to configure how long (in seconds) the provider waits for a template deployment to reach `SUCCESS` or `FAILURE`. Defaults to `300`, matching the previous fixed timeout; changing it alone does not trigger a redeployment
- Fix `catalystcenter_wireless_profile_site_tag` and `catalystcenter_wireless_profile_policy_tag` resources to resolve the tag ID by name after create, instead of taking the first tag of the profile, which gave every tag after the first the wrong ID

## 0.6.3

- Fix `catalystcenter_fabric_l3_virtual_network` resource to allow adding and removing `anchored_site_id` on an existing Layer 3 Virtual Network; changing it from one site to another is still unsupported and is now rejected at plan time
- Add `SHA256` to the allowed values of `auth_type` on the `catalystcenter_credentials_snmpv3` resource

## 0.6.2

- Add `wireless_flooding_enabled` (`isWirelessFloodingEnabled`) attribute to the `catalystcenter_fabric_l2_virtual_network`, `catalystcenter_anycast_gateway` and `catalystcenter_anycast_gateways` resources and data sources to enable wireless flooding on SD-Access layer 2 virtual networks (`/dna/intent/api/v1/sda/layer2VirtualNetworks`) and anycast gateways (`/dna/intent/api/v1/sda/anycastGateways`). The attribute is only sent when explicitly configured, so existing configurations are unaffected on controllers that do not support it; requires Catalyst Center 3.1 or later
- Fix `catalystcenter_assign_credentials` resource to assign credentials at the `Global` site. `Global` is the common-settings root and rejects a partial credential body (`NCND01090` on 2.3.7.x, `NCND10603` on 3.2.2/3.2.3), so Create, Update and Delete now retry once with a complete six-slot payload
- Fix `catalystcenter_assign_credentials` resource so clearing a credential makes the slot inherit from the parent site again, instead of leaving it unset, which blocked deleting the underlying credential object (`NCIM01100`)
- Add `preserve_unmanaged` attribute to the `catalystcenter_assign_credentials` resource (default `true`), which keeps `Global` credential slots configured outside Terraform instead of clearing them; no effect on non-Global sites, which inherit unspecified slots from their parent

## 0.6.1

- Fix `radio_role_assignment` on the `catalystcenter_access_point_configuration` resource, which accepted only `auto`/`serving`/`monitor` while Catalyst Center accepts only `AUTO`/`SERVING`/`MONITOR`, making the attribute impossible to use. The published API schema lists the enum in lowercase but the service is case-sensitive and rejects it
- Add `mac_address` and `ap_ethernet_mac_address` attributes to the `catalystcenter_network_devices` data source. On an access point these differ: `mac_address` is the base radio MAC, while `ap_ethernet_mac_address` is the ethernet MAC that the Configure Access Points intent API selects access points by
- Add write-only support for the `dot1x_password`, `management_password` and `management_enable_password` secret attributes on `catalystcenter_ap_profile`. Each secret gains an `<attr>_wo` [write-only](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments) variant that is never persisted to Terraform state, paired with an `<attr>_wo_version` integer that must be incremented to rotate the value. The existing attribute keeps working unchanged, and exactly one of the two spellings may be set; using the `_wo` form requires Terraform 1.11 or later
- Fix `catalystcenter_anycast_gateway` and `catalystcenter_anycast_gateways` resources to always send `additionalIpPools` as an empty array `[]` when no additional IP pools are set, instead of omitting the field from the PUT, which Catalyst Center rejects

## 0.6.0

- Add `assign_anchor_managed_ap_locations` resource
- Fix `catalystcenter_wireless_profile_site_tag` and `catalystcenter_wireless_profile_policy_tag` resources to ignore inherited child `site_ids` returned by Catalyst Center 3.2.3+ GET, so assigning a parent site remains idempotent on older and newer controllers
- Fix `catalystcenter_assign_credentials` resource to unassign credentials as `{"credentialsId": null}` instead of a top-level `null` slot, which Catalyst Center 3.2.2 rejects with `NCND00010`
- Fix `catalystcenter_ip_pool_reservation` resource to preserve the Catalyst Center-assigned anycast gateway when updating an SDA-reserved pool. When an update does not set `ipv4_gateway`/`ipv6_gateway` (e.g. changing `ipv4_dhcp_servers`), the resource now reuses the controller's current `gatewayIpAddress` instead of omitting it from the PUT, which previously failed with `NCIP10368` (`Cannot remove gateway from a pool that is reserved by SDA`) and on older releases detached the anycast gateway and left the fabric needing reprovision
- Fix `catalystcenter_anycast_gateways` resource to send the Catalyst Center-generated `vlan_name` when updating a gateway created with `auto_generate_vlan_name`, which previously omitted `vlanName` from the PUT and failed with `NCHS20599` (`vlanName must not be null or empty`)
- Add `serial_number` attribute to the `catalystcenter_network_devices` data source
- Add write-only support for secret attributes on `catalystcenter_aaa_settings`, `catalystcenter_authentication_policy_server`, `catalystcenter_credentials_cli`, `catalystcenter_credentials_https_read`, `catalystcenter_credentials_https_write`, `catalystcenter_credentials_snmpv2_read`, `catalystcenter_credentials_snmpv2_write`, `catalystcenter_credentials_snmpv3`, `catalystcenter_lan_automation`, `catalystcenter_user` and `catalystcenter_wireless_ssid`. Each secret gains an `<attr>_wo` [write-only](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments) variant that is never persisted to Terraform state, paired with an `<attr>_wo_version` integer that must be incremented to rotate the value. The existing attribute keeps working unchanged, and exactly one of the two spellings may be set; using the `_wo` form requires Terraform 1.11 or later
- Update `go-catalystcenter` dependency to `v0.2.0` to add a `UserAgent` option for setting a custom HTTP User-Agent string on authentication, API, and async task-polling requests
- Fix `catalystcenter_area`, `catalystcenter_building` and `catalystcenter_floor` resources to remove the object from Terraform state when it no longer exists in Catalyst Center, so it is re-created instead of failing an update with `NCMP00002: No site found`
- Add `catalystcenter_access_point_configuration` resource to configure and rename access points via the Configure Access Points V1 intent API (`/dna/intent/api/v1/wireless/accesspoint-configuration`). Access points are selected by ethernet MAC address; the resource is create-only, as the endpoint has no corresponding GET
- Add `additional_ip_pools` attribute to the `catalystcenter_anycast_gateway` and `catalystcenter_anycast_gateways` resources and data sources, to associate up to 4 secondary IP pools that are used in order once the primary pool is exhausted; requires Catalyst Center 3.2.x
- Fix `catalystcenter_ip_pool` resource to append `?limit=500` to the fallback GET (`/dna/intent/api/v1/global-pool`), which previously used the API's default page size and could fail to find an existing pool by name on controllers with many global pools

## 0.5.25

- Add `radius_profiling` (`isRadiusProfilingEnabled`) and `policy_profile_name` (`policyProfileName`) attributes to `catalystcenter_wireless_ssid` resource and data source to enable RADIUS client profiling (requires at least one AAA/PSN server) and set the WLAN policy profile name; both require Catalyst Center 3.1.3 or later
- Fix `catalystcenter_pnp_device` resource to no longer adopt an unrelated PnP device when the state serial number is empty. Read now skips the empty `serialNumber` query and requires the returned device (primary or stack member serial, case-insensitive) to match before writing state, removing the resource from state otherwise, which causes it to be re-created on the next apply

## 0.5.24

- Add `catalystcenter_wireless_pre_auth_acl` resource and data source to manage wireless Pre-Auth ACLs (`/dna/intent/api/v1/wirelessSettings/preAuthAcls`) used by Guest Web-Auth (CWA/EWA) and Enterprise-Posturing SSIDs (Catalyst Center 3.x)
- Fix `catalystcenter_wireless_ssid` resource to no longer produce a perpetual diff on `multi_psk_settings`; the PSK passphrase is now treated as write-only, since Catalyst Center does not return it on read
- Fix `catalystcenter_virtual_network_to_fabric_site` resource to preserve the anchor site when associating or unassociating an anchored virtual network, which previously failed with `NCHS20464`
- Fix `catalystcenter_virtual_network_to_fabric_site` resource to serialize concurrent associations of the same virtual network to different fabric sites, which could overwrite each other and fail with `NCHS20216`
- Fix `catalystcenter_anycast_gateways` resource to no longer inherit a sibling gateway's auto-assigned `vlan_id`/`vlan_name` when adding a gateway to an existing set, which sent a wrong-VLAN update

## 0.5.23

- Add `catalystcenter_lan_automation_link` resource to add or delete Layer 3 links between LAN-automated devices via the DAY-N `updateDevice` API (`ADD_LINK` / `DELETE_LINK`)

## 0.5.22

- Add `catalystcenter_wireless_rrm_fra_configuration` resource and data source to manage RRM Flexible Radio Assignment (FRA) feature templates

## 0.5.21

- Fix perpetual `device_roles` diff on `catalystcenter_fabric_devices` when Catalyst Center adds `WIRELESS_CONTROLLER_NODE` after enabling Embedded Wireless Controller

## 0.5.20

- Add `catalystcenter_wireless_cleanair_configuration` resource and data source to manage CleanAir feature templates
- Add `feature_templates` attribute to the `catalystcenter_wireless_profile` resource to associate feature templates (such as CleanAir) with a wireless network profile
- Add `catalystcenter_external_authentication` resource and data source to enable or disable external authentication for Catalyst Center user login
- Add `catalystcenter_external_authentication_aaa_attribute` resource and data source to configure the custom AAA attribute used for external user role mapping
- Fix `catalystcenter_provision_devices` resource to filter the `NCHS20405` ("already provisioned device") fallback during Update to only plan-managed devices. The site-scoped GET (`?siteId=`) returns every device provisioned at the site, including out-of-band ones
- Fix `catalystcenter_fabric_port_assignments` resource to no longer fail with `Duplicate Set Element` when the `?networkDeviceId=` GET returns an empty or partially-populated `response` after out-of-band deletion. An empty `response` is now treated as resource-gone so Terraform reconciles it on the next apply
- Fix `catalystcenter_fabric_port_assignments` resource to prune out-of-band-deleted port assignments from state on refresh

## 0.5.19

- Fix `catalystcenter_wireless_profile` resource to no longer fail with `Duplicate Set Element` when the controller's `?wirelessProfileName=` GET returns an empty `response`
- Add support for the global `allow_existing_on_create` provider flag on the `catalystcenter_wireless_profile` resource. When enabled, if a profile already exists, the resource will adopt and update it instead of returning an error.

## 0.5.18

- Fix `catalystcenter_credentials_https_read`/`https_write`/`snmpv2_read`/`snmpv2_write`/`snmpv3` resources to send the correct single-object PUT body (no id in URL) on update, aligning them with the `catalystcenter_credentials_cli` PUT pattern.
- Fix `catalystcenter_update_authentication_profile` resource to append `isGlobalAuthenticationProfile=true` to the profile lookup during Create when no `fabric_id` is set. Previously the global lookup could match a fabric-scoped profile of the same name (e.g. `Closed Authentication`) and select the wrong `id`, causing the subsequent update to fail with `NCHS20654` / HTTP 404 ("id does not match any global Authentication Profile").
- Round `catalystcenter_floors` bulk resource's `length`, `width` and `height` attributes to 3 decimal places, mirroring the workaround already applied to the singleton `catalystcenter_floor` resource. The Catalyst Center API returns these dimensions with more precision than was submitted, causing perpetual `terraform plan` drift.
- Add support for the global `allow_existing_on_create` provider flag on the `catalystcenter_template` resource. When enabled, if a template already exists (matched by name within its project), the resource will adopt and update it instead of returning an error.
- Fix `catalystcenter_assign_credentials` so deleting credentials no longer wipes credentials inherited from a parent site or fails with `NCIM01100`.

## 0.5.17

- Add the `catalystcenter_sync_device_credential` resource to apply (synchronize) a device credential assigned to a site to the site's network devices, equivalent to the Apply action in Design > Network Settings > Credentials > Manage Credentials. Supports the optional `configure_device` flag to control whether credentials are configured and authenticated on devices or only recorded in inventory.
- Fix `catalystcenter_sites` data source to detect and retry inconsistent reads from `/dna/intent/api/v1/sites`; the API has no documented sort/order parameter, so identical paginated requests can return different site IDs, producing duplicates or missing entries. The data source now dedupes by site ID, validates against `/sites/count` before and after each walk, and emits a warning diagnostic if a consistent snapshot can't be obtained after 4 attempts

## 0.5.16

- Set explicit default `false` for `merge_fabric_sites` on `catalystcenter_fabric_l3_virtual_network`
- Add `catalystcenter_fabric_port_channel` resource and data source to manage individual SD-Access Fabric Port Channels
- Add `catalystcenter_images` data source to list software images uploaded to Catalyst Center and look up an image `id` by name
- Fix `catalystcenter_pnp_device` resource to reconcile an existing PnP device on `NCOB01019` (device already exists) by issuing a follow-up PUT with the desired configuration

## 0.5.15

- Fix `catalystcenter_fabric_l3_virtual_network` resource to allow in-place removal of the anchor when `fabric_ids` is also emptied (unassociating the VN while keeping it on Catalyst Center)
- Fix `catalystcenter_deploy_template` resource to handle deployment timeouts, eliminating the per-device "Provider produced inconsistent result after apply" cascade on multi-target deployments
- Revert workaround introduced in 0.5.3 for `catalystcenter_assign_credentials` that silently included all credential types in the request payload as `null` to suppress an API error at the global site level. This workaround was masking a Catalyst Center API defect where the API rejects partial credential payloads at the global level. Users who encounter a `400` error when assigning credentials at the global site should specify all six credential attributes (`cli_id`, `snmp_v2_read_id`, `snmp_v2_write_id`, `snmp_v3_id`, `https_read_id`, `https_write_id`) explicitly in their resource configuration as a temporary workaround until the API defect is fixed.

## 0.5.14

- Add `catalystcenter_planned_access_point_position` resource to manage planned (virtual) Access Point positions on floor maps for RF planning (Day 0 design-time, no physical APs required)
- Add `top_of_stack_serial_number` and `cabling_scheme` attributes to `catalystcenter_pnp_device_claim_site` resource to support stacked switch provisioning via PnP
- Fix `catalystcenter_fabric_l3_virtual_network` resource to fully support anchored Layer 3 Virtual Networks, mirroring undocumented Catalyst Center anchor handling in Create, Update, and Delete API operations
- Fix `catalystcenter_update_device_management_address` resource to skip the PUT request when the device management IP address is already set to the desired value, preventing unnecessary API calls and idempotency errors. Fixes [link](https://github.com/CiscoDevNet/terraform-provider-catalystcenter/issues/414)

## 0.5.13

- Fix `catalystcenter_pnp_device_claim_site` resource to correctly handle day-zero template attachment when the template does not require variables
- Extend detection to match specific failure reason messages in addition to the `NCDP10000` error code. This prevents false error reporting when multiple devices are temporarily unreachable. Fixes [link](https://github.com/CiscoDevNet/terraform-provider-catalystcenter/issues/414)
- Fix `catalystcenter_fabric_l3_virtual_network` resource to allow in-place updates to the `anchored_site_id` attribute

## 0.5.12

- Add `catalystcenter_wireless_fabric_multicast` resource and data source to enable or disable wireless multicast on a per-fabric-site basis
- Add `catalystcenter_floor_image` resource to upload floor plan images (PNG, JPEG, PDF) to existing floors for map visualization and RF planning

## 0.5.11

- Add `catalystcenter_device_replacement` data source for querying device replacement status
- Add `catalystcenter_wireless_profile_policy_tag` resource and data source for managing Policy Tags associated with Wireless Profiles (controls which AP Zones are active at specific sites)
- Fix `catalystcenter_provision_devices` resource to skip reprovisioning devices that are not in the Terraform plan

## 0.5.10

- Fix resources that read state via a list-all endpoint to correctly handle out-of-band deletions by removing the resource from state when it is no longer found in Catalyst Center, allowing Terraform to recreate it on the next apply

## 0.5.9

- Add read cache to `catalystcenter_fabric_device` resource to improve performance with large state files
- Add `catalystcenter_fabric_multicast_replication_mode` resource and data source to manage fabric multicast replication mode
- Add `vlan_group_name` attribute to `catalystcenter_wireless_profile` SSID details for referencing pre-configured VLAN Groups on WLCs (mutually exclusive with `interface_name`)

## 0.5.8

- Add read cache to `catalystcenter_provision_device` resource to improve performance with large state files
- Fix issue with deploying `catalystcenter_fabric_multicast_virtual_networks` and `catalystcenter_fabric_multicast_virtual_network` resources
- Fix issue with `catalystcenter_fabric_port_assignments` resource, [link](https://github.com/CiscoDevNet/terraform-provider-catalystcenter/issues/385)
- Add `catalystcenter_anchor_group` resource and data source for managing wireless anchor groups with support for managed and external mobility anchors
- Add `anchor_group_name` attribute to `catalystcenter_wireless_profile` SSID details for linking SSIDs to anchor groups
- Add `catalystcenter_device_replacement` resource for marking devices for RMA (Return Material Authorization) replacement
- Add `catalystcenter_device_replacement_workflow` resource for triggering the device replacement workflow on marked devices

## 0.5.7

- Add `catalystcenter_power_profile` resource and data source for managing AP power profiles
- Add `clean_up_config` attribute to `catalystcenter_provision_device` and `catalystcenter_provision_devices` resources
- Fix `catalystcenter_network_profile` and `catalystcenter_network_profile_for_sites_assignments` resources failing when a large number of sites are assigned to a network profile

## 0.5.6

- Fix `catalystcenter_ip_pool` and `catalystcenter_ip_pool_reservation` to correctly replace resources when immutable fields change. Added RequiresReplace for fields not supported for in-place updates by the Catalyst Center API
- Fix `catalystcenter_deploy_template` resource to add UUID format validation for deployment ID extracted from API response, preventing false positives when regex matches non-UUID strings

## 0.5.5

- Add `merge_fabric_sites` attribute to `catalystcenter_fabric_l3_virtual_network` resource. When set to `true`, the `fabric_ids` declared in the resource are merged with existing fabric associations on Catalyst Center rather than replacing the entire set
- Fix `catalystcenter_ip_pool` resource to use correct ID field name (`ipPoolName` vs `name`) when the fallback API endpoint is used during resource creation

## 0.5.4

- Fix `catalystcenter_ap_profile` resource and data source with multiple improvements: correct boolean default handling, fix scheduler attribute issues, fix schema validation errors
- Fix `catalystcenter_deploy_template` resource to correctly filter `member_template_deployment_info` parameters when deploying composite templates to a subset of targets
- Fix `catalystcenter_areas`, `catalystcenter_buildings`, and `catalystcenter_floors` resources to automatically retry on error code `NCGR10083`
- Add additional verification for the critical fix introduced in 0.5.3 by adding a GET-before-DELETE check and UUID format validation in the `catalystcenter_provision_device` and `catalystcenter_provision_devices` resources, further protecting against accidental or path traversal–based mass deletions.
- Add `catalystcenter_wireless_profile_site_tag` resource and data source

## 0.5.3

- Fix `catalystcenter_assign_credentials` resource with multiple improvements: automatically retry when encountering "Global Settings Save is in progress" error (NCND00010) by waiting 15 seconds and retrying once; include all credential types in request payload even when null to resolve API error when assigning credentials at global level
- Fix `catalystcenter_deploy_template` resource to properly handle updates to composite template `member_template_deployment_info`, including `redeploy` parameter changes and template variable modifications. Previously, changes to member template configurations were ignored during updates, causing composite templates to not redeploy when member attributes changed
- **CRITICAL FIX**: Prevent DELETE requests to base endpoint when device ID is empty or null in `catalystcenter_provision_device` and `catalystcenter_provision_devices` resources. Previously, empty IDs could result in DELETE requests to `/sda/provisionDevices/`, which the API could interpret as deleting all provisioned devices. The provider now skips delete operations for resources with empty IDs and fails provisioning if device ID cannot be retrieved
- BREAKING CHANGE: Update `auth_type` enum value from `OPEN_SECURED` to `OPEN-SECURED` in `catalystcenter_wireless_ssid` resource to match API specification

## 0.5.2

- Add `catalystcenter_dot11be_profile` resource and data source
- Add `catalystcenter_ap_profile` resource and data source

## 0.5.1

- Fix `catalystcenter_template_version` resource to properly replace the resource when `template_id` is changed
- Update `go-catalystcenter` SDK dependency to `v0.1.11` to support automatic reauthentication of expired tokens
- Add workaround for inconsistent Catalyst Center API behavior in `catalystcenter_ip_pools` data source. The provider retries with an alternative endpoint when the primary returns 404 or 500 errors

## 0.5.0

- Add workaround for inconsistent Catalyst Center API behavior in `catalystcenter_ip_pool` and `catalystcenter_ip_pool_reservation` resources. The provider retries with an alternative endpoint when the primary returns 404 or 500 errors
- BREAKING CHANGE: Modify `params` and `selection_values` attributes in `catalystcenter_deploy_template` and `catalystcenter_template` resources from `Map of String` to `Map of List of String` to support both single and multiple values. Single-element lists are automatically converted to strings when sent to the API for backward compatibility with existing templates
- Add `catalystcenter_global_credential_netconf` resource and data source for managing NETCONF device credentials
- Fix DELETE operation for `catalystcenter_aaa_settings`, `catalystcenter_banner_settings`, `catalystcenter_dhcp_settings`, `catalystcenter_dns_settings`, `catalystcenter_ntp_settings`, `catalystcenter_telemetry_settings`, and `catalystcenter_timezone_settings` resources to send properly structured empty bodies instead of `{}`, resolving NCND* empty input errors
- Fix issue where failed API task errors were silently ignored during resource creation, causing resources to be saved in state with null IDs and leading to idempotency issues on subsequent applies
- Fix DELETE operation for `catalystcenter_network_profile_for_sites_assignments` resource to use individual site unassignment endpoint instead of bulk endpoint, avoiding API limitations and improving reliability when managing large numbers of site assignments
- BREAKING CHANGE: Convert `catalystcenter_areas`, `catalystcenter_buildings`, and `catalystcenter_floors` resources from List to Map type for clearer resource identification using `parent_name_hierarchy/name` keys instead of position-based indexing

## 0.4.7

- Add `catalystcenter_areas`, `catalystcenter_buildings`, `catalystcenter_floors` bulk resources for efficiently managing multiple sites at scale with a single resource declaration
- Add read cache to `catalystcenter_area`, `catalystcenter_building`, `catalystcenter_floor`, `catalystcenter_ip_pool`, and `catalystcenter_ip_pool_reservation` resources to improve performance with large state files
- Add `data_source` and `import` to `catalystcenter_virtual_network_to_fabric_site` resource
- Fix `catalystcenter_discovery` resource to handle API issue where discovery type response is identical for Range and Multi Range types by making `discovery_type` write-only

## 0.4.6

- Fix `catalystcenter_credentials_cli` resource update operation to use correct API endpoint and payload structure
- Fix `catalystcenter_provision_devices` resource to properly populate missing IDs during update operation

## 0.4.5

- Fix `catalystcenter_deploy_template` resource to properly handle `redeploy` attribute when set to `ALWAYS` by creating drift on every apply

## 0.4.4

- Fix `catalystcenter_discovery` resource to use discovery ID for read operations and avoid waiting for discovery completion during creation
- Update the `redeploy` attribute in the `catalystcenter_deploy_template` resource to controls when a template is redeployed. `ALWAYS` redeploys it on every Terraform apply, `ON_CHANGE` redeploys only when the template content changes, and `NEVER` prevents redeployment.
- Round `catalystcenter_floor` resource's length, width and height attributes to 3 decimal places
- Fix issue with `catalystcenter_fabric_multicast_virtual_networks` when `rp_device_location` is `EXTERNAL`
- Fix issue with `catalystcenter_virtual_network_to_fabric_site` resource destroy method
- Fix issue with the destroy operation in the `catalystcenter_provision_devices` resource
- Add `catalystcenter_integrate_ise` resource to accept Cisco ISE server certificate for Cisco ISE server integration

## 0.4.3

- Add `catalystcenter_fabric_devices` resource and data_source to manage multiple fabric devices under same fabric site within single resource
- Add `catalystcenter_fabric_multicast_virtual_networks` resource and data_source to manage multiple multicast virtual networks under same fabric site within single resource
- Add `catalystcenter_fabric_multicast_virtual_network` resource and data_source
- Add `catalystcenter_extranet_policy` resource and data_source

## 0.4.2

- Add `catalystcenter_fabric_ewlc` resource to enable fabric embedded wireless capabilities on switch devices

## 0.4.1

- Add `catalystcenter_provision_access_points` resource to provision multiple access points within single resource
- Fix issue with `catalystcenter_ip_pool_reservation` resource, [link](https://github.com/CiscoDevNet/terraform-provider-catalystcenter/issues/300)

## 0.4.0

- Enhancement to `catalystcenter_provision_device` and `catalystcenter_provision_devices`: during resource creation, if a device is already provisioned, it will now be reprovisioned via a PUT request instead of returning an error
- Add `apply_pending_fabric_events` resource to apply all pending fabric events
- BREAKING CHANGE: Rename resource `catalystcenter_fabric_provision_device` to `catalystcenter_provision_device`
- BREAKING CHANGE: Modified `catalystcenter_assign_credentials` to use the `/dna/intent/api/v1/sites/%v/deviceCredentials` API endpoint instead of `/dna/intent/api/v2/credential-to-site`
- BREAKING CHANGE: Modified `catalystcenter_ip_pool_reservation` to use the `/dna/intent/api/v1/ipam/siteIpAddressPools` API endpoint instead of `/dna/intent/api/v1/reserve-ip-subpool`
- BREAKING CHANGE: Modified `catalystcenter_ip_pool` to use the `/dna/intent/api/v1/ipam/globalIpAddressPools` API endpoint instead of `/api/v2/ippool`
- Fix issue with `catalystcenter_fabric_l2_handoff` idempotency, [link](https://github.com/CiscoDevNet/terraform-provider-catalystcenter/issues/296)
- Add `catalystcenter_provision_devices` resource and data source to provision multiple devices within single resource
- BREAKING CHANGE: Modified `catalystcenter_area` to use the `/dna/intent/api/v1/areas` API endpoint instead of `/dna/intent/api/v1/site`
- BREAKING CHANGE: Modified `catalystcenter_building` to use the `/dna/intent/api/v2/buildings` API endpoint instead of `/dna/intent/api/v1/site`
- Removed deprecated API endpoints from `catalystcenter_image` resource
- BREAKING CHANGE: Removed `catalystcenter_fabric_virtual_network` (deprecated in CC 2.3.7.9). Use `catalystcenter_fabric_l3_virtual_network` instead
- BREAKING CHANGE: Removed `catalystcenter_associate_site_to_network_profile` (deprecated in CC 2.3.7.6). Use `catalystcenter_network_profile_for_sites_assignments` instead
- BREAKING CHANGE: Removed `catalystcenter_network` (deprecated in CC 2.3.7.6). Use `catalystcenter_ntp_settings`, `catalystcenter_dhcp_settings`, `catalystcenter_dns_settings`, `catalystcenter_timezone_settings`, `catalystcenter_banner_settings`, `catalystcenter_telemetry_settings` or `catalystcenter_aaa_settings` instead
- BREAKING CHANGE: Removed `catalystcenter_wireless_enterprise_ssid` (deprecated in CC 2.3.7.6). Use `catalystcenter_wireless_ssid` instead
- BREAKING CHANGE: Removed `catalystcenter_fabric_authentication_profile`. Use `catalystcenter_update_authentication_profile` instead
- BREAKING CHANGE: Removed `catalystcenter_virtual_network_ip_pool` (deprecated in CC 2.3.7.9). Use `catalystcenter_anycast_gateway` or `catalystcenter_anycast_gateways` instead
- BREAKING CHANGE: Modified `catalystcenter_floor` to use the `/dna/intent/api/v2/floors` API endpoint instead of `/dna/intent/api/v1/site`

## 0.3.5

- Change `device_types` attributes in `catalystcenter_template` resource from `List` to `Set`
- Add `data_source` and `import` to `catalystcenter_assign_device_to_site` resource
- Change `border_types` and `device_roles` attributes in `catalystcenter_fabric_device` resource from `List` to `Set`
- Replace `catalystcenter_deploy_template` resource when `params` attribute is changed

## 0.3.4

- Change in `catalystcenter_deploy_template` resource to throw a warning instead of an error when template deployment fails on a device
- Add support for handling more than the API’s maximum number of objects supported in a single request, allowing larger configurations under a single `catalystcenter_fabric_l3_handoff_ip_transits` resource
- Add support for handling more than the API’s maximum number of objects supported in a single request, allowing larger configurations under a single `catalystcenter_anycast_gateways` resource

## 0.3.3

- Change the attribute type of `mappings` in `catalystcenter_fabric_vlan_to_ssid` from `List` to `Set`
- Fix issue with `catalystcenter_deploy_template` where terraform did not properly report an error when a template failed to deploy
- Add `additional_interfaces` and `ap_zones` attributes to `catalystcenter_wireless_profile`
- `catalystcenter_wireless_ssid` change type of attribute `openSsid` to `string`

## 0.3.2

- Add `catalystcenter_template_versions` data source to retrieve a list of all versions of a specified template
- Modify `catalystcenter_deploy_template` to use `deployment_id` as resource `id`
- Add `catalystcenter_anycast_gateways` resource and data source
- BREAKING CHANGE: Rename `preferred_ip_method` attribute of `catalystcenter_discovery` resource to `preferred_mgmt_ip_method`

## 0.3.1

- Add workaround for API defect in `catalystcenter_aaa_settings`: using `TACACS` incorrectly returns `RADIUS` in API response
- Allow the destroy operation on `catalystcenter_assign_device_to_site` if the device has been removed from the inventory

## 0.3.0

- Change data_source and import to use `wireless_profile_name` instead of `id` in `catalystcenter_wireless_profile`
- Add `allow_existing_on_create` attribute to the provider configuration to allow existing objects in Catalyst Center to be managed. This is en experimental feature (use at your own risk)
- Fix issue with `pre_auth_acl_description` in `catalystcenter_update_authentication_profile` resource, [link](https://github.com/CiscoDevNet/terraform-provider-catalystcenter/issues/258)

## 0.2.16

- Add `catalystcenter_fabric_sites` data source to retrieve list of all fabric sites

## 0.2.15

- BREAKING CHANGE: Modified `catalystcenter_virtual_network_to_fabric_site` to use the `/dna/intent/api/v1/sda/layer3VirtualNetworks` API endpoint instead of `/dna/intent/api/v1/business/sda/virtual-network` and remove data_source and import
- Add a debug flag to enable starting a provider in debug mode
- Fix idempotency issue with `catalystcenter_telemetry_settings`

## 0.2.14

- Add data source and import support to `catalystcenter_virtual_network_to_fabric_site`
- Fix create and destroy operation for `catalystcenter_fabric_virtual_network` when using `INFRA_VN` or `DEFAULT_VN`
- Add `catalystcenter_virtual_network_to_fabric_site` data source and import

## 0.2.13

- Fix destroy operation for `catalystcenter_fabric_l3_virtual_network` when using `INFRA_VN` or `DEFAULT_VN`

## 0.2.12

- BREAKING CHANGE: Modified `catalystcenter_wireless_device_provision` resource to use the `/dna/intent/api/v1/wirelessControllers/%v/provision` API endpoint instead of `/dna/intent/api/v1/wireless/provision`
- Add `assign_managed_ap_locations` resource
- Add `reprovision` attribute to `catalystcenter_wireless_device_provision`
- Add `catalystcenter_ip_pools` data source to retrieve list of all global pools

## 0.2.11

- Add mutex to `catalystcenter_assign_device_to_site` resource to prevent multiple concurrent operations
- Add `catalystcenter_sites` data source to retrieve list of all sites

## 0.2.10

- Add enhancement to `catalystcenter_pnp_device` resource, to skip error during DELETE operation, if pnp device was provisioned
- BREAKING CHANGE: Modified `catalystcenter_wireless_rf_profile` resource and data_source to use the `/dna/intent/api/v1/wirelessSettings/rfProfiles` API endpoint instead of `/dna/intent/api/v1/wireless/rf-profile`
- Fix issue with inconsistent state in `catalystcenter_fabric_port_assignments` if static port assignment is cleared out-of-band, [link](https://github.com/CiscoDevNet/terraform-provider-catalystcenter/issues/234)
- Add `catalystcenter_network_profile_for_sites_assignments` resource and data source
- Fix issue with `id` not computed with import in `catalystcenter_xxx_settings` resources, [link](https://github.com/CiscoDevNet/terraform-provider-catalystcenter/issues/232)

## 0.2.9

- Modify `catalystcenter_pnp_device` resource and skip error if device already exists and add to terraform state
- Add 400 406 and 500 status codes for handling manually deleted objects
- Fix issue with list order of `ssid_details` attribute in `catalystcenter_wireless_profile` resource

## 0.2.8

- Remove `authentication_profile_id` attribute from `catalystcenter_update_authentication_profile` and allow modifications to global authentication profiles
- Add support for `INFRA_VN` and `DEFAULT_VN` under `catalystcenter_fabric_l3_virtual_network` resource
- Add `copying_config` attribute to `catalystcenter_deploy_template` resource

## 0.2.7

- Add import and data source to `catalystcenter_update_authentication_profile` resource
- Remove default value from `interface_name` in the `catalystcenter_wireless_profile` resource
- Add import to `catalystcenter_assign_templates_to_tag` resource
- Add `catalystcenter_assign_devices_to_tag` resource and data source

## 0.2.6

- BREAKING CHANGE: Add `network_device_id` attribute to `catalystcenter_wireless_device_provision` resource to fix issue with terraform destroy operation
- Add `catalystcenter_fabric_zone` resource and data source
- Fix issue with updating `catalystcenter_anycast_gateway` while using autogenerated vlan name
- Add `catalystcenter_update_authentication_profile` resource and data_source
- Add `catalystcenter_wireless_interface` resource and data source. This resource only works with Catalyst Center version 2.3.7.9+
- Fix the issue with ID assignment when using multiple interfaces with the same `internal_vlan_id` and `external_vlan_id` in the `catalystcenter_fabric_l2_handoff` resource
- Add the `serial_number` query parameter to the `catalystcenter_pnp_device` data source to fix the issue with result pagination

## 0.2.5

- Add `catalystcenter_fabric_l3_handoff_sda_transit` resource and data source
- Modify `catalystcenter_lan_automation` to use V2 LAN Automation Start API, which supports optional auto-stop processing feature based on the provided timeout or a specific device list, or both.
- Add `catalystcenter_assign_device_to_site` resource. This resource only works with Catalyst Center version 2.3.7.9+
- Improve delete operations to treat `404 Not Found` responses as successful, ensuring idempotent behavior when resources are already removed

## 0.2.4

- Add `redeploy` attribute to `catalystcenter_deploy_template`
- Add `catalystcenter_fabric_l3_handoff_ip_transits` resource and data source
- Add `catalystcenter_update_device_management_address` resource
- Fix issue with terraform not detecting delta in `catalystcenter_device` resource, [link](https://github.com/CiscoDevNet/terraform-provider-catalystcenter/issues/200)
- Make all attributes optional in `catalystcenter_device` resource to match API documentation
- Fix an issue in the `catalystcenter_fabric_l3_virtual_network` resource where modifying the `fabric_ids` attribute would incorrectly recreate L3 Virtual Network
- Add mutex to resources to prevent multiple concurrent operations (such as Create, Update, or Delete) on the same resource instance or API endpoint, in order to bypass the sequential API execution limitation

## 0.2.3

- BREAKING CHANGE: Rename resource `catalystcenter_fabric_port_assignment` to `catalystcenter_fabric_port_assignments` and fix issue with adding/removing ports to/from `catalystcenter_fabric_port_assignments` resource

## 0.2.2

- Fix issue with isGroupBasedPolicyEnforcementEnabled flag missing in `catalystcenter_anycast_gateway` resource, [link](https://github.com/CiscoDevNet/terraform-provider-catalystcenter/issues/190)
- Remove query_param from anchoredSiteId and fabricIds in `catalystcenter_fabric_l3_virtual_network`

## 0.2.1

- Add device unreachability warning to 'update' method in `catalystcenter_fabric_l3_handoff_ip_transit`, `catalystcenter_anycast_gateway`, `catalystcenter_fabric_l2_handoff`, `catalystcenter_fabric_device`, `catalystcenter_fabric_port_assignment` and `catalystcenter_provision_device`
- Add `reprovision` attribute to `catalystcenter_fabric_provision_device`

## 0.2.0

- Fix issue with security group name in `catalystcenter_anycast_gateway` resource, [link](https://github.com/CiscoDevNet/terraform-provider-catalystcenter/issues/179)
- Add `catalystcenter_banner_settings` resource and data source
- Add `catalystcenter_dhcp_settings` resource and data source
- Add `catalystcenter_dns_settings` resource and data source
- Add `catalystcenter_ntp_settings` resource and data source
- Add `catalystcenter_telemetry_settings` resource and data source
- Add `catalystcenter_timezone_settings` resource and data source
- Changed default timeout of asynchronous tasks to 180 seconds

## 0.1.19

- Add update support for individual port assignments with `catalystcenter_fabric_port_assignment` resource
- Add support to auto-generate VLAN name in `catalystcenter_anycast_gateway` resource
- Fix issue with tags removal from templates in `catalystcenter_assign_templates_to_tag` resource, [link](https://github.com/CiscoDevNet/terraform-provider-catalystcenter/issues/165)

## 0.1.18

- Add `catalystcenter_fabric_l3_virtual_network` resource and data source
- Add `Free Space` allowed value to `rf_model` attribute of `catalystcenter_floor` resource
- Add device unreachability warning to 'delete' implementation of `catalystcenter_fabric_l3_handoff_ip_transit`, `catalystcenter_anycast_gateway`, `catalystcenter_fabric_l2_handoff`, `catalystcenter_fabric_device`, `catalystcenter_fabric_port_assignment` and `catalystcenter_provision_device` resources
- Fix issue with `catalystcenter_ip_pool_reservation` resource, [link](https://github.com/CiscoDevNet/terraform-provider-catalystcenter/issues/156)

## 0.1.17

- BREAKING CHANGE: Rename `auth_key_sae_ext_plus_tf` attribute of `catalystcenter_wireless_ssid` resource to `auth_key_sae_ext_plus_ft`
- BREAKING CHANGE: Rename `auth_key8021x_plus_tf` attribute of `catalystcenter_wireless_ssid` resource to `auth_key8021x_plus_ft`
- Add device unreachability warning to `catalystcenter_anycast_gateway`, `catalystcenter_fabric_l2_handoff`, `catalystcenter_fabric_device`, `catalystcenter_fabric_port_assignment` and `catalystcenter_provision_device` resources
- Add `auth_key_psk` and `auth_key_psk_plus_ft` attributes to `catalystcenter_wireless_ssid` resource and data source

## 0.1.16

- Add device unreachability warning to `catalystcenter_fabric_l3_handoff_ip_transit` resource, [link](https://github.com/CiscoDevNet/terraform-provider-catalystcenter/issues/150)
- Add `catalystcenter_fabric_l2_virtual_network` resource and data source
- Remove resource specific asynchronous timeout configuration and use timeout from provider configuration
- Modify `catalystcenter_deploy_template` resource to support deploying composite templates
- Modify `catalystcenter_template_version` resource to use versioned template id as `id` and remove data source

## 0.1.15

- Fix issue in `catalystcenter_fabric_l3_handoff_ip_transit` resource, [link](https://github.com/CiscoDevNet/terraform-provider-catalystcenter/issues/146)

## 0.1.14

- Modify `catalystcenter_deploy_template` resource to support `resource_params`
- Add `catalystcenter_aaa_settings` resource and data source

## 0.1.13

- Modify `anycast_gateway` resource to support pool_type `FABRIC_AP`
- Add composite templates support to `catalystcenter_template` resource
- Fix issue with catalystcenter_ip_pool forces replacement on `catalystcenter_ip_pool` resource, [link](https://github.com/CiscoDevNet/terraform-provider-catalystcenter/issues/125)

## 0.1.12

- Change default timeout for asynchronous operations to 60 seconds and introduce provider attribute `max_timeout` to set a custom timeout

## 0.1.11

- Add `catalystcenter_ fabric_vlan_to_ssid` resource and data source
- Add `catalystcenter_wireless_ssid` resource and data source
- Add `catalystcenter_site` data source
- Add `catalystcenter_fabric_port_assignment` resource and data source
- BREAKING CHANGE: Replace `catalystcenter_peer_transit_network` with `catalystcenter_transit_network` resource and data source to use `/dna/intent/api/v1/sda/transitNetworks` API endpoint, this resource now only works with Catalyst Center version 2.3.7.6+
- Add `catalystcenter_authentication_policy_server` resource and data source
- Fix issue with import of `catalystcenter_ip_pool_reservation` resource, [link](https://github.com/CiscoDevNet/terraform-provider-catalystcenter/issues/122)

## 0.1.10

- Add `catalystcenter_fabric_l2_handoff` resource and data source
- BREAKING CHANGE: Modified `catalystcenter_wireless_profile` resource to use `/intent/api/v1/wirelessProfiles` API endpoint, this resource now only works with Catalyst Center version 2.3.7.6+
- Add `catalystcenter_wireless_device_provision` resource
- Add `catalystcenter_fabric_provision_device` resource and data source
- Add `catalystcenter_assign_templates_to_tag` resource and data source
- Add `catalystcenter_tag` resource and data source
- Add `catalystcenter_pnp_import_devices` resource
- Add `catalystcenter_fabric_device` resource and data source, this resource now only works with Catalyst Center version 2.3.7.5+
- Add `catalystcenter_fabric_l3_handoff_ip_transit` resource and data source
- Add `transitPeerNetworkId` as `id` to `catalystcenter_transit_peer_network` resource
- Add `catalystcenter_anycast_gateway` resource and data source, this resource now only works with Catalyst Center version 2.3.7.5+
- BREAKING CHANGE: Modified `catalystcenter_fabric_site` resource to use `/dna/intent/api/v1/sda/fabricSites` API endpoint, this resource now only works with Catalyst Center version 2.3.7.5+
- Fix issue with mandatory attributes in `catalystcenter_transit_peer_network` resource, [link](https://github.com/CiscoDevNet/terraform-provider-catalystcenter/issues/92)
- BREAKING CHANGE: Fix `catalystcenter_ip_pool` update if more than 25 pools are registered
- BREAKING CHANGE: Rename `radio_type_a_power_treshold_v1` attribute of `catalystcenter_wireless_rf_profile` resource to `radio_type_a_power_threshold_v1`
- BREAKING CHANGE: Rename `radio_type_b_power_treshold_v1` attribute of `catalystcenter_wireless_rf_profile` resource to `radio_type_b_power_threshold_v1`
- BREAKING CHANGE: Rename `radio_type_c_power_treshold_v1` attribute of `catalystcenter_wireless_rf_profile` resource to `radio_type_c_power_threshold_v1`

## 0.1.9

- Fix `mfp_client_protection` attribute validation of `catalystcenter_wireless_enterprise_ssid` resource, [link](https://github.com/CiscoDevNet/terraform-provider-catalystcenter/issues/74)
- BREAKING CHANGE: Modified `wireless_profile` resource to use `/dna/intent/api/v2/wireless/profile` API endpoint, this resource now only works with Catalyst Center version 2.3.7.5+
- Remove default value from ipv6_address_space attribute in `catalystcenter_ip_pool_reservation` resource

## 0.1.8

- Fix import functionality for resources with multipart keys, e.g. `catalystcenter_ip_pool_reservation`

## 0.1.7

- BREAKING CHANGE: Add support for multiple CLI and Day0 templates to `catalystcenter_network_profile` resource and data source

## 0.1.6

- Fix issue with unencoded characters ending up in parts of the URL
- Use `set` type for list attributes with primitive values
- Add `catalystcenter_pnp_config_preview` resource
- Add `catalystcenter_virtual_network_to_fabric_site` resource
- Add `catalystcenter_wireless_profile` resource
- Add `catalystcenter_virtual_network_ip_pool` resource
- Add `floor_number` attribute to `catalystcenter_floor` resource and data source

## 0.1.5

- Add `catalystcenter_fabric_site` resource and data source
- Add `catalystcenter_template_version` resource and data source
- Add `catalystcenter_fabric_authentication_profile` resource and data source
- Fix handling of validation warnings when creating templates
- Make `country`, `address`, `latitude` and `longitude` attributes of `catalystcenter_building` resource optional
- Make `selection_type` attribute of `catalystcenter_template` resource optional
- Add `catalystcenter_deploy_template` resource
- Add `catalystcenter_lan_automation` resource and data source
- Add `catalystcenter_wireless_enterprise_ssid` resource and data source
- Add `catalystcenter_wireless_rf_profile` resource and data source
- Add `catalystcenter_transit_peer_network` resource and data source
- Add `catalystcenter_fabric_virtual_network` resource and data source

## 0.1.4

- Fix import operation of resources
- Add `catalystcenter_device_detail` data source
- Add `catalystcenter_device_discovery` resource and data source
- Add `catalystcenter_device_network_devices` data source
- Add `catalystcenter_device_image` resource
- Add `catalystcenter_device_image_activation` resource
- Add `catalystcenter_device_image_distribution` resource
- Add `catalystcenter_device_associate_site_to_network_profile` resource

## 0.1.3

- Add `catalystcenter_device_role` resource
- BREAKING CHANGE: Rename `catalystcenter_device` resource and data source to `catalystcenter_pnp_device`
- BREAKING CHANGE: Rename `catalystcenter_device_claim_site` resource and data source to `catalystcenter_pnp_device_claim_site`
- Add `catalystcenter_device` resource
- Add `catalystcenter_role` resource and data source
- Add `catalystcenter_user` resource and data source

## 0.1.2

- Fix issue with `catalystcenter_ip_pool_reservation` resource and multiple IP pools under a single site
- Add `catalystcenter_device_claim_site` resource
- Add `catalystcenter_device` resource and data source
- Add `name` query option to `catalystcenter_ip_pool` data source
- Add `description` query option to `catalystcenter_credentials_cli`, `catalystcenter_credentials_https_write`, `catalystcenter_credentials_https_read`, `catalystcenter_credentials_snmpv2_read`, `catalystcenter_credentials_snmpv2_write` and `catalystcenter_credentials_snmpv3` data source
- Add `name` query option to `catalystcenter_project` data source
- Add `name` query option to `catalystcenter_template` data source
- Add `name` query option to `catalystcenter_area` and `catalystcenter_building` data source
- Add `name` query option to `catalystcenter_network_profile` data source

## 0.1.1

- BREAKING CHANGE: Rename `https_read` attribute of `catalystcenter_assign_credentials` to `https_read_id`
- BREAKING CHANGE: Rename `https_write` attribute of `catalystcenter_assign_credentials` to `https_write_id`

## 0.1.0

- Initial release

