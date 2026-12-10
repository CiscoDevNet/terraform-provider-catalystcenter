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
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	cc "github.com/netascode/go-catalystcenter"
	"github.com/tidwall/gjson"
)

// fakeTemplateProfiles is a minimal Catalyst Center for the template <-> network profile detach hook.
type fakeTemplateProfiles struct {
	t           *testing.T
	attached    map[string][]string // template ID -> profile IDs
	deleted     map[string]bool     // profiles that no longer exist
	wipe        bool                // 2.3.7.x: detaching one template removes every template of the profile
	legacyError int                 // failure from the legacy view, independent of the intent API
	deleteError int                 // HTTP failure from the intent API
	requests    []string
}

type fakeTemplateProfilesTransport func(*http.Request) (*http.Response, error)

func (f fakeTemplateProfilesTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func (f *fakeTemplateProfiles) client() *cc.Client {
	c, err := cc.NewClient("https://controller.example", "", "")
	if err != nil {
		f.t.Fatal(err)
	}
	c.Token, c.MaxRetries = "test-token", 0
	c.HttpClient.Transport = fakeTemplateProfilesTransport(f.serve)
	return &c
}

func (f *fakeTemplateProfiles) serve(req *http.Request) (*http.Response, error) {
	body := ""
	if req.Body != nil {
		b, _ := io.ReadAll(req.Body)
		body = string(b)
	}
	f.requests = append(f.requests, req.Method+" "+req.URL.Path)
	reply := func(status int, s string) (*http.Response, error) {
		return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(s)), Request: req}, nil
	}
	p := strings.Split(strings.Trim(req.URL.Path, "/"), "/")
	switch {
	case req.Method == http.MethodGet && strings.HasPrefix(req.URL.Path, "/api/v1/task/"):
		return reply(200, `{"response":{"isError":false,"endTime":1}}`)
	case req.Method == http.MethodGet && strings.HasPrefix(req.URL.Path, "/api/v1/siteprofile/"):
		profile := p[3]
		if f.legacyError != 0 {
			return reply(f.legacyError, `{"response":{},"version":"1.0"}`)
		}
		var attribs []string
		for _, tpl := range sortedKeys(f.attached) {
			if slices.Contains(f.attached[tpl], profile) {
				attribs = append(attribs, fmt.Sprintf(`{"key":"template.id","value":%q}`, tpl))
			}
		}
		attrs := ""
		if len(attribs) > 0 {
			attrs = `{"key":"cli.templates","attribs":[` + strings.Join(attribs, ",") + `]}`
		}
		return reply(200, fmt.Sprintf(`{"response":{"siteProfileUuid":%q,"profileAttributes":[%s]}}`, profile, attrs))
	case strings.HasPrefix(req.URL.Path, "/dna/intent/api/v1/templates/"):
		tpl := p[5]
		if req.Method == http.MethodDelete {
			profile := p[7]
			if f.deleteError != 0 {
				return reply(f.deleteError, `{"response":{}}`)
			}
			if f.deleted[profile] || !slices.Contains(f.attached[tpl], profile) {
				return reply(400, `{"response":{"errorCode":"NCTP10507"}}`)
			}
			for t := range f.attached {
				if f.wipe || t == tpl {
					f.attached[t] = slices.DeleteFunc(slices.Clone(f.attached[t]), func(x string) bool { return x == profile })
				}
			}
			return reply(202, `{"response":{"taskId":"t1"}}`)
		}
		if req.Method == http.MethodPost {
			profile := gjson.Get(body, "profileId").String()
			if slices.Contains(f.attached[tpl], profile) {
				return reply(400, `{"response":{"errorCode":"NCTP10508"}}`)
			}
			f.attached[tpl] = append(f.attached[tpl], profile)
			return reply(202, `{"response":{"taskId":"t2"}}`)
		}
	}
	f.t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
	return reply(404, `{}`)
}

