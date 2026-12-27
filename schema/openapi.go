// Copyright 2026 RelyChan Pte. Ltd
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package schema

import (
	"strings"

	"github.com/invopop/jsonschema"
	"github.com/relychan/openapitools/oaschema"
	"github.com/relychan/openapitools/openapiclient"
	"github.com/relychan/relixy/schema/baseschema"
)

// OpenAPIClient represents the wrapper of an OpenAPI client.
type OpenAPIClient struct {
	*openapiclient.ProxyClient

	ResourceMetadata baseschema.RelyResourceMetadata
}

// RelyOpenAPIResource represents an OpenAPI resource.
type RelyOpenAPIResource struct {
	baseschema.BaseResourceModel `yaml:",inline"`

	// Definition of the OpenAPI documentation.
	Definition oaschema.OpenAPIResourceDefinition `json:"definition" yaml:"definition"`
}

var _ baseschema.RelyResource = (*RelyOpenAPIResource)(nil)

// GetMetadata returns the metadata of the current resource.
func (ror RelyOpenAPIResource) GetMetadata() baseschema.RelyResourceMetadata {
	return ror.Metadata
}

// NormalizeBasePath returns the base path with a leading slash and without trailing slashes.
// The result is empty if the resource is served at the root path.
func NormalizeBasePath(settings *oaschema.OpenAPIResourceSettings) string {
	if settings == nil {
		return ""
	}

	basePath := strings.TrimRight(settings.BasePath, "/")
	if basePath == "" || basePath[0] == '/' {
		return basePath
	}

	return "/" + basePath
}

// JSONSchemaExtend modifies the JSON schema afterwards.
func (RelyOpenAPIResource) JSONSchemaExtend(schema *jsonschema.Schema) {
	defSchema, _ := schema.Properties.Get("definition")
	defSchema.Description = "Definition of the OpenAPI documentation"
	schema.Properties.Set("definition", defSchema)

	schema.Properties.
		Set("kind", &jsonschema.Schema{
			Description: "Kind of the resource which is always OpenAPI.",
			Type:        "string",
			Const:       baseschema.OpenAPIKind,
		})
}
