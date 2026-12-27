// Package restrouter implements REST API gateway routers.
package restrouter

import (
	"context"
	"fmt"

	"github.com/go-chi/chi/v5"
	"github.com/hasura/gotel"
	"github.com/relychan/gohttpc"
	"github.com/relychan/gohttps"
	"github.com/relychan/goutils"
	"github.com/relychan/openapitools/openapiclient"
	"github.com/relychan/relixy/config"
)

// SetupRouter set up the router and states for rest handlers.
func SetupRouter(
	ctx context.Context,
	conf *config.RelyServerConfig,
	ts *gotel.OTelExporters,
) (*chi.Mux, func(), error) {
	metadata, err := config.LoadMetadata(ctx, conf.Definition)
	if err != nil {
		return nil, nil, err
	}

	httpMetrics, err := gohttpc.NewHTTPClientMetrics(ts.Meter, false)
	if err != nil {
		return nil, nil, err
	}

	gohttpc.SetHTTPClientMetrics(httpMetrics)

	middlewares, authManager, err := config.SetupMiddlewares(ctx, metadata, ts)
	if err != nil {
		return nil, nil, err
	}

	oasResources := metadata.GetOpenAPIResources()

	shutdownFuncs := []func() error{}
	if authManager != nil {
		shutdownFuncs = append(shutdownFuncs, authManager.Close)
	}

	shutdown := func() {
		for _, fn := range shutdownFuncs {
			goutils.CatchWarnErrorFunc(fn)
		}
	}

	router, err := gohttps.NewRouter(conf.Server, ts.Logger)
	if err != nil {
		shutdown()

		return nil, nil, fmt.Errorf("failed to create router: %w", err)
	}

	for _, resource := range oasResources {
		proxyClient, err := openapiclient.NewProxyClient(ctx, &resource.Definition)
		if err != nil {
			shutdown()

			return nil, nil, fmt.Errorf(
				"failed to create proxy client %s: %w",
				resource.Metadata.Name,
				err,
			)
		}

		var basePath string

		if resource.Definition.Settings != nil && resource.Definition.Settings.BasePath != "" {
			basePath = resource.Definition.Settings.BasePath
		}

		if basePath == "" || basePath[len(basePath)-1] != '/' {
			basePath += "/*"
		} else {
			basePath += "*"
		}

		shutdownFuncs = append(shutdownFuncs, proxyClient.Close)
		router.Handle(
			basePath,
			middlewares.Handler(proxyClient),
		)
	}

	return router, shutdown, nil
}
