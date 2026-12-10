//go:build ignore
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
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/CiscoDevNet/terraform-provider-catalystcenter/internal/provider/helpers"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)
// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types
{{- $name := camelCase .Name}}
type {{camelCase .Name}} struct {
	Id types.String `tfsdk:"id"`
{{- range .Attributes}}
{{- if not .Value}}
{{- if isNestedMap .}}
	{{toGoName .TfName}} map[string]{{$name}}{{toGoName .TfName}} `tfsdk:"{{.TfName}}"`
{{- else if isNestedListSet .}}
	{{toGoName .TfName}} []{{$name}}{{toGoName .TfName}} `tfsdk:"{{.TfName}}"`
{{- else}}
	{{toGoName .TfName}} types.{{.Type}} `tfsdk:"{{.TfName}}"`
{{- end}}
{{- end}}
{{- end}}
}

{{ range .Attributes}}
{{- if not .Value}}
{{- $childName := toGoName .TfName}}
{{- if isNestedListSetMap .}}
type {{$name}}{{toGoName .TfName}} struct {
{{- range .Attributes}}
{{- if not .Value}}
	{{- if isNestedMap .}}
	{{toGoName .TfName}} map[string]{{$name}}{{$childName}}{{toGoName .TfName}} `tfsdk:"{{.TfName}}"`
	{{- else if isNestedListSetMap .}}
	{{toGoName .TfName}} []{{$name}}{{$childName}}{{toGoName .TfName}} `tfsdk:"{{.TfName}}"`
{{- else}}
	{{toGoName .TfName}} types.{{.Type}} `tfsdk:"{{.TfName}}"`
{{- end}}
{{- end}}
{{- end}}
}
{{- end}}
{{- end}}
{{ end}}

{{ range .Attributes}}
{{- if not .Value}}
{{- $childName := toGoName .TfName}}
{{- if isNestedListSetMap .}}
{{ range .Attributes}}
{{- if not .Value}}
{{- $childChildName := toGoName .TfName}}
{{- if isNestedListSetMap .}}
type {{$name}}{{$childName}}{{toGoName .TfName}} struct {
{{- range .Attributes}}
{{- if not .Value}}
	{{- if isNestedMap .}}
	{{toGoName .TfName}} map[string]{{$name}}{{$childName}}{{$childChildName}}{{toGoName .TfName}} `tfsdk:"{{.TfName}}"`
	{{- else if isNestedListSetMap .}}
	{{toGoName .TfName}} []{{$name}}{{$childName}}{{$childChildName}}{{toGoName .TfName}} `tfsdk:"{{.TfName}}"`
{{- else}}
	{{toGoName .TfName}} types.{{.Type}} `tfsdk:"{{.TfName}}"`
{{- end}}
{{- end}}
{{- end}}
}
{{- end}}
{{- end}}
{{- end}}
{{- end}}
{{- end}}
{{ end}}

{{ range .Attributes}}
{{- if not .Value}}
{{- $childName := toGoName .TfName}}
{{- if isNestedListSetMap .}}
{{ range .Attributes}}
{{- if not .Value}}
{{- $childChildName := toGoName .TfName}}
{{- if isNestedListSetMap .}}
{{ range .Attributes}}
{{- if not .Value}}
{{- if isNestedListSetMap .}}
type {{$name}}{{$childName}}{{$childChildName}}{{toGoName .TfName}} struct {
{{- range .Attributes}}
{{- if not .Value}}
	{{toGoName .TfName}} types.{{.Type}} `tfsdk:"{{.TfName}}"`
{{- end}}
{{- end}}
}
{{- end}}
{{- end}}
{{- end}}
{{- end}}
{{- end}}
{{- end}}
{{- end}}
{{- end}}
{{ end}}
// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin getPath
func (data {{camelCase .Name}}) getPath() string {
	{{- if hasReference .Attributes}}
		return fmt.Sprintf("{{.RestEndpoint}}"{{range .Attributes}}{{if and .Reference (not .Computed)}}, url.QueryEscape(data.{{toGoName .TfName}}.Value{{.Type}}()){{end}}{{end}})
	{{- else}}
		return "{{.RestEndpoint}}"
	{{- end}}
}
// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin getFallbackPath
{{if .FallbackRestEndpoint}}
func (data {{camelCase .Name}}) getFallbackPath() string {
	{{- if hasReference .Attributes}}
		return fmt.Sprintf("{{.FallbackRestEndpoint}}"{{range .Attributes}}{{if .Reference}}, url.QueryEscape(data.{{toGoName .TfName}}.Value{{.Type}}()){{end}}{{end}})
	{{- else}}
		return "{{.FallbackRestEndpoint}}"
	{{- end}}
}
{{- end}}
// End of section. //template:end getFallbackPath

// Section below is generated&owned by "gen/generator.go". //template:begin getPathDelete
{{if .DeleteRestEndpoint}}
func (data {{camelCase .Name}}) getPathDelete() string {
	{{- if and (hasReference .Attributes) (strContains .DeleteRestEndpoint "%v")}}
		return fmt.Sprintf("{{.DeleteRestEndpoint}}"{{range .Attributes}}{{if .Reference}}, url.QueryEscape(data.{{toGoName .TfName}}.Value{{.Type}}()){{end}}{{end}})
	{{- else}}
		return "{{.DeleteRestEndpoint}}"
	{{- end}}
}
{{end}}
// End of section. //template:end getPathDelete

// Section below is generated&owned by "gen/generator.go". //template:begin getPathGet
{{if .GetRestEndpoint}}
func (data {{camelCase .Name}}) getPathGet() string {
	{{- if and (hasReference .Attributes) (strContains .GetRestEndpoint "%v")}}
		return fmt.Sprintf("{{.GetRestEndpoint}}"{{range .Attributes}}{{if .Reference}}, url.QueryEscape(data.{{toGoName .TfName}}.Value{{.Type}}()){{end}}{{end}})
	{{- else}}
		return "{{.GetRestEndpoint}}"
	{{- end}}
}
{{end}}
// End of section. //template:end getPathGet

// Section below is generated&owned by "gen/generator.go". //template:begin getPathPost
{{if .PostRestEndpoint}}
func (data {{camelCase .Name}}) getPathPost() string {
	{{- if and (hasReference .Attributes) (strContains .PostRestEndpoint "%v")}}
		return fmt.Sprintf("{{.PostRestEndpoint}}"{{range .Attributes}}{{if and .Reference (not .Computed)}}, url.QueryEscape(data.{{toGoName .TfName}}.Value{{.Type}}()){{end}}{{end}})
	{{- else}}
		return "{{.PostRestEndpoint}}"
	{{- end}}
}
{{end}}
// End of section. //template:end getPathPost

// Section below is generated&owned by "gen/generator.go". //template:begin getPathPut
{{if .PutRestEndpoint}}
func (data {{camelCase .Name}}) getPathPut() string {
	{{- if and (hasReference .Attributes) (strContains .PutRestEndpoint "%v")}}
		return fmt.Sprintf("{{.PutRestEndpoint}}"{{range .Attributes}}{{if .Reference}}, url.QueryEscape(data.{{toGoName .TfName}}.Value{{.Type}}()){{end}}{{end}})
	{{- else}}
		return "{{.PutRestEndpoint}}"
	{{- end}}
}
{{end}}
// End of section. //template:end getPathPut

// Section below is generated&owned by "gen/generator.go". //template:begin getPathIdQuery
{{if .IdQueryRestEndpoint}}
func (data {{camelCase .Name}}) getPathIdQuery() string {
	{{- if and (hasReference .Attributes) (strContains .IdQueryRestEndpoint "%v")}}
		return fmt.Sprintf("{{.IdQueryRestEndpoint}}"{{range .Attributes}}{{if and .Reference (not .Computed)}}, url.QueryEscape(data.{{toGoName .TfName}}.Value{{.Type}}()){{end}}{{end}})
	{{- else}}
		return "{{.IdQueryRestEndpoint}}"
	{{- end}}
}
{{end}}
// End of section. //template:end getPathIdQuery

