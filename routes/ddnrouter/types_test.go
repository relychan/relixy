package ddnrouter

import (
	"context"
	"fmt"
	"testing"

	"github.com/pb33f/go-yaml"
	"github.com/relychan/openapitools/oaschema"
	"github.com/relychan/openapitools/openapiclient"
	"github.com/relychan/relixy/schema"
	"github.com/relychan/relixy/schema/baseschema"
	"github.com/stretchr/testify/require"
)

func newTestState(t *testing.T, basePaths ...string) *State {
	t.Helper()

	state := &State{}

	for _, basePath := range basePaths {
		var definition oaschema.OpenAPIResourceDefinition

		require.NoError(t, yaml.Unmarshal(fmt.Appendf(nil, `settings: {basePath: %q}
spec:
  openapi: 3.1.0
  info: {title: test, version: "1"}
  servers: [{url: "http://127.0.0.1:1"}]
  paths: {}
`, basePath), &definition))

		client, err := openapiclient.NewProxyClient(context.Background(), &definition)
		require.NoError(t, err)

		state.ProxyClients = append(state.ProxyClients, &schema.OpenAPIClient{
			ProxyClient:      client,
			ResourceMetadata: baseschema.RelyResourceMetadata{Name: basePath},
		})
	}

	t.Cleanup(func() { require.NoError(t, state.Close()) })

	return state
}

func TestState_FindProxyClient(t *testing.T) {
	testCases := []struct {
		Path     string
		Expected string
	}{
		{Path: "/api", Expected: "/api"},
		{Path: "/api/x", Expected: "/api"},
		{Path: "/api/v2", Expected: "/api/v2/"},
		{Path: "/api/v2/x", Expected: "/api/v2/"},
		{Path: "/api/v20", Expected: "/api"},
		{Path: "/apikeys", Expected: "/"},
		{Path: "/other/x", Expected: "other"},
	}

	for _, basePaths := range [][]string{
		{"/", "/api", "/api/v2/", "other"},
		{"other", "/api/v2/", "/api", "/"},
	} {
		state := newTestState(t, basePaths...)

		for _, tc := range testCases {
			t.Run(fmt.Sprintf("%v %s", basePaths, tc.Path), func(t *testing.T) {
				client := state.FindProxyClient(tc.Path)
				require.NotNil(t, client)
				require.Equal(t, tc.Expected, client.ResourceMetadata.Name)
			})
		}
	}

	require.Nil(t, newTestState(t, "/api").FindProxyClient("/apikeys"))
}
