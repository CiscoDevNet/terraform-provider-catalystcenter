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

// This file is hand-maintained (not generated) and covers the manual error
// handling of catalystcenter_sync_device_credential.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	cc "github.com/netascode/go-catalystcenter"
	"github.com/tidwall/gjson"
)

func TestIsRetryableSyncDeviceCredentialError(t *testing.T) {
	cases := map[string]bool{
		`{"response":{"errorCode":"NCND00010"}}`: true,
		`{"response":{"errorCode":"NCND00050","detail":"A metric named fusion.appcontainer.network-design-service.resiliency.retry.FailedCallsWithoutRetryAttempt already exists"}}`: true,
		`{"response":{"errorCode":"NCND00050","detail":"Something else went wrong"}}`:                                                                                                false,
		`{"response":{"errorCode":"NCIM11014"}}`: false,
		`{}`:                                     false,
	}
	for body, want := range cases {
		if got := isRetryableSyncDeviceCredentialError(gjson.Parse(body)); got != want {
			t.Errorf("isRetryableSyncDeviceCredentialError(%s) = %v, want %v", body, got, want)
		}
	}
}

func TestSyncDeviceCredentialFailedSubtaskReasons(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path != "/dna/intent/api/v1/task/root-task/tree" {
			http.NotFound(w, req)
			return
		}
		_, _ = w.Write([]byte(`{"response":[
			{"id":"root-task","isError":true,"failureReason":"NCIM11014: Failed to apply credential. Failed count=1"},
			{"id":"device-task","parentId":"root-task","isError":true,"failureReason":"NCIM11015: Failed to apply credential on device with IP 172.16.114.114. The device AAA configuration contains more than one login method."},
			{"id":"info-task","parentId":"device-task","isError":false,"progress":"Failed to apply credential on device. Reason : "}
		]}`))
	}))
	defer server.Close()

	client, err := cc.NewClient(server.URL, "usr", "pwd", cc.MaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	client.Token = "token"
	r := &SyncDeviceCredentialResource{client: &client}

	got := r.failedSubtaskReasons(gjson.Parse(`{"response":{"id":"root-task","isError":true,"errorCode":"NCIM11014"}}`))
	want := "\n\nFailed subtasks:\n  - NCIM11015: Failed to apply credential on device with IP 172.16.114.114. The device AAA configuration contains more than one login method."
	if got != want {
		t.Errorf("failedSubtaskReasons() = %q, want %q", got, want)
	}

	if got := r.failedSubtaskReasons(gjson.Parse(`{"response":{"errorCode":"NCND00050"}}`)); got != "" {
		t.Errorf("failedSubtaskReasons() without a task = %q, want empty", got)
	}
	if got := r.failedSubtaskReasons(gjson.Parse(`{"response":{"id":"unknown","isError":true}}`)); strings.TrimSpace(got) != "" {
		t.Errorf("failedSubtaskReasons() with a failed tree lookup = %q, want empty", got)
	}
}
