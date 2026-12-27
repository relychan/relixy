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
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const testAuthDefinition = `version: v1
kind: RelyAuth
definition:
  modes:
    - mode: apiKey
      tokenLocation: {in: header, name: x-key}
      value: {value: secret}
      sessionVariables: {}
`

func openAPIDefinition(name string, basePath string) string {
	return fmt.Sprintf(`version: v1
kind: OpenAPI
metadata:
  name: %s
definition:
  settings:
    basePath: %q
  spec:
    openapi: 3.1.0
    info: {title: test, version: "1"}
    servers: [{url: "http://127.0.0.1:1"}]
    paths: {}
`, name, basePath)
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()

	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}

// loadTestMetadata writes the server config to the directory and loads metadata from it.
func loadTestMetadata(t *testing.T, dir string, serverConfig string) (*RelyMetadata, error) {
	t.Helper()

	writeFile(t, filepath.Join(dir, "config.yaml"), serverConfig)
	t.Setenv(ConfigPathEnvName, filepath.Join(dir, "config.yaml"))

	conf, _, err := LoadServerConfig(context.Background(), "test")
	if err != nil {
		return nil, err
	}

	return LoadMetadata(context.Background(), conf.Definition)
}

func resourceNames(metadata *RelyMetadata) []string {
	names := []string{}

	for _, resource := range metadata.GetOpenAPIResources() {
		names = append(names, resource.Metadata.Name)
	}

	return names
}

func TestLoadMetadata_absolutePaths(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.yaml"), openAPIDefinition("a", "/a"))
	writeFile(t, filepath.Join(dir, "b.yaml"), openAPIDefinition("b", "/b"))

	authPath := filepath.Join(t.TempDir(), "auth.yaml")
	writeFile(t, authPath, testAuthDefinition)

	t.Run("include", func(t *testing.T) {
		metadata, err := loadTestMetadata(t, dir, fmt.Sprintf(
			"definition:\n  include: [%q, a.yaml]\n", authPath,
		))
		require.NoError(t, err)
		require.NotNil(t, metadata.GetAuthResource())
		require.Equal(t, []string{"a"}, resourceNames(metadata))
	})

	t.Run("exclude", func(t *testing.T) {
		metadata, err := loadTestMetadata(t, dir, fmt.Sprintf(
			"definition:\n  include: [a.yaml, b.yaml]\n  exclude: [%q]\n",
			filepath.Join(dir, "b.yaml"),
		))
		require.NoError(t, err)
		require.Equal(t, []string{"a"}, resourceNames(metadata))
	})

	t.Run("exclude with a relative config path", func(t *testing.T) {
		t.Chdir(dir)

		metadata, err := loadTestMetadata(t, ".", fmt.Sprintf(
			"definition:\n  include: [a.yaml, b.yaml]\n  exclude: [%q]\n",
			filepath.Join(dir, "b.yaml"),
		))
		require.NoError(t, err)
		require.Equal(t, []string{"a"}, resourceNames(metadata))
	})
}

func TestLoadServerConfig_rejectsDefinitionURLs(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.yaml"), openAPIDefinition("a", "/a"))

	for name, body := range map[string]string{
		"include": "definition:\n  include: ['https://example.com/auth.yaml', a.yaml]\n",
		"exclude": "definition:\n  include: [a.yaml]\n  exclude: ['https://example.com/b.yaml']\n",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := loadTestMetadata(t, dir, body)
			require.ErrorIs(t, err, ErrDefinitionURLUnsupported)
		})
	}
}

func TestLoadMetadata_overlappingIncludes(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "auth.yaml"), testAuthDefinition)
	writeFile(t, filepath.Join(dir, "api.yaml"), openAPIDefinition("api", "/api"))

	metadata, err := loadTestMetadata(t, dir, fmt.Sprintf(
		"definition:\n  include: [auth.yaml, 'a*.yaml', %q]\n",
		filepath.Join(dir, "api.yaml"),
	))
	require.NoError(t, err)
	require.NotNil(t, metadata.GetAuthResource())
	require.Equal(t, []string{"api"}, resourceNames(metadata))
}

func TestLoadMetadata_duplicatedBasePaths(t *testing.T) {
	testCases := []struct {
		Name     string
		First    string
		Second   string
		Conflict bool
	}{
		{Name: "same", First: "/api", Second: "/api", Conflict: true},
		{Name: "trailing slash", First: "/api", Second: "/api/", Conflict: true},
		{Name: "no leading slash", First: "/api", Second: "api", Conflict: true},
		{Name: "root", First: "", Second: "/", Conflict: true},
		{Name: "nested", First: "/api", Second: "/api/v2"},
		{Name: "root and prefix", First: "", Second: "/api"},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "a.yaml"), openAPIDefinition("a", tc.First))
			writeFile(t, filepath.Join(dir, "b.yaml"), openAPIDefinition("b", tc.Second))

			_, err := loadTestMetadata(t, dir, "definition:\n  include: [a.yaml, b.yaml]\n")
			if tc.Conflict {
				require.ErrorIs(t, err, ErrDuplicatedBasePath)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestLoadMetadata_includeWithoutMatch(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.yaml"), openAPIDefinition("a", "/a"))
	writeFile(t, filepath.Join(dir, "auth.txt"), testAuthDefinition)

	for _, include := range []string{"auht.yaml", "auth/*.yaml", "auth.txt"} {
		t.Run(include, func(t *testing.T) {
			_, err := loadTestMetadata(t, dir, fmt.Sprintf(
				"definition:\n  include: [%q, a.yaml]\n", include,
			))
			require.ErrorIs(t, err, ErrDefinitionIncludeNotFound)
			require.ErrorContains(t, err, include)
		})
	}

	t.Run("matched files are excluded", func(t *testing.T) {
		writeFile(t, filepath.Join(dir, "b.yaml"), openAPIDefinition("b", "/b"))

		metadata, err := loadTestMetadata(
			t,
			dir,
			"definition:\n  include: [a.yaml, 'b*.yaml']\n  exclude: [b.yaml]\n",
		)
		require.NoError(t, err)
		require.Equal(t, []string{"a"}, resourceNames(metadata))
	})
}

func TestLoadMetadata_authWithoutModes(t *testing.T) {
	for name, definition := range map[string]string{
		"empty":   "{modes: []}",
		"missing": "{settings: {}}",
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "a.yaml"), openAPIDefinition("a", "/a"))
			writeFile(
				t,
				filepath.Join(dir, "auth.yaml"),
				"version: v1\nkind: RelyAuth\ndefinition: "+definition+"\n",
			)

			_, err := loadTestMetadata(t, dir, "definition:\n  include: [auth.yaml, a.yaml]\n")
			require.ErrorIs(t, err, ErrAuthModesRequired)
		})
	}
}