func sortedKeys(m map[string][]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func TestTemplateNetworkProfileDetachMember(t *testing.T) {
	cases := []struct {
		name        string
		wipe        bool
		deleted     bool
		legacyError int
		deleteError int
		wantDelete  bool
		attached    map[string][]string
		want        map[string][]string
		wantErr     bool
	}{
		{name: "3.x detaches only the managed template", wantDelete: true,
			attached: map[string][]string{"T1": {"P"}, "T2": {"P"}, "UI": {"P", "Q"}},
			want:     map[string][]string{"T1": {}, "T2": {"P"}, "UI": {"P", "Q"}}},
		{name: "2.3.7 wipe is repaired, other profiles untouched", wipe: true, wantDelete: true,
			attached: map[string][]string{"T1": {"P"}, "T2": {"P"}, "UI": {"P", "Q"}},
			want:     map[string][]string{"T1": {}, "T2": {"P"}, "UI": {"Q", "P"}}},
		{name: "already detached is not an error", wipe: true, wantDelete: true,
			attached: map[string][]string{"T1": {}, "T2": {"P"}},
			want:     map[string][]string{"T1": {}, "T2": {"P"}}},
		{name: "attached profile, legacy view answers 400", legacyError: 400, wantDelete: true,
			attached: map[string][]string{"T1": {"P"}, "T2": {"P"}},
			want:     map[string][]string{"T1": {}, "T2": {"P"}}},
		{name: "attached profile, legacy view answers 404", legacyError: 404, wantDelete: true,
			attached: map[string][]string{"T1": {"P"}, "T2": {"P"}},
			want:     map[string][]string{"T1": {}, "T2": {"P"}}},
		{name: "deleted profile, intent API answers NCTP10507", deleted: true, legacyError: 400, wantDelete: true,
			attached: map[string][]string{"T1": {}, "T2": {"Q"}},
			want:     map[string][]string{"T1": {}, "T2": {"Q"}}},
		{name: "deleted profile, intent API answers 404", deleted: true, legacyError: 404, deleteError: 404, wantDelete: true,
			attached: map[string][]string{"T1": {}, "T2": {"Q"}},
			want:     map[string][]string{"T1": {}, "T2": {"Q"}}},
		{name: "unexpected intent delete error propagates", legacyError: 404, deleteError: 403, wantDelete: true, wantErr: true,
			attached: map[string][]string{"T1": {"P"}},
			want:     map[string][]string{"T1": {"P"}}},
		{name: "unexpected legacy lookup error prevents writes", legacyError: 403, wantErr: true,
			attached: map[string][]string{"T1": {"P"}},
			want:     map[string][]string{"T1": {"P"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &fakeTemplateProfiles{
				t: t, attached: tc.attached, wipe: tc.wipe, legacyError: tc.legacyError,
				deleteError: tc.deleteError, deleted: map[string]bool{},
			}
			if tc.deleted {
				f.deleted["P"] = true
			}
			r := &TemplateNetworkProfileAssignmentsResource{client: f.client()}
			state := TemplateNetworkProfileAssignments{Id: types.StringValue("T1"), TemplateId: types.StringValue("T1")}
			err := r.detachMember(context.Background(), state, "P")
			if (err != nil) != tc.wantErr {
				t.Fatalf("detachMember error = %v, wantErr %v (requests %v)", err, tc.wantErr, f.requests)
			}
			for tpl, want := range tc.want {
				got := f.attached[tpl]
				if !slices.Equal(slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(want))) {
					t.Errorf("template %s attached to %v, want %v (requests %v)", tpl, got, want, f.requests)
				}
			}
			if gotDelete := slices.Contains(f.requests, "DELETE /dna/intent/api/v1/templates/T1/networkProfilesForSites/P"); gotDelete != tc.wantDelete {
				t.Errorf("sent intent DELETE = %v, want %v (requests %v)", gotDelete, tc.wantDelete, f.requests)
			}
			if tc.legacyError != 0 && slices.ContainsFunc(f.requests, func(s string) bool { return strings.HasPrefix(s, "POST ") }) {
				t.Errorf("cannot restore templates without a snapshot, got %v", f.requests)
			}
		})
	}
}
