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

package config

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/relychan/goutils"
	"github.com/relychan/relixy/schema"
	"github.com/relychan/relixy/schema/baseschema"
)

var (
	ErrDefinitionIncludeRequired    = errors.New("require at least 1 included definition")
	ErrAllowOnlyOneRelyAuthResource = errors.New("allow only one RelyAuth resource")
	ErrDefinitionURLUnsupported     = errors.New("definition paths must be local files, got a URL")
	ErrDefinitionIncludeNotFound    = errors.New("included definition matches no JSON or YAML file")
	ErrAuthModesRequired            = errors.New("RelyAuth resource requires at least 1 auth mode")
	ErrDuplicatedBasePath           = errors.New("OpenAPI resources must have unique base paths")
)

// RelyMetadata represents the evaluated rely metadata object.
type RelyMetadata struct {
	openapiResources []*schema.RelyOpenAPIResource
	authResource     *baseschema.RelyAuthResource
}

// LoadMetadata loads metadata resources from definition configurations.
func LoadMetadata(
	ctx context.Context,
	definition RelyDefinitionFileConfig,
) (*RelyMetadata, error) {
	result := &RelyMetadata{}

	includes, err := findDefinitionFiles(definition)
	if err != nil {
		return nil, err
	}

	for _, include := range includes {
		resources, err := goutils.ReadMultiFromJSONOrYAMLFile[schema.RelyResource](
			ctx,
			include,
		)
		if err != nil {
			return nil, err
		}

		for _, resource := range resources {
			switch rs := resource.RelyResource.(type) {
			case *baseschema.RelyAuthResource:
				if result.authResource != nil {
					return nil, ErrAllowOnlyOneRelyAuthResource
				}

				if len(rs.Definition.Modes) == 0 {
					return nil, fmt.Errorf("%w: %s", ErrAuthModesRequired, include)
				}

				result.authResource = rs
			case *schema.RelyOpenAPIResource:
				result.openapiResources = append(result.openapiResources, rs)
			default:
			}
		}
	}

	err = validateBasePaths(result.openapiResources)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// findDefinitionFiles returns unique definition files that match the include patterns and are not excluded.
func findDefinitionFiles(definition RelyDefinitionFileConfig) ([]string, error) {
	results := []string{}
	// Include patterns may overlap. Each file must be loaded once.
	included := map[string]bool{}

	for _, include := range definition.Include {
		matches, err := filepath.Glob(include)
		if err != nil {
			return nil, err
		}

		// Fail instead of skipping, a missing auth definition would disable authentication.
		// Files that are matched and then excluded are intentional.
		if !slices.ContainsFunc(matches, isExtensionSupported) {
			return nil, fmt.Errorf("%w: %s", ErrDefinitionIncludeNotFound, include)
		}

		for _, match := range matches {
			if included[match] || !isExtensionSupported(match) {
				continue
			}

			excluded, err := matchAnyPattern(definition.Exclude, match)
			if err != nil {
				return nil, err
			}

			if excluded {
				continue
			}

			included[match] = true
			results = append(results, match)
		}
	}

	if len(results) == 0 {
		return nil, ErrDefinitionIncludeRequired
	}

	return results, nil
}

func matchAnyPattern(patterns []string, name string) (bool, error) {
	for _, pattern := range patterns {
		matched, err := filepath.Match(pattern, name)
		if err != nil || matched {
			return matched, err
		}
	}

	return false, nil
}

// validateBasePaths checks that every resource has its own base path. Otherwise a resource would hide another.
func validateBasePaths(resources []*schema.RelyOpenAPIResource) error {
	names := make(map[string]string, len(resources))

	for _, resource := range resources {
		basePath := schema.NormalizeBasePath(resource.Definition.Settings)

		name, exists := names[basePath]
		if exists {
			return fmt.Errorf(
				"%w: %q is used by %q and %q",
				ErrDuplicatedBasePath,
				basePath+"/",
				name,
				resource.Metadata.Name,
			)
		}

		names[basePath] = resource.Metadata.Name
	}

	return nil
}

// GetOpenAPIResources returns OpenAPI resources.
func (rm *RelyMetadata) GetOpenAPIResources() []*schema.RelyOpenAPIResource {
	return rm.openapiResources
}

// GetAuthResource returns the RelyAuth resource.
func (rm *RelyMetadata) GetAuthResource() *baseschema.RelyAuthResource {
	return rm.authResource
}

func isExtensionSupported(name string) bool {
	return strings.HasSuffix(name, ".json") ||
		strings.HasSuffix(name, ".yaml") ||
		strings.HasSuffix(name, ".yml")
}
