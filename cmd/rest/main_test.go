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

package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/relychan/relixy/config"
	"github.com/stretchr/testify/require"
)

const testDefinition = `version: v1
kind: OpenAPI
metadata:
  name: test
definition:
  spec:
    openapi: 3.1.0
    info: {title: test, version: "1"}
    servers: [{url: "http://127.0.0.1:1"}]
    paths: {}
`

func TestStartServer_gracefulShutdownOnSIGTERM(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	port := listener.Addr().(*net.TCPAddr).Port
	require.NoError(t, listener.Close())

	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yaml")
	configBody := fmt.Sprintf(
		"server:\n  port: %d\ndefinition:\n  include: [openapi.yaml]\n",
		port,
	)

	require.NoError(t, os.WriteFile(configPath, []byte(configBody), 0o600))
	require.NoError(
		t,
		os.WriteFile(filepath.Join(dir, "openapi.yaml"), []byte(testDefinition), 0o600),
	)
	t.Setenv(config.ConfigPathEnvName, configPath)

	result := make(chan error, 1)

	go func() { result <- startServer() }()

	client := &http.Client{Timeout: time.Second}

	require.Eventually(t, func() bool {
		resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/healthz", port))
		if err != nil {
			return false
		}

		_ = resp.Body.Close()

		return resp.StatusCode == http.StatusOK
	}, 10*time.Second, 20*time.Millisecond)

	// Without a handler, the signal kills the test process.
	require.NoError(t, syscall.Kill(os.Getpid(), syscall.SIGTERM))

	select {
	case err := <-result:
		require.NoError(t, err)
	case <-time.After(10 * time.Second):
		t.Fatal("the server did not shut down after SIGTERM")
	}
}