// Section below is generated&owned by "gen/generator.go". //template:begin toBody
func (data {{camelCase .Name}}) toBody(ctx context.Context, state {{camelCase .Name}}) string {
	{{- if .RootList}}
	body := "[]"
	{{- else}}
	body := ""
	{{- end}}
	put := false
	if state.Id.ValueString() != "" {
		put = true
		{{- if .PutIdIncludePath}}
		body, _ = sjson.Set(body, "{{ .PutIdIncludePath}}", state.Id.ValueString())
		{{- end}}
	}
	_ = put
	{{- range .Attributes}}
	{{- if .Value}}
	{{- if .ValueCondition}}
	if {{.ValueCondition}} {
		{{- if .PutDataPath}}
		if put {
			body, _ = sjson.Set(body, "{{.PutDataPath}}.{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
		} else {
			body, _ = sjson.Set(body, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
		}
		{{- else}}
		body, _ = sjson.Set(body, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
		{{- end}}
	}
	{{- else}}
	{{- if .PutDataPath}}
	if put {
		{{- if eq .PutDataPath "_"}}
		body, _ = sjson.Set(body, "{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
		{{- else}}
		body, _ = sjson.Set(body, "{{.PutDataPath}}.{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
		{{- end}}
	} else {
		body, _ = sjson.Set(body, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
	}
	{{- else}}
	body, _ = sjson.Set(body, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
	{{- end}}
	{{- end}}
	{{- else if and (not .Reference) (not .CreateQueryPath) (not .QueryParamNoBody) (not .WoVersion) (or .ModelName .DataPath (isNestedListSetMap .))}}
	{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
	if {{- if .Computed}} data.{{toGoName .TfName}}.Value{{if eq .Type "Int64"}}Int64() != 0{{else}}String() != ""{{end}} &&{{- end}} !data.{{toGoName .TfName}}.IsNull() {{if .ExcludeFromPut}}&& put == false{{end}} {
		{{- if .PutDataPath}}
		if put {
			{{- if eq .PutDataPath "_"}}
			body, _ = sjson.Set(body, "{{.ModelName}}", data.{{toGoName .TfName}}.Value{{.Type}}())
			{{- else}}
			body, _ = sjson.Set(body, "{{.PutDataPath}}.{{.ModelName}}", data.{{toGoName .TfName}}.Value{{.Type}}())
			{{- end}}
		} else {
			body, _ = sjson.Set(body, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", data.{{toGoName .TfName}}.Value{{.Type}}())
		}
		{{- else}}
		body, _ = sjson.Set(body, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", data.{{toGoName .TfName}}.Value{{.Type}}())
		{{- end}}
	}
	{{- else if isListSet .}}
	if !data.{{toGoName .TfName}}.IsNull() {
		var values []{{if isStringListSet .}}string{{else if isInt64ListSet .}}int64{{end}}
		data.{{toGoName .TfName}}.ElementsAs(ctx, &values, false)
		{{- if .PutDataPath}}
		if put {
			{{- if eq .PutDataPath "_"}}
			body, _ = sjson.Set(body, "{{.ModelName}}", values)
			{{- else}}
			body, _ = sjson.Set(body, "{{.PutDataPath}}.{{.ModelName}}", values)
			{{- end}}
		} else {
			body, _ = sjson.Set(body, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", values)
		}
		{{- else}}
		body, _ = sjson.Set(body, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", values)
		{{- end}}
	}
	{{- else if and (eq .Type "Map") (not (isNestedMap .))}}
	if !data.{{toGoName .TfName}}.IsNull() {
		{{- if $.NoRead}}
		var listValues map[string]types.List
		data.{{toGoName .TfName}}.ElementsAs(ctx, &listValues, false)
		params := make(map[string]any)
		for k, v := range listValues {
			var strList []string
			v.ElementsAs(ctx, &strList, false)
			if len(strList) == 1 {
				params[k] = strList[0]
			} else {
				params[k] = strList
			}
		}
		{{- if .PutDataPath}}
		if put {
			{{- if eq .PutDataPath "_"}}
			body, _ = sjson.Set(body, "{{.ModelName}}", params)
			{{- else}}
			body, _ = sjson.Set(body, "{{.PutDataPath}}.{{.ModelName}}", params)
			{{- end}}
		} else {
			body, _ = sjson.Set(body, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", params)
		}
		{{- else}}
		body, _ = sjson.Set(body, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", params)
		{{- end}}
		{{- else}}
		var values map[string]string
		data.{{toGoName .TfName}}.ElementsAs(ctx, &values, false)
		{{- if .PutDataPath}}
		if put {
			{{- if eq .PutDataPath "_"}}
			body, _ = sjson.Set(body, "{{.ModelName}}", values)
			{{- else}}
			body, _ = sjson.Set(body, "{{.PutDataPath}}.{{.ModelName}}", values)
			{{- end}}
		} else {
			body, _ = sjson.Set(body, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", values)
		}
		{{- else}}
		body, _ = sjson.Set(body, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", values)
		{{- end}}
		{{- end}}
	}
	{{- else if isNestedListSetMap .}}
	{{- if .AlwaysInclude}}
	if true {
	{{- else}}
	if len(data.{{toGoName .TfName}}) > 0 {
	{{- end}}
		{{- if or .DataPath .ModelName}}
		{{- if .PutDataPath}}
		if put {
			body, _ = sjson.Set(body, "{{.PutDataPath}}.{{.ModelName}}", []interface{}{})
		} else {
			body, _ = sjson.Set(body, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", []interface{}{})
		}
		{{- else}}
		body, _ = sjson.Set(body, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", []interface{}{})
		{{- end}}
		{{- end}}
		for _, item := range data.{{toGoName .TfName}} {
			itemBody := ""
			{{- range .Attributes}}
			{{- if .Value}}
			{{- if .ValueCondition}}
			if {{.ValueCondition}} {
				{{- if .PutDataPath}}
				if put {
					itemBody, _ = sjson.Set(itemBody, "{{.PutDataPath}}.{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
				} else {
					itemBody, _ = sjson.Set(itemBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
				}
				{{- else}}
				itemBody, _ = sjson.Set(itemBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
				{{- end}}
			}
			{{- else}}
			{{- if .PutDataPath}}
			if put {
				itemBody, _ = sjson.Set(itemBody, "{{.PutDataPath}}.{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
			} else {
				itemBody, _ = sjson.Set(itemBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
			}
			{{- else}}
			itemBody, _ = sjson.Set(itemBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
			{{- end}}
			{{- end}}
			{{- else if and (not .Reference) (not .QueryParamNoBody) (not .WoVersion) (or .ModelName .DataPath (isNestedListSetMap .))}}
			{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
			if {{- if .Computed}} item.{{toGoName .TfName}}.Value{{if eq .Type "Int64"}}Int64() != 0{{else}}String() != ""{{end}} &&{{- end}} !item.{{toGoName .TfName}}.IsNull() {{if .ExcludeFromPut}}&& put == false{{end}} {
				{{- if .PutDataPath}}
				if put {
					itemBody, _ = sjson.Set(itemBody, "{{.PutDataPath}}.{{.ModelName}}", item.{{toGoName .TfName}}.Value{{.Type}}())
				} else {
					itemBody, _ = sjson.Set(itemBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", item.{{toGoName .TfName}}.Value{{.Type}}())
				}
				{{- else}}
				itemBody, _ = sjson.Set(itemBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", item.{{toGoName .TfName}}.Value{{.Type}}())
				{{- end}}
			}
			{{- else if isListSet .}}
			if !item.{{toGoName .TfName}}.IsNull() {
				var values []{{if isStringListSet .}}string{{else if isInt64ListSet .}}int64{{end}}
				item.{{toGoName .TfName}}.ElementsAs(ctx, &values, false)
				{{- if .PutDataPath}}
				if put {
					itemBody, _ = sjson.Set(itemBody, "{{.PutDataPath}}.{{.ModelName}}", values)
				} else {
					itemBody, _ = sjson.Set(itemBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", values)
				}
				{{- else}}
				itemBody, _ = sjson.Set(itemBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", values)
				{{- end}}
			}
			{{- else if and (eq .Type "Map") (not (isNestedMap .))}}
			if !item.{{toGoName .TfName}}.IsNull() {
				{{- if $.NoRead}}
				var listValues map[string]types.List
				item.{{toGoName .TfName}}.ElementsAs(ctx, &listValues, false)
				params := make(map[string]any)
				for k, v := range listValues {
					var strList []string
					v.ElementsAs(ctx, &strList, false)
					if len(strList) == 1 {
						params[k] = strList[0]
					} else {
						params[k] = strList
					}
				}
				{{- if .PutDataPath}}
				if put {
					itemBody, _ = sjson.Set(itemBody, "{{.PutDataPath}}.{{.ModelName}}", params)
				} else {
					itemBody, _ = sjson.Set(itemBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", params)
				}
				{{- else}}
				itemBody, _ = sjson.Set(itemBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", params)
				{{- end}}
				{{- else}}
				var values map[string]string
				item.{{toGoName .TfName}}.ElementsAs(ctx, &values, false)
				{{- if .PutDataPath}}
				if put {
					itemBody, _ = sjson.Set(itemBody, "{{.PutDataPath}}.{{.ModelName}}", values)
				} else {
					itemBody, _ = sjson.Set(itemBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", values)
				}
				{{- else}}
				itemBody, _ = sjson.Set(itemBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", values)
				{{- end}}
				{{- end}}
			}
			{{- else if isNestedListSetMap .}}
			{{- if .AlwaysInclude}}
			if true {
			{{- else}}
			if len(item.{{toGoName .TfName}}) > 0 {
			{{- end}}
				{{- if .PutDataPath}}
				if put {
					itemBody, _ = sjson.Set(itemBody, "{{.PutDataPath}}.{{.ModelName}}", []interface{}{})
				} else {
					itemBody, _ = sjson.Set(itemBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", []interface{}{})
				}
				{{- else}}
				itemBody, _ = sjson.Set(itemBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", []interface{}{})
				{{- end}}
				for _, childItem := range item.{{toGoName .TfName}} {
					itemChildBody := ""
					{{- range .Attributes}}
					{{- if .Value}}
					{{- if .ValueCondition}}
					if {{.ValueCondition}} {
						{{- if .PutDataPath}}
						if put {
							itemChildBody, _ = sjson.Set(itemChildBody, "{{.PutDataPath}}.{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
						} else {
							itemChildBody, _ = sjson.Set(itemChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
						}
						{{- else}}
						itemChildBody, _ = sjson.Set(itemChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
						{{- end}}
					}
					{{- else}}
					{{- if .PutDataPath}}
					if put {
						itemChildBody, _ = sjson.Set(itemChildBody, "{{.PutDataPath}}.{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
					} else {
						itemChildBody, _ = sjson.Set(itemChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
					}
					{{- else}}
					itemChildBody, _ = sjson.Set(itemChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
					{{- end}}
					{{- end}}
					{{- else if and (not .Reference) (not .QueryParamNoBody) (not .WoVersion) (or .ModelName .DataPath (isNestedListSetMap .))}}
					{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
					if !childItem.{{toGoName .TfName}}.IsNull() {
						{{- if .PutDataPath}}
						if put {
							itemChildBody, _ = sjson.Set(itemChildBody, "{{.PutDataPath}}.{{.ModelName}}", childItem.{{toGoName .TfName}}.Value{{.Type}}())
						} else {
							itemChildBody, _ = sjson.Set(itemChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", childItem.{{toGoName .TfName}}.Value{{.Type}}())
						}
						{{- else}}
						itemChildBody, _ = sjson.Set(itemChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", childItem.{{toGoName .TfName}}.Value{{.Type}}())
						{{- end}}
					}
					{{- else if isListSet .}}
					if !childItem.{{toGoName .TfName}}.IsNull() {
						var values []{{if isStringListSet .}}string{{else if isInt64ListSet .}}int64{{end}}
						childItem.{{toGoName .TfName}}.ElementsAs(ctx, &values, false)
						{{- if .PutDataPath}}
						if put {
							itemChildBody, _ = sjson.Set(itemChildBody, "{{.PutDataPath}}.{{.ModelName}}", values)
						} else {
							itemChildBody, _ = sjson.Set(itemChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", values)
						}
						{{- else}}
						itemChildBody, _ = sjson.Set(itemChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", values)
						{{- end}}
					}
					{{- else if and (eq .Type "Map") (not (isNestedMap .))}}
					if !childItem.{{toGoName .TfName}}.IsNull() {
						{{- if $.NoRead}}
						var listValues map[string]types.List
						childItem.{{toGoName .TfName}}.ElementsAs(ctx, &listValues, false)
						params := make(map[string]any)
						for k, v := range listValues {
							var strList []string
							v.ElementsAs(ctx, &strList, false)
							if len(strList) == 1 {
								params[k] = strList[0]
							} else {
								params[k] = strList
							}
						}
						{{- if .PutDataPath}}
						if put {
							itemChildBody, _ = sjson.Set(itemChildBody, "{{.PutDataPath}}.{{.ModelName}}", params)
						} else {
							itemChildBody, _ = sjson.Set(itemChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", params)
						}
						{{- else}}
						itemChildBody, _ = sjson.Set(itemChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", params)
						{{- end}}
						{{- else}}
						var values map[string]string
						childItem.{{toGoName .TfName}}.ElementsAs(ctx, &values, false)
						{{- if .PutDataPath}}
						if put {
							itemChildBody, _ = sjson.Set(itemChildBody, "{{.PutDataPath}}.{{.ModelName}}", values)
						} else {
							itemChildBody, _ = sjson.Set(itemChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", values)
						}
						{{- else}}
						itemChildBody, _ = sjson.Set(itemChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", values)
						{{- end}}
						{{- end}}
					}
					{{- else if isNestedListSetMap .}}
					{{- if .AlwaysInclude}}
					if true {
					{{- else}}
					if len(childItem.{{toGoName .TfName}}) > 0 {
					{{- end}}
						{{- if .PutDataPath}}
						if put {
							itemChildBody, _ = sjson.Set(itemChildBody, "{{.PutDataPath}}.{{.ModelName}}", []interface{}{})
						} else {
							itemChildBody, _ = sjson.Set(itemChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", []interface{}{})
						}
						{{- else}}
						itemChildBody, _ = sjson.Set(itemChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", []interface{}{})
						{{- end}}
						for _, childChildItem := range childItem.{{toGoName .TfName}} {
							itemChildChildBody := ""
							{{- range .Attributes}}
							{{- if .Value}}
							{{- if .ValueCondition}}
							if {{.ValueCondition}} {
								{{- if .PutDataPath}}
								if put {
									itemChildChildBody, _ = sjson.Set(itemChildChildBody, "{{.PutDataPath}}.{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
								} else {
									itemChildChildBody, _ = sjson.Set(itemChildChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
								}
								{{- else}}
								itemChildChildBody, _ = sjson.Set(itemChildChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
								{{- end}}
							}
							{{- else}}
							{{- if .PutDataPath}}
							if put {
								itemChildChildBody, _ = sjson.Set(itemChildChildBody, "{{.PutDataPath}}.{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
							} else {
								itemChildChildBody, _ = sjson.Set(itemChildChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
							}
							{{- else}}
							itemChildChildBody, _ = sjson.Set(itemChildChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{if eq .Type "String"}}"{{end}}{{.Value}}{{if eq .Type "String"}}"{{end}})
							{{- end}}
							{{- end}}
		{{- else if and (not .Reference) (not .QueryParamNoBody) (not .WoVersion) (or .ModelName .DataPath (isNestedListSetMap .))}}
							{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
							if !childChildItem.{{toGoName .TfName}}.IsNull() {
								{{- if .PutDataPath}}
								if put {
									itemChildChildBody, _ = sjson.Set(itemChildChildBody, "{{.PutDataPath}}.{{.ModelName}}", childChildItem.{{toGoName .TfName}}.Value{{.Type}}())
								} else {
									itemChildChildBody, _ = sjson.Set(itemChildChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", childChildItem.{{toGoName .TfName}}.Value{{.Type}}())
								}
								{{- else}}
								itemChildChildBody, _ = sjson.Set(itemChildChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", childChildItem.{{toGoName .TfName}}.Value{{.Type}}())
								{{- end}}
							}
							{{- else if isListSet .}}
							if !childChildItem.{{toGoName .TfName}}.IsNull() {
								var values []{{if isStringListSet .}}string{{else if isInt64ListSet .}}int64{{end}}
								childChildItem.{{toGoName .TfName}}.ElementsAs(ctx, &values, false)
								{{- if .PutDataPath}}
								if put {
									itemChildChildBody, _ = sjson.Set(itemChildChildBody, "{{.PutDataPath}}.{{.ModelName}}", values)
								} else {
									itemChildChildBody, _ = sjson.Set(itemChildChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", values)
								}
								{{- else}}
								itemChildChildBody, _ = sjson.Set(itemChildChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", values)
								{{- end}}
							}
							{{- else if and (eq .Type "Map") (not (isNestedMap .))}}
							if !childChildItem.{{toGoName .TfName}}.IsNull() {
								{{- if $.NoRead}}
								var listValues map[string]types.List
								childChildItem.{{toGoName .TfName}}.ElementsAs(ctx, &listValues, false)
								params := make(map[string]any)
								for k, v := range listValues {
									var strList []string
									v.ElementsAs(ctx, &strList, false)
									if len(strList) == 1 {
										params[k] = strList[0]
									} else {
										params[k] = strList
									}
								}
								{{- if .PutDataPath}}
								if put {
									itemChildChildBody, _ = sjson.Set(itemChildChildBody, "{{.PutDataPath}}.{{.ModelName}}", params)
								} else {
									itemChildChildBody, _ = sjson.Set(itemChildChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", params)
								}
								{{- else}}
								itemChildChildBody, _ = sjson.Set(itemChildChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", params)
								{{- end}}
								{{- else}}
								var values map[string]string
								childChildItem.{{toGoName .TfName}}.ElementsAs(ctx, &values, false)
								{{- if .PutDataPath}}
								if put {
									itemChildChildBody, _ = sjson.Set(itemChildChildBody, "{{.PutDataPath}}.{{.ModelName}}", values)
								} else {
									itemChildChildBody, _ = sjson.Set(itemChildChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", values)
								}
								{{- else}}
								itemChildChildBody, _ = sjson.Set(itemChildChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", values)
								{{- end}}
								{{- end}}
							}
							{{- end}}
							{{- end}}
							{{- end}}
							{{- if .PutDataPath}}
							if put {
								itemChildBody, _ = sjson.SetRaw(itemChildBody, "{{.PutDataPath}}.{{.ModelName}}.-1", itemChildChildBody)
							} else {
								itemChildBody, _ = sjson.SetRaw(itemChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}.-1", itemChildChildBody)
							}
							{{- else}}
							itemChildBody, _ = sjson.SetRaw(itemChildBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}.-1", itemChildChildBody)
							{{- end}}
						}
					}
					{{- end}}
					{{- end}}
					{{- end}}
					{{- if .PutDataPath}}
					if put {
						itemBody, _ = sjson.SetRaw(itemBody, "{{.PutDataPath}}.{{.ModelName}}.-1", itemChildBody)
					} else {
						itemBody, _ = sjson.SetRaw(itemBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}.-1", itemChildBody)
					}
					{{- else}}
					itemBody, _ = sjson.SetRaw(itemBody, "{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}.-1", itemChildBody)
					{{- end}}
				}
			}
			{{- end}}
			{{- end}}
			{{- end}}
			{{- if .PutDataPath}}
			if put {
				body, _ = sjson.SetRaw(body, "{{.PutDataPath}}.{{if .ModelName}}{{.ModelName}}.{{end}}-1", itemBody)
			} else {
				body, _ = sjson.SetRaw(body, "{{if .DataPath}}{{.DataPath}}.{{end}}{{if .ModelName}}{{.ModelName}}.{{end}}-1", itemBody)
			}
			{{- else}}
			body, _ = sjson.SetRaw(body, "{{if .DataPath}}{{.DataPath}}.{{end}}{{if .ModelName}}{{.ModelName}}.{{end}}-1", itemBody)
			{{- end}}
		}
	}
	{{- end}}
	{{- end}}
	{{- end}}
	return body
}
// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody
func (data *{{camelCase .Name}}) fromBody(ctx context.Context, res gjson.Result) {
	{{- if .RootList}}
	{{- range .Attributes}}
	{{if .ResponseDataPath}}
	res = res.Get("{{.ResponseDataPath}}")
	{{- end}}
	{{- end}}
	{{- end}}
	{{- if .DataSourceNoId}}
	// Retrieve the 'id' attribute, if Data Source doesn't require id
	{{- if hasId .Attributes}}
		{{- $id := getId .Attributes}}
	data.Id = types.StringValue(fmt.Sprint(data.{{toGoName $id.TfName}}.Value{{$id.Type}}()))
	{{- else }}
	if value := res.Get("{{if .IdFromQueryPath}}{{if eq .IdFromQueryPath "." }}{{else}}{{.IdFromQueryPath}}.{{end}}{{if .IdFromQueryPathAttribute}}{{.IdFromQueryPathAttribute}}{{else}}id{{end}}{{end}}"); value.Exists() {
		data.Id = types.StringValue(value.String())
	} else {
		data.Id = types.StringNull()
	}
	{{- end}}
	{{- end}}
	{{- range .Attributes}}
	{{- if and .WriteOnly .ExcludeTest (eq .Type "Bool") (not .QueryParamNoBody) }}
	if value := res.Get("{{if .ResponseDataPath}}{{.ResponseDataPath}}{{else}}{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}{{end}}"); value.Exists() && !data.{{toGoName .TfName}}.IsNull() {
		data.{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "Float64"}}{{floatReadExpr "value" .}}{{else}}value.{{if eq .Type "Int64"}}Int{{else}}{{.Type}}{{end}}(){{end}})
	} else {
		data.{{toGoName .TfName}} = types.{{.Type}}Value(false)
	}
	{{- else if and (not .Value) (not .WriteOnly) (not .WoVersion) (not .Reference) (not .CreateQueryPath) (not .QueryParamNoBody)}}
	{{- $cname := toGoName .TfName}}
	{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
	if value := res.Get("{{if .ResponseDataPath}}{{.ResponseDataPath}}{{else}}{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}{{end}}"); value.Exists(){{if and .NullOnEmpty (eq .Type "String")}} && value.String() != ""{{end}} {
		data.{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "Float64"}}{{floatReadExpr "value" .}}{{else}}value.{{if eq .Type "Int64"}}Int{{else}}{{.Type}}{{end}}(){{end}})
	}{{if or .FallbackResponseDataPath .FallbackResponseModelName}} else if value := res.Get("{{if .FallbackResponseDataPath}}{{.FallbackResponseDataPath}}{{else}}{{.FallbackResponseModelName}}{{end}}"); value.Exists(){{if and .NullOnEmpty (eq .Type "String")}} && value.String() != ""{{end}} {
		data.{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "Float64"}}{{floatReadExpr "value" .}}{{else}}value.{{if eq .Type "Int64"}}Int{{else}}{{.Type}}{{end}}(){{end}})
	}{{end}} else {
		{{- if .DefaultValue}}
		data.{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "String"}}"{{end}}{{.DefaultValue}}{{if eq .Type "String"}}"{{end}})
		{{- else}}
		data.{{toGoName .TfName}} = types.{{.Type}}Null()
		{{- end}}
	}
	{{- else if isListSet .}}
	if value := res.Get("{{if .ResponseDataPath}}{{.ResponseDataPath}}{{else}}{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}{{end}}"); value.Exists() && len(value.Array()) > 0 {
		data.{{toGoName .TfName}} = helpers.Get{{.ElementType}}{{.Type}}(value.Array())
	}{{if or .FallbackResponseDataPath .FallbackResponseModelName}} else if value := res.Get("{{if .FallbackResponseDataPath}}{{.FallbackResponseDataPath}}{{else}}{{.FallbackResponseModelName}}{{end}}"); value.Exists() && len(value.Array()) > 0 {
		data.{{toGoName .TfName}} = helpers.Get{{.ElementType}}{{.Type}}(value.Array())
	}{{end}} else {
		data.{{toGoName .TfName}} = types.{{.Type}}Null(types.{{.ElementType}}Type)
	}
	{{- else if and (eq .Type "Map") (not (isNestedMap .))}}
	if value := res.Get("{{if .ResponseDataPath}}{{.ResponseDataPath}}{{else}}{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}{{end}}"); value.Exists() && len(value.Map()) > 0 {
		data.{{toGoName .TfName}} = helpers.GetStringMap(value.Map())
	} else {
		data.{{toGoName .TfName}} = types.MapNull(types.StringType)
	}
	{{- else if isNestedListSetMap .}}
	if value := res{{if .ModelName}}.Get("{{if .ResponseDataPath}}{{.ResponseDataPath}}{{else}}{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}{{end}}"){{end}}; value.Exists() && len(value.Array()) > 0 {
		{{- if isNestedMap .}}
		data.{{toGoName .TfName}} = make(map[string]{{$name}}{{toGoName .TfName}})
		{{- else}}
		data.{{toGoName .TfName}} = make([]{{$name}}{{toGoName .TfName}}, 0)
		{{- end}}
		value.ForEach(func(k, v gjson.Result) bool {
			item := {{$name}}{{toGoName .TfName}}{}
			{{- range .Attributes}}
			{{- $ccname := toGoName .TfName}}
			{{- if and .WriteOnly .Mandatory }}
			item.{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "Bool"}}false{{else if eq .Type "Int64"}}0{{else if eq .Type "String"}}""{{else}}{{.Type}}{{end}})
			{{- end}}
			{{- if and .WriteOnly .ExcludeTest (eq .Type "Bool") (not .QueryParamNoBody) }}
			if cValue := v.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); cValue.Exists() {
				item.{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "Float64"}}{{floatReadExpr "cValue" .}}{{else}}cValue.{{if eq .Type "Int64"}}Int{{else}}{{.Type}}{{end}}(){{end}})
			} else {
				item.{{toGoName .TfName}} = types.{{.Type}}Value(false)
			}
			{{- else if and (not .Value) (not .WriteOnly) (not .WoVersion) (not .Reference)}}
			{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
			if cValue := v.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); cValue.Exists(){{if and .NullOnEmpty (eq .Type "String")}} && cValue.String() != ""{{end}} {
				item.{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "Float64"}}{{floatReadExpr "cValue" .}}{{else}}cValue.{{if eq .Type "Int64"}}Int{{else}}{{.Type}}{{end}}(){{end}})
			} else {
				{{- if .DefaultValue}}
				item.{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "String"}}"{{end}}{{.DefaultValue}}{{if eq .Type "String"}}"{{end}})
				{{- else}}
				item.{{toGoName .TfName}} = types.{{.Type}}Null()
				{{- end}}
			}
			{{- else if isListSet .}}
			if cValue := v.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); cValue.Exists() && len(cValue.Array()) > 0 {
				item.{{toGoName .TfName}} = helpers.Get{{.ElementType}}{{.Type}}(cValue.Array())
			} else {
				item.{{toGoName .TfName}} = types.{{.Type}}Null(types.{{.ElementType}}Type)
			}
			{{- else if and (eq .Type "Map") (not (isNestedMap .))}}
			if cValue := v.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); cValue.Exists() && len(cValue.Map()) > 0 {
				item.{{toGoName .TfName}} = helpers.GetStringMap(cValue.Map())
			} else {
				item.{{toGoName .TfName}} = types.MapNull(types.StringType)
			}
			{{- else if isNestedListSetMap .}}
			if cValue := v.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); cValue.Exists() && len(cValue.Array()) > 0 {
				item.{{toGoName .TfName}} = make([]{{$name}}{{$cname}}{{toGoName .TfName}}, 0)
				cValue.ForEach(func(ck, cv gjson.Result) bool {
					cItem := {{$name}}{{$cname}}{{toGoName .TfName}}{}
					{{- range .Attributes}}
					{{- if and (not .Value) (not .WriteOnly) (not .WoVersion) (not .Reference)}}
					{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
					if ccValue := cv.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); ccValue.Exists(){{if and .NullOnEmpty (eq .Type "String")}} && ccValue.String() != ""{{end}} {
						cItem.{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "Float64"}}{{floatReadExpr "ccValue" .}}{{else}}ccValue.{{if eq .Type "Int64"}}Int{{else}}{{.Type}}{{end}}(){{end}})
					} else {
						{{- if .DefaultValue}}
						cItem.{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "String"}}"{{end}}{{.DefaultValue}}{{if eq .Type "String"}}"{{end}})
						{{- else}}
						cItem.{{toGoName .TfName}} = types.{{.Type}}Null()
						{{- end}}
					}
					{{- else if isListSet .}}
					if ccValue := cv.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); ccValue.Exists() && len(ccValue.Array()) > 0 {
						cItem.{{toGoName .TfName}} = helpers.Get{{.ElementType}}{{.Type}}(ccValue.Array())
					} else {
						cItem.{{toGoName .TfName}} = types.{{.Type}}Null(types.{{.ElementType}}Type)
					}
					{{- else if and (eq .Type "Map") (not (isNestedMap .))}}
					if ccValue := cv.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); ccValue.Exists() && len(ccValue.Map()) > 0 {
						cItem.{{toGoName .TfName}} = helpers.GetStringMap(ccValue.Map())
					} else {
						cItem.{{toGoName .TfName}} = types.MapNull(types.StringType)
					}
					{{- else if isNestedListSetMap .}}
					if ccValue := cv.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); ccValue.Exists() && len(ccValue.Array()) > 0 {
						cItem.{{toGoName .TfName}} = make([]{{$name}}{{$cname}}{{$ccname}}{{toGoName .TfName}}, 0)
						ccValue.ForEach(func(cck, ccv gjson.Result) bool {
							ccItem := {{$name}}{{$cname}}{{$ccname}}{{toGoName .TfName}}{}
							{{- range .Attributes}}
							{{- if and (not .Value) (not .WriteOnly) (not .WoVersion) (not .Reference)}}
							{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
							if cccValue := ccv.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); cccValue.Exists(){{if and .NullOnEmpty (eq .Type "String")}} && cccValue.String() != ""{{end}} {
								ccItem.{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "Float64"}}{{floatReadExpr "cccValue" .}}{{else}}cccValue.{{if eq .Type "Int64"}}Int{{else}}{{.Type}}{{end}}(){{end}})
							} else {
								{{- if .DefaultValue}}
								ccItem.{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "String"}}"{{end}}{{.DefaultValue}}{{if eq .Type "String"}}"{{end}})
								{{- else}}
								ccItem.{{toGoName .TfName}} = types.{{.Type}}Null()
								{{- end}}
							}
							{{- else if isListSet .}}
							if cccValue := ccv.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); cccValue.Exists() && len(cccValue.Array()) > 0 {
								ccItem.{{toGoName .TfName}} = helpers.Get{{.ElementType}}{{.Type}}(cccValue.Array())
							} else {
								ccItem.{{toGoName .TfName}} = types.{{.Type}}Null(types.{{.ElementType}}Type)
							}
							{{- else if and (eq .Type "Map") (not (isNestedMap .))}}
							if cccValue := ccv.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); cccValue.Exists() && len(cccValue.Map()) > 0 {
								ccItem.{{toGoName .TfName}} = helpers.GetStringMap(cccValue.Map())
							} else {
								ccItem.{{toGoName .TfName}} = types.MapNull(types.StringType)
							}
							{{- end}}
							{{- end}}
							{{- end}}
							cItem.{{toGoName .TfName}} = append(cItem.{{toGoName .TfName}}, ccItem)
							return true
						})
					}
					{{- end}}
					{{- end}}
					{{- end}}
					item.{{toGoName .TfName}} = append(item.{{toGoName .TfName}}, cItem)
					return true
				})
			}
			{{- end}}
			{{- end}}
			{{- end}}
			{{- if isNestedMap .}}
			key := {{range $i, $kp := getKeyPartAttributes .Attributes}}{{if $i}} + "_" + {{end}}{{if eq $kp.Type "Int64"}}fmt.Sprintf("%v", item.{{toGoName $kp.TfName}}.ValueInt64()){{else if eq $kp.Type "Bool"}}fmt.Sprintf("%v", item.{{toGoName $kp.TfName}}.ValueBool()){{else}}item.{{toGoName $kp.TfName}}.ValueString(){{end}}{{end}}
			data.{{toGoName .TfName}}[key] = item
			{{- else}}
			data.{{toGoName .TfName}} = append(data.{{toGoName .TfName}}, item)
			{{- end}}
			return true
		})
	}
	{{- end}}
	{{- end}}
	{{- end}}
}
// End of section. //template:end fromBody

// Section below is generated&owned by "gen/generator.go". //template:begin updateFromBody
func (data *{{camelCase .Name}}) updateFromBody(ctx context.Context, res gjson.Result) {
	{{- $chunkElementName := "" }} 
	{{- $chunkIsNestedMap := false }}
	{{- range  .Attributes}}
	{{- if .MaxElementsInRootList}}
	{{- $chunkElementName = .TfName }}
	{{- $chunkIsNestedMap = isNestedMap . }}
	{{- if isNestedMap .}}
	final := make(map[string]{{$name}}{{toGoName .TfName}})
	{{- else}}
	var final []{{$name}}{{toGoName .TfName}}
	{{- end}}
	{{- end}}
	{{- end}}
	{{- if .RootList}}
	{{- range .Attributes}}
	{{if .ResponseDataPath}}
	res = res.Get("{{.ResponseDataPath}}")
	{{- end}}
	{{- end}}
	{{- end}}
	{{- range .Attributes}}
	{{- if and .WriteOnly .ExcludeTest (eq .Type "Bool") (not .QueryParamNoBody) }}
	if value := res.Get("{{if .ResponseDataPath}}{{.ResponseDataPath}}{{else}}{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}{{end}}"); value.Exists() && !data.{{toGoName .TfName}}.IsNull() {
		data.{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "Float64"}}{{floatReadExpr "value" .}}{{else}}value.{{if eq .Type "Int64"}}Int{{else}}{{.Type}}{{end}}(){{end}})
	} else {
		data.{{toGoName .TfName}} = types.{{.Type}}Value(false)
	}
	{{- else if and (not .Value) (not .WriteOnly) (not .WoVersion) (not .Reference) (not .CreateQueryPath) (not .QueryParamNoBody)}}
	{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
	if value := res.Get("{{if .ResponseDataPath}}{{.ResponseDataPath}}{{else}}{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}{{end}}"); value.Exists(){{if and .NullOnEmpty (eq .Type "String")}} && value.String() != ""{{end}} && !data.{{toGoName .TfName}}.IsNull() {
		data.{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "Float64"}}{{floatReadExpr "value" .}}{{else}}value.{{if eq .Type "Int64"}}Int{{else}}{{.Type}}{{end}}(){{end}})
	}{{if or .FallbackResponseDataPath .FallbackResponseModelName}} else if value := res.Get("{{if .FallbackResponseDataPath}}{{.FallbackResponseDataPath}}{{else}}{{.FallbackResponseModelName}}{{end}}"); value.Exists(){{if and .NullOnEmpty (eq .Type "String")}} && value.String() != ""{{end}} && !data.{{toGoName .TfName}}.IsNull() {
		data.{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "Float64"}}{{floatReadExpr "value" .}}{{else}}value.{{if eq .Type "Int64"}}Int{{else}}{{.Type}}{{end}}(){{end}})
	}{{end}} else {{if .DefaultValue}}if data.{{toGoName .TfName}}.Value{{.Type}}() != {{if eq .Type "String"}}"{{end}}{{.DefaultValue}}{{if eq .Type "String"}}"{{end}} {{end}}{
		data.{{toGoName .TfName}} = types.{{.Type}}Null()
	}
	{{- else if isListSet .}}
	if value := res.Get("{{if .ResponseDataPath}}{{.ResponseDataPath}}{{else}}{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}{{end}}"); value.Exists() && !data.{{toGoName .TfName}}.IsNull() {
		{{- if and .IgnoreExtraResponseValues (eq .Type "Set") (eq .ElementType "String")}}
		data.{{toGoName .TfName}} = helpers.KeepStringSetIn(ctx, data.{{toGoName .TfName}}, value.Array())
		{{- else}}
		data.{{toGoName .TfName}} = helpers.Get{{.ElementType}}{{.Type}}(value.Array())
		{{- end}}
	}{{if or .FallbackResponseDataPath .FallbackResponseModelName}} else if value := res.Get("{{if .FallbackResponseDataPath}}{{.FallbackResponseDataPath}}{{else}}{{.FallbackResponseModelName}}{{end}}"); value.Exists() && !data.{{toGoName .TfName}}.IsNull() {
		{{- if and .IgnoreExtraResponseValues (eq .Type "Set") (eq .ElementType "String")}}
		data.{{toGoName .TfName}} = helpers.KeepStringSetIn(ctx, data.{{toGoName .TfName}}, value.Array())
		{{- else}}
		data.{{toGoName .TfName}} = helpers.Get{{.ElementType}}{{.Type}}(value.Array())
		{{- end}}
	}{{end}} else {
		data.{{toGoName .TfName}} = types.{{.Type}}Null(types.{{.ElementType}}Type)
	}
	{{- else if and (eq .Type "Map") (not (isNestedMap .))}}
	if value := res.Get("{{if .ResponseDataPath}}{{.ResponseDataPath}}{{else}}{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}{{end}}"); value.Exists() && !data.{{toGoName .TfName}}.IsNull() {
		data.{{toGoName .TfName}} = helpers.GetStringMap(value.Map())
	}{{if or .FallbackResponseDataPath .FallbackResponseModelName}} else if value := res.Get("{{if .FallbackResponseDataPath}}{{.FallbackResponseDataPath}}{{else}}{{.FallbackResponseModelName}}{{end}}"); value.Exists() && !data.{{toGoName .TfName}}.IsNull() {
		data.{{toGoName .TfName}} = helpers.GetStringMap(value.Map())
	}{{end}} else {
		data.{{toGoName .TfName}} = types.MapNull(types.StringType)
	}
	{{- else if isNestedMap .}}
	if value := res{{if .ModelName}}.Get("{{if .ResponseDataPath}}{{.ResponseDataPath}}{{else}}{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}{{end}}"){{end}}; value.Exists() {
		for mapKey, mapItem := range data.{{toGoName .TfName}} {
			value.ForEach(func(_, v gjson.Result) bool {
				computedKey := {{range $i, $kp := getKeyPartAttributes .Attributes}}{{if $i}} + "_" + {{end}}{{if eq $kp.Type "Int64"}}fmt.Sprintf("%v", v.Get("{{if $kp.DataPath}}{{$kp.DataPath}}.{{end}}{{$kp.ModelName}}").Int()){{else if eq $kp.Type "Bool"}}fmt.Sprintf("%v", v.Get("{{if $kp.DataPath}}{{$kp.DataPath}}.{{end}}{{$kp.ModelName}}").Bool()){{else}}v.Get("{{if $kp.DataPath}}{{$kp.DataPath}}.{{end}}{{$kp.ModelName}}").String(){{end}}{{end}}
				if computedKey != mapKey {
					return true
				}
				{{- range .Attributes}}
				{{- if and (not .Value) (not .WriteOnly) (not .WoVersion) (not .Reference)}}
				{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
				if fv := v.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); fv.Exists() && !mapItem.{{toGoName .TfName}}.IsNull() {
					mapItem.{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "Float64"}}{{floatReadExpr "fv" .}}{{else}}fv.{{if eq .Type "Int64"}}Int{{else}}{{.Type}}{{end}}(){{end}})
				} else {{if .DefaultValue}}if mapItem.{{toGoName .TfName}}.Value{{.Type}}() != {{if eq .Type "String"}}"{{end}}{{.DefaultValue}}{{if eq .Type "String"}}"{{end}} {{end}}{
					mapItem.{{toGoName .TfName}} = types.{{.Type}}Null()
				}
				{{- else if isListSet .}}
				if fv := v.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); fv.Exists() && !mapItem.{{toGoName .TfName}}.IsNull() {
					mapItem.{{toGoName .TfName}} = helpers.Get{{.ElementType}}{{.Type}}(fv.Array())
				} else {
					mapItem.{{toGoName .TfName}} = types.{{.Type}}Null(types.{{.ElementType}}Type)
				}
				{{- else if and (eq .Type "Map") (not (isNestedMap .))}}
				if fv := v.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); fv.Exists() && !mapItem.{{toGoName .TfName}}.IsNull() {
					mapItem.{{toGoName .TfName}} = helpers.GetStringMap(fv.Map())
				} else {
					mapItem.{{toGoName .TfName}} = types.MapNull(types.StringType)
				}
				{{- end}}
				{{- end}}
				{{- end}}
				{{- if ne $chunkElementName ""}}
				if !mapItem.Id.IsNull() {
					final[mapKey] = mapItem
				}
				{{- else}}
				data.{{toGoName .TfName}}[mapKey] = mapItem
				{{- end}}
				return false
			})
		}
	}
	{{- else if isNestedListSetMap .}}
	{{- $list := (toGoName .TfName)}}
	for i := range data.{{toGoName .TfName}} {
		{{- if and (isNestedListSet .) (eq .MaxList 1)}}
		values := res{{if .ModelName}}.Get("{{if .ResponseDataPath}}{{.ResponseDataPath}}{{else}}{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}{{end}}"){{end}}.Array()
		if len(values) != 1 {
			data.{{$list}} = nil
			break
		}
		r := values[0]
		{{- else}}
		keys := [...]string{ {{$noId := not (hasId .Attributes)}}{{range .Attributes}}{{if or .Id $noId}}{{if or (eq .Type "Int64") (eq .Type "Bool") (eq .Type "String")}}"{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{end}}{{end}}{{end}} }
		keyValues := [...]string{ {{$noId := not (hasId .Attributes)}}{{range .Attributes}}{{if or .Id $noId}}{{if eq .Type "Int64"}}strconv.FormatInt(data.{{$list}}[i].{{toGoName .TfName}}.ValueInt64(), 10), {{else if eq .Type "Bool"}}strconv.FormatBool(data.{{$list}}[i].{{toGoName .TfName}}.ValueBool()), {{else if eq .Type "String"}}data.{{$list}}[i].{{toGoName .TfName}}.Value{{.Type}}(), {{end}}{{end}}{{end}} }
		{{- if hasComputedRefreshValueInKeys .Attributes}}
		emptyKeys := [...]string{ {{range .Attributes}}{{if .ComputedRefreshValue}}"{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{end}}{{end}} }
		{{- end}}

		var r gjson.Result
		res.{{if .ModelName}}Get("{{if .ResponseDataPath}}{{.ResponseDataPath}}{{else}}{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}{{end}}").{{end}}ForEach(
			func(_, v gjson.Result) bool {
				found := false
				for ik := range keys {
					{{- if hasComputedRefreshValueInKeys .Attributes}}
					if v.Get(keys[ik]).String() == keyValues[ik] || slices.Contains(emptyKeys[:], keys[ik]) && keyValues[ik] == "" {
					{{- else}}
					if v.Get(keys[ik]).String() == keyValues[ik] {
					{{- end}}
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
		{{- end}}
		{{- if $.SkipUnmatchedRows}}
		if !r.Exists() {
			continue
		}
		{{- end}}

		{{- range .Attributes}}
		{{- if and .WriteOnly .ExcludeTest (eq .Type "Bool") }}
		if value := r.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); value.Exists() && !data.{{$list}}[i].{{toGoName .TfName}}.IsNull() {
			data.{{$list}}[i].{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "Float64"}}{{floatReadExpr "value" .}}{{else}}value.{{if eq .Type "Int64"}}Int{{else}}{{.Type}}{{end}}(){{end}})
		} else {{if .DefaultValue}}if data.{{$list}}[i].{{toGoName .TfName}}.Value{{.Type}}() != {{if eq .Type "String"}}"{{end}}{{.DefaultValue}}{{if eq .Type "String"}}"{{end}} {{end}}{
			data.{{$list}}[i].{{toGoName .TfName}} = types.{{.Type}}Value(false)
		}		
		{{- else if and (not .Value) (not .WriteOnly) (not .WoVersion) (not .Reference)}}
		{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
		if value := r.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); value.Exists(){{if and .NullOnEmpty (eq .Type "String")}} && value.String() != ""{{end}}{{if not (and $.RootListUpdateRefresh .Computed (eq .ModelName "id"))}} && !data.{{$list}}[i].{{toGoName .TfName}}.IsNull(){{end}} {
			data.{{$list}}[i].{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "Float64"}}{{floatReadExpr "value" .}}{{else}}value.{{if eq .Type "Int64"}}Int{{else}}{{.Type}}{{end}}(){{end}})
		} else {{if .DefaultValue}}if data.{{$list}}[i].{{toGoName .TfName}}.Value{{.Type}}() != {{if eq .Type "String"}}"{{end}}{{.DefaultValue}}{{if eq .Type "String"}}"{{end}} {{end}}{
			data.{{$list}}[i].{{toGoName .TfName}} = types.{{.Type}}Null()
		}
		{{- else if isListSet .}}
		if value := r.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); value.Exists() && !data.{{$list}}[i].{{toGoName .TfName}}.IsNull() {
			data.{{$list}}[i].{{toGoName .TfName}} = helpers.Get{{.ElementType}}{{.Type}}(value.Array())
		} else {
			data.{{$list}}[i].{{toGoName .TfName}} = types.{{.Type}}Null(types.{{.ElementType}}Type)
		}
		{{- else if and (eq .Type "Map") (not (isNestedMap .))}}
		if value := r.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); value.Exists() && !data.{{$list}}[i].{{toGoName .TfName}}.IsNull() {
			data.{{$list}}[i].{{toGoName .TfName}} = helpers.GetStringMap(value.Map())
		} else {
			data.{{$list}}[i].{{toGoName .TfName}} = types.MapNull(types.StringType)
		}
		{{- else if isNestedListSetMap .}}
		{{- $clist := (toGoName .TfName)}}
		for ci := range data.{{$list}}[i].{{toGoName .TfName}} {
			{{- if and (isNestedListSet .) (eq .MaxList 1)}}
			values := r.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}").Array()
			if len(values) != 1 {
				data.{{$list}}[i].{{$clist}} = nil
				break
			}
			cr := values[0]
			{{- else}}
			keys := [...]string{ {{$noId := not (hasId .Attributes)}}{{range .Attributes}}{{if or .Id $noId}}{{if or (eq .Type "Int64") (eq .Type "Bool") (eq .Type "String")}}"{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{end}}{{end}}{{end}} }
			keyValues := [...]string{ {{$noId := not (hasId .Attributes)}}{{range .Attributes}}{{if or .Id $noId}}{{if eq .Type "Int64"}}strconv.FormatInt(data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}}.ValueInt64(), 10), {{else if eq .Type "Bool"}}strconv.FormatBool(data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}}.ValueBool()), {{else if eq .Type "String"}}data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}}.Value{{.Type}}(), {{end}}{{end}}{{end}} }
			{{- if hasComputedRefreshValueInKeys .Attributes}}
			emptyKeys := [...]string{ {{range .Attributes}}{{if .ComputedRefreshValue}}"{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{end}}{{end}} }
			{{- end}}

			var cr gjson.Result
			r.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}").ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						{{- if hasComputedRefreshValueInKeys .Attributes}}
						if v.Get(keys[ik]).String() == keyValues[ik] || slices.Contains(emptyKeys[:], keys[ik]) && keyValues[ik] == "" {
						{{- else}}
						if v.Get(keys[ik]).String() == keyValues[ik] {
						{{- end}}
							found = true
							continue
						}
						found = false
						break
					}
					if found {
						cr = v
						return false
					}
					return true
				},
			)
			{{- end}}

			{{- range .Attributes}}
			{{- if and (not .Value) (not .WriteOnly) (not .WoVersion) (not .Reference)}}
			{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
			if value := cr.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); value.Exists(){{if and .NullOnEmpty (eq .Type "String")}} && value.String() != ""{{end}} && !data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}}.IsNull() {
				data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "Float64"}}{{floatReadExpr "value" .}}{{else}}value.{{if eq .Type "Int64"}}Int{{else}}{{.Type}}{{end}}(){{end}})
			} else {{if .DefaultValue}}if data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}}.Value{{.Type}}() != {{if eq .Type "String"}}"{{end}}{{.DefaultValue}}{{if eq .Type "String"}}"{{end}} {{end}}{
				data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}} = types.{{.Type}}Null()
			}
			{{- else if isListSet .}}
			if value := cr.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); value.Exists() && !data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}}.IsNull() {
				data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}} = helpers.Get{{.ElementType}}{{.Type}}(value.Array())
			} else {
				data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}} = types.{{.Type}}Null(types.{{.ElementType}}Type)
			}
			{{- else if and (eq .Type "Map") (not (isNestedMap .))}}
			if value := cr.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); value.Exists() && !data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}}.IsNull() {
				data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}} = helpers.GetStringMap(value.Map())
			} else {
				data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}} = types.MapNull(types.StringType)
			}
			{{- else if isNestedListSetMap .}}
			{{- $cclist := (toGoName .TfName)}}
			for cci := range data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}} {
				{{- if and (isNestedListSet .) (eq .MaxList 1)}}
				values := cr.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}").Array()
				if len(values) != 1 {
					data.{{$list}}[i].{{$clist}}[ci].{{$cclist}} = nil
					break
				}
				ccr := values[0]
				{{- else}}
				keys := [...]string{ {{$noId := not (hasId .Attributes)}}{{range .Attributes}}{{if or .Id $noId}}{{if or (eq .Type "Int64") (eq .Type "Bool") (eq .Type "String")}}"{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{end}}{{end}}{{end}} }
				keyValues := [...]string{ {{$noId := not (hasId .Attributes)}}{{range .Attributes}}{{if or .Id $noId}}{{if eq .Type "Int64"}}strconv.FormatInt(data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}}.ValueInt64(), 10), {{else if eq .Type "Bool"}}strconv.FormatBool(data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}}.ValueBool()), {{else if eq .Type "String"}}data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}}.Value{{.Type}}(), {{end}}{{end}}{{end}} }
				{{- if hasComputedRefreshValueInKeys .Attributes}}
				emptyKeys := [...]string{ {{range .Attributes}}{{if .ComputedRefreshValue}}"{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{end}}{{end}} }
				{{- end}}

				var ccr gjson.Result
				cr.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}").ForEach(
					func(_, v gjson.Result) bool {
						found := false
						for ik := range keys {
							{{- if hasComputedRefreshValueInKeys .Attributes}}
							if v.Get(keys[ik]).String() == keyValues[ik] || slices.Contains(emptyKeys[:], keys[ik]) && keyValues[ik] == "" {
							{{- else}}
							if v.Get(keys[ik]).String() == keyValues[ik] {
							{{- end}}
								found = true
								continue
							}
							found = false
							break
						}
						if found {
							ccr = v
							return false
						}
						return true
					},
				)
				{{- end}}

				{{- range .Attributes}}
				{{- if and (not .Value) (not .WriteOnly) (not .WoVersion) (not .Reference)}}
				{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
				if value := ccr.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); value.Exists(){{if and .NullOnEmpty (eq .Type "String")}} && value.String() != ""{{end}} && !data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}}.IsNull() {
					data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "Float64"}}{{floatReadExpr "value" .}}{{else}}value.{{if eq .Type "Int64"}}Int{{else}}{{.Type}}{{end}}(){{end}})
				} else {{if .DefaultValue}}if data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}}.Value{{.Type}}() != {{if eq .Type "String"}}"{{end}}{{.DefaultValue}}{{if eq .Type "String"}}"{{end}} {{end}}{
					data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}} = types.{{.Type}}Null()
				}
				{{- else if isListSet .}}
				if value := ccr.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); value.Exists() && !data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}}.IsNull() {
					data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}} = helpers.Get{{.ElementType}}{{.Type}}(value.Array())
				} else {
					data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}} = types.{{.Type}}Null(types.{{.ElementType}}Type)
				}
				{{- else if and (eq .Type "Map") (not (isNestedMap .))}}
				if value := ccr.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); value.Exists() && !data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}}.IsNull() {
					data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}} = helpers.GetStringMap(value.Map())
				} else {
					data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}} = types.MapNull(types.StringType)
				}
				{{- end}}
				{{- end}}
				{{- end}}
			}

			{{- end}}
			{{- end}}
			{{- end}}
		}
		{{- end}}
		{{- end}}
		{{- end}}
		{{- if ne $chunkElementName "" }}
		{{- if $chunkIsNestedMap }}
		if data.{{toGoName $chunkElementName}}[i].Id != types.StringNull() {
			final[i] = data.{{toGoName $chunkElementName}}[i]
		}
		{{- else}}
		if data.{{toGoName $chunkElementName}}[i].Id != types.StringNull() {
			final = append(final, data.{{toGoName $chunkElementName}}[i])
		}
		{{- end}}
		{{- end}}
	}
	{{- end}}
	{{- end}}
	{{- end}}
	{{- if $chunkElementName }} 
	data.{{toGoName $chunkElementName}} = final
	{{- end}}
}
// End of section. //template:end updateFromBody

