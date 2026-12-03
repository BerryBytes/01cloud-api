//go:build e2e

package e2e

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// C1: GET /healthz -> 200 "OK".
func TestC01_Healthz(t *testing.T) {
	r := call(t, http.MethodGet, "/healthz", nil)
	require.Equal(t, http.StatusOK, r.Status)
	assert.Equal(t, "OK", trimBody(r.Body))
}

// C2: GET / -> 200, JSON string "Welcome To This 01Cloud API".
func TestC02_Root(t *testing.T) {
	r := call(t, http.MethodGet, "/", nil)
	require.Equal(t, http.StatusOK, r.Status)
	assert.Contains(t, r.Header.Get("Content-Type"), "application/json")
	var s string
	require.NoErrorf(t, json.Unmarshal(r.Body, &s), "body: %s", r.Body)
	assert.Equal(t, "Welcome To This 01Cloud API", s)
}

// C12: GET /docs/swagger.yaml -> 200, body contains "swagger:".
func TestC12_Docs(t *testing.T) {
	r := call(t, http.MethodGet, "/docs/swagger.yaml", nil)
	require.Equal(t, http.StatusOK, r.Status)
	assert.Contains(t, string(r.Body), "swagger:")
}

// C13: GET /metrics -> 200, Prometheus text containing go_goroutines.
func TestC13_Metrics(t *testing.T) {
	r := call(t, http.MethodGet, "/metrics", nil)
	require.Equal(t, http.StatusOK, r.Status)
	assert.Contains(t, string(r.Body), "go_goroutines")
}
