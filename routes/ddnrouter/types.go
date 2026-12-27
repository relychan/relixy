package ddnrouter

import (
	"errors"
	"strings"

	"github.com/relychan/relixy/schema"
)

// State holds common states of the handler.
type State struct {
	ProxyClients []*schema.OpenAPIClient
}

// FindProxyClient finds the proxy client with the longest base path that contains the request path.
func (s *State) FindProxyClient(requestPath string) *schema.OpenAPIClient {
	var result *schema.OpenAPIClient

	longest := -1

	for _, pc := range s.ProxyClients {
		basePath := schema.NormalizeBasePath(pc.Settings())
		if len(basePath) <= longest {
			continue
		}

		// Match whole path segments, so that /api does not match /apikeys.
		if basePath == "" || requestPath == basePath ||
			strings.HasPrefix(requestPath, basePath+"/") {
			result = pc
			longest = len(basePath)
		}
	}

	return result
}

// Close stops internal processes of the state.
func (s *State) Close() error {
	var errs []error

	for _, pc := range s.ProxyClients {
		err := pc.Close()
		if err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}