{{if .UpdateComputed}}
// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyUnknowns

// fromBodyUnknowns updates the Unknown Computed tfstate values from a JSON.
// Known values are not changed (usual for Computed attributes with UseStateForUnknown or with Default).
func (data *{{camelCase .Name}}) fromBodyUnknowns(ctx context.Context, res gjson.Result) {
{{- if .RootList}}
{{- range .Attributes}}
{{if .ResponseDataPath}}
res = res.Get("{{.ResponseDataPath}}")
{{- end}}
{{- end}}
{{- end}}
{{- range .Attributes}}
{{- if and (not .Value) (not .WriteOnly) (not .WoVersion) (not .Reference) (not .CreateQueryPath) (not .QueryParamNoBody)}}
{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
if data.{{toGoName .TfName}}.IsUnknown() {
	if value := res.Get("{{if .ResponseDataPath}}{{.ResponseDataPath}}{{else}}{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}{{end}}"); value.Exists() && !data.{{toGoName .TfName}}.IsNull() {
		data.{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "Float64"}}{{floatReadExpr "value" .}}{{else}}value.{{if eq .Type "Int64"}}Int{{else}}{{.Type}}{{end}}(){{end}})
	} else {{if .DefaultValue}}if data.{{toGoName .TfName}}.Value{{.Type}}() != {{if eq .Type "String"}}"{{end}}{{.DefaultValue}}{{if eq .Type "String"}}"{{end}} {{end}}{
		data.{{toGoName .TfName}} = types.{{.Type}}Null()
	}
}
{{- else if isListSet .}}
if value := res.Get("{{if .ResponseDataPath}}{{.ResponseDataPath}}{{else}}{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}{{end}}"); value.Exists() && !data.{{toGoName .TfName}}.IsNull() {
	data.{{toGoName .TfName}} = helpers.Get{{.ElementType}}{{.Type}}(value.Array())
} else {
	data.{{toGoName .TfName}} = types.{{.Type}}Null(types.{{.ElementType}}Type)
}
{{- else if and (eq .Type "Map") (not (isNestedMap .))}}
if value := res.Get("{{if .ResponseDataPath}}{{.ResponseDataPath}}{{else}}{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}{{end}}"); value.Exists() && !data.{{toGoName .TfName}}.IsNull() {
	data.{{toGoName .TfName}} = helpers.GetStringMap(value.Map())
} else {
	data.{{toGoName .TfName}} = types.MapNull(types.StringType)
}
{{- else if isNestedMap .}}
{{- $list := (toGoName .TfName)}}
if value := res{{if .ModelName}}.Get("{{if .ResponseDataPath}}{{.ResponseDataPath}}{{else}}{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}{{end}}"){{end}}; value.Exists() {
	for mapKey, mapItem := range data.{{toGoName .TfName}} {
		value.ForEach(func(_, v gjson.Result) bool {
			computedKey := {{range $i, $kp := getKeyPartAttributes .Attributes}}{{if $i}} + "_" + {{end}}{{if eq $kp.Type "Int64"}}fmt.Sprintf("%v", v.Get("{{if $kp.DataPath}}{{$kp.DataPath}}.{{end}}{{$kp.ModelName}}").Int()){{else if eq $kp.Type "Bool"}}fmt.Sprintf("%v", v.Get("{{if $kp.DataPath}}{{$kp.DataPath}}.{{end}}{{$kp.ModelName}}").Bool()){{else}}v.Get("{{if $kp.DataPath}}{{$kp.DataPath}}.{{end}}{{$kp.ModelName}}").String(){{end}}{{end}}
			if computedKey != mapKey {
				return true
			}
			{{- range .Attributes}}
			{{- if and (not .Value) (not .WriteOnly) (not .Reference) .Computed}}
			{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
			if mapItem.{{toGoName .TfName}}.IsUnknown() {
				if fv := v.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); fv.Exists() {
					mapItem.{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "Float64"}}{{floatReadExpr "fv" .}}{{else}}fv.{{if eq .Type "Int64"}}Int{{else}}{{.Type}}{{end}}(){{end}})
				} else {{if .DefaultValue}}if mapItem.{{toGoName .TfName}}.Value{{.Type}}() != {{if eq .Type "String"}}"{{end}}{{.DefaultValue}}{{if eq .Type "String"}}"{{end}} {{end}}{
					mapItem.{{toGoName .TfName}} = types.{{.Type}}Null()
				}
			}
			{{- end}}
			{{- end}}
			{{- end}}
			data.{{$list}}[mapKey] = mapItem
			return false
		})
	}
}
{{- else if isNestedListSetMap .}}
{{- if hasUnknownsChildren .Attributes}}
{{- $list := (toGoName .TfName)}}
for i := range data.{{toGoName .TfName}} {
	{{- if and (isNestedListSet .) (eq .MaxList 1)}}
	values := res{{if .ModelName}}.Get("{{if .ResponseDataPath}}{{.ResponseDataPath}}{{else}}{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}{{end}}"){{end}}.Array()
	if len(values) != 1 {
		data.{{$list}} = nil
		break
	}
	r := values[0]
	{{- else}}
	keys := [...]string{ {{$noId := not (hasId .Attributes)}}{{range .Attributes}}{{if not .Computed}}{{if or .Id $noId}}{{if or (eq .Type "Int64") (eq .Type "Bool") (eq .Type "String")}}"{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{end}}{{end}}{{end}}{{end}} }
	keyValues := [...]string{ {{$noId := not (hasId .Attributes)}}{{range .Attributes}}{{if not .Computed}}{{if or .Id $noId}}{{if eq .Type "Int64"}}strconv.FormatInt(data.{{$list}}[i].{{toGoName .TfName}}.ValueInt64(), 10), {{else if eq .Type "Bool"}}strconv.FormatBool(data.{{$list}}[i].{{toGoName .TfName}}.ValueBool()), {{else if eq .Type "String"}}data.{{$list}}[i].{{toGoName .TfName}}.Value{{.Type}}(), {{end}}{{end}}{{end}}{{end}} }
	{{- if hasComputedRefreshValueInKeys .Attributes}}
	emptyKeys := [...]string{ {{range .Attributes}}{{if .ComputedRefreshValue}}"{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{end}}{{end}} }
	{{- end}}

	var r gjson.Result
	res.{{if .ModelName}}Get("{{if .ResponseDataPath}}{{.ResponseDataPath}}{{else}}{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}{{end}}").{{end}}ForEach(
		func(_, v gjson.Result) bool {
			found := false
			for ik := range keys {
				{{- if hasComputedRefreshValueInKeys .Attributes}}
				if v.Get(keys[ik]).String() == keyValues[ik] || slices.Contains(emptyKeys[:], keys[ik]) && keyValues[ik] == "" {
				{{- else}}
				if v.Get(keys[ik]).String() == keyValues[ik] {
				{{- end}}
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
	{{- end}}

	{{- range .Attributes}}
	{{- if and (not .Value) (not .WriteOnly) (not .Reference) .Computed}}
	{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
	if data.{{$list}}[i].{{toGoName .TfName}}.IsUnknown() {
		if value := r.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); value.Exists() && !data.{{$list}}[i].{{toGoName .TfName}}.IsNull() {
			data.{{$list}}[i].{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "Float64"}}{{floatReadExpr "value" .}}{{else}}value.{{if eq .Type "Int64"}}Int{{else}}{{.Type}}{{end}}(){{end}})
		} else {{if .DefaultValue}}if data.{{$list}}[i].{{toGoName .TfName}}.Value{{.Type}}() != {{if eq .Type "String"}}"{{end}}{{.DefaultValue}}{{if eq .Type "String"}}"{{end}} {{end}}{
			data.{{$list}}[i].{{toGoName .TfName}} = types.{{.Type}}Null()
			{{- if eq .ModelName "id"}}
			continue
			{{- end}}
		}
	}
	{{- else if isListSet .}}
	if value := r.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); value.Exists() && !data.{{$list}}[i].{{toGoName .TfName}}.IsNull() {
		data.{{$list}}[i].{{toGoName .TfName}} = helpers.Get{{.ElementType}}{{.Type}}(value.Array())
	} else {
		data.{{$list}}[i].{{toGoName .TfName}} = types.{{.Type}}Null(types.{{.ElementType}}Type)
	}
	{{- else if and (eq .Type "Map") (not (isNestedMap .))}}
	if value := r.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); value.Exists() && !data.{{$list}}[i].{{toGoName .TfName}}.IsNull() {
		data.{{$list}}[i].{{toGoName .TfName}} = helpers.GetStringMap(value.Map())
	} else {
		data.{{$list}}[i].{{toGoName .TfName}} = types.MapNull(types.StringType)
	}
	{{- else if isNestedListSetMap .}}
	{{- $clist := (toGoName .TfName)}}
	for ci := range data.{{$list}}[i].{{toGoName .TfName}} {
		{{- if and (isNestedListSet .) (eq .MaxList 1)}}
		values := r.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}").Array()
		if len(values) != 1 {
			data.{{$list}}[i].{{$clist}} = nil
			break
		}
		cr := values[0]
		{{- else}}
		keys := [...]string{ {{$noId := not (hasId .Attributes)}}{{range .Attributes}}{{if or .Id $noId}}{{if or (eq .Type "Int64") (eq .Type "Bool") (eq .Type "String")}}"{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{end}}{{end}}{{end}} }
		keyValues := [...]string{ {{$noId := not (hasId .Attributes)}}{{range .Attributes}}{{if or .Id $noId}}{{if eq .Type "Int64"}}strconv.FormatInt(data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}}.ValueInt64(), 10), {{else if eq .Type "Bool"}}strconv.FormatBool(data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}}.ValueBool()), {{else if eq .Type "String"}}data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}}.Value{{.Type}}(), {{end}}{{end}}{{end}} }
		emptyKeys := [...]string{ {{range .Attributes}}{{if .ComputedRefreshValue}}"{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}",{{end}}{{end}} }

		var cr gjson.Result
		r.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}").ForEach(
			func(_, v gjson.Result) bool {
				found := false
				for ik := range keys {
					if v.Get(keys[ik]).String() == keyValues[ik] || slices.Contains(emptyKeys[:], keys[ik]) &&  keyValues[ik] == "" {
						found = true
						continue
					}
					found = false
					break
				}
				if found {
					cr = v
					return false
				}
				return true
			},
		)
		{{- end}}

		{{- range .Attributes}}
		{{- if and (not .Value) (not .WriteOnly) (not .Reference)}}
		{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
		if value := cr.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); value.Exists() && !data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}}.IsNull() {
			data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "Float64"}}{{floatReadExpr "value" .}}{{else}}value.{{if eq .Type "Int64"}}Int{{else}}{{.Type}}{{end}}(){{end}})
		} else {{if .DefaultValue}}if data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}}.Value{{.Type}}() != {{if eq .Type "String"}}"{{end}}{{.DefaultValue}}{{if eq .Type "String"}}"{{end}} {{end}}{
			data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}} = types.{{.Type}}Null()
		}
		{{- else if isListSet .}}
		if value := cr.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); value.Exists() && !data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}}.IsNull() {
			data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}} = helpers.Get{{.ElementType}}{{.Type}}(value.Array())
		} else {
			data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}} = types.{{.Type}}Null(types.{{.ElementType}}Type)
		}
		{{- else if and (eq .Type "Map") (not (isNestedMap .))}}
		if value := cr.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); value.Exists() && !data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}}.IsNull() {
			data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}} = helpers.GetStringMap(value.Map())
		} else {
			data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}} = types.MapNull(types.StringType)
		}
		{{- else if isNestedListSetMap .}}
		{{- $cclist := (toGoName .TfName)}}
		for cci := range data.{{$list}}[i].{{$clist}}[ci].{{toGoName .TfName}} {
			{{- if and (isNestedListSet .) (eq .MaxList 1)}}
			values := cr.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}").Array()
			if len(values) != 1 {
				data.{{$list}}[i].{{$clist}}[ci].{{$cclist}} = nil
				break
			}
			ccr := values[0]
			{{- else}}
			keys := [...]string{ {{$noId := not (hasId .Attributes)}}{{range .Attributes}}{{if or .Id $noId}}{{if or (eq .Type "Int64") (eq .Type "Bool") (eq .Type "String")}}"{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{end}}{{end}}{{end}} }
			keyValues := [...]string{ {{$noId := not (hasId .Attributes)}}{{range .Attributes}}{{if or .Id $noId}}{{if eq .Type "Int64"}}strconv.FormatInt(data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}}.ValueInt64(), 10), {{else if eq .Type "Bool"}}strconv.FormatBool(data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}}.ValueBool()), {{else if eq .Type "String"}}data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}}.Value{{.Type}}(), {{end}}{{end}}{{end}} }
			{{- if hasComputedRefreshValueInKeys .Attributes}}
			emptyKeys := [...]string{ {{range .Attributes}}{{if .ComputedRefreshValue}}"{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}", {{end}}{{end}} }
			{{- end}}

			var ccr gjson.Result
			cr.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}").ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						{{- if hasComputedRefreshValueInKeys .Attributes}}
						if v.Get(keys[ik]).String() == keyValues[ik] || slices.Contains(emptyKeys[:], keys[ik]) && keyValues[ik] == "" {
						{{- else}}
						if v.Get(keys[ik]).String() == keyValues[ik] {
						{{- end}}
							found = true
							continue
						}
						found = false
						break
					}
					if found {
						ccr = v
						return false
					}
					return true
				},
			)
			{{- end}}

			{{- range .Attributes}}
			{{- if and (not .Value) (not .WriteOnly) (not .Reference)}}
			{{- if or (eq .Type "String") (eq .Type "Int64") (eq .Type "Float64") (eq .Type "Bool")}}
			if value := ccr.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); value.Exists() && !data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}}.IsNull() {
				data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}} = types.{{.Type}}Value({{if eq .Type "Float64"}}{{floatReadExpr "value" .}}{{else}}value.{{if eq .Type "Int64"}}Int{{else}}{{.Type}}{{end}}(){{end}})
			} else {{if .DefaultValue}}if data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}}.Value{{.Type}}() != {{if eq .Type "String"}}"{{end}}{{.DefaultValue}}{{if eq .Type "String"}}"{{end}} {{end}}{
				data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}} = types.{{.Type}}Null()
			}
			{{- else if isListSet .}}
			if value := ccr.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); value.Exists() && !data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}}.IsNull() {
				data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}} = helpers.Get{{.ElementType}}{{.Type}}(value.Array())
			} else {
				data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}} = types.{{.Type}}Null(types.{{.ElementType}}Type)
			}
			{{- else if and (eq .Type "Map") (not (isNestedMap .))}}
			if value := ccr.Get("{{if .DataPath}}{{.DataPath}}.{{end}}{{.ModelName}}"); value.Exists() && !data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}}.IsNull() {
				data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}} = helpers.GetStringMap(value.Map())
			} else {
				data.{{$list}}[i].{{$clist}}[ci].{{$cclist}}[cci].{{toGoName .TfName}} = types.MapNull(types.StringType)
			}
			{{- end}}
			{{- end}}
			{{- end}}
		}

		{{- end}}
		{{- end}}
		{{- end}}
	}
	{{- end}}
	{{- end}}
	{{- end}}
}
{{- end}}
{{- end}}
{{- end}}
{{- end}}
}
// End of section. //template:end fromBodyUnknowns
{{- end}}

// Section below is generated&owned by "gen/generator.go". //template:begin isNull
func (data *{{camelCase .Name}}) isNull(ctx context.Context, res gjson.Result) bool {
	{{- range .Attributes}}
	{{- if and (not .Value) (not .Id) (not .Reference) (not .QueryParam) (not .GetQueryParam) (not .QueryParamNoBody) }}
	{{- if isNestedListSetMap .}}
	if len(data.{{toGoName .TfName}}) > 0 {
		return false
	}
	{{- else}}
	if !data.{{toGoName .TfName}}.IsNull() {
		return false
	}
	{{- end}}
	{{- end}}
	{{- end}}
	return true
}
// End of section. //template:end isNull
