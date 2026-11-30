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

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Manual test - the generator does not own this file. An extended node cannot be created through the
// API, so the resource can only be tested against a lab where the switch has already been onboarded by
// Catalyst Center. Set CC_EXTENDED_NODE_NETWORK_DEVICE_ID and CC_EXTENDED_NODE_FABRIC_ID to run it.
// Destroying the resource at the end of the test removes the node from the fabric.
func TestAccCcFabricExtendedNode(t *testing.T) {
	deviceId := os.Getenv("CC_EXTENDED_NODE_NETWORK_DEVICE_ID")
	fabricId := os.Getenv("CC_EXTENDED_NODE_FABRIC_ID")
	if os.Getenv("SDA") == "" || deviceId == "" || fabricId == "" {
		t.Skip("skipping test, set SDA, CC_EXTENDED_NODE_NETWORK_DEVICE_ID and CC_EXTENDED_NODE_FABRIC_ID (an onboarded extended node)")
	}
	config := fmt.Sprintf(`resource "catalystcenter_fabric_extended_node" "test" {
	network_device_id = %q
	fabric_id = %q
}
`, deviceId, fabricId)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: config,
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("catalystcenter_fabric_extended_node.test", "network_device_id", deviceId),
				resource.TestCheckResourceAttr("catalystcenter_fabric_extended_node.test", "fabric_id", fabricId),
				resource.TestCheckResourceAttrSet("catalystcenter_fabric_extended_node.test", "id"),
			),
		}},
	})
}

func TestIsExtendedNodeRoles(t *testing.T) {
	cases := []struct {
		roles []string
		want  bool
	}{
		{[]string{"EXTENDED_NODE"}, true},
		{[]string{"POLICY_EXTENDED_NODE"}, true},
		{[]string{"EDGE_NODE"}, false},
		{[]string{"EDGE_NODE", "EXTENDED_NODE"}, true},
		{[]string{"BORDER_NODE", "CONTROL_PLANE_NODE"}, false},
		{[]string{}, false},
		{nil, false},
	}
	for _, c := range cases {
		if got := isExtendedNodeRoles(c.roles); got != c.want {
			t.Errorf("isExtendedNodeRoles(%v) = %v, want %v", c.roles, got, c.want)
		}
	}
}
