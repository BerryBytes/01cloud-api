package prometheus

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"01cloud-api/api/models"

	"github.com/stretchr/testify/assert"
)

const pvcQueryResponse = `{
  "status": "success",
  "warnings": ["a warning that must not break parsing"],
  "data": {
    "resultType": "vector",
    "result": [
      {"metric": {"persistentvolumeclaim": "data-db-0"}, "value": [1700000000, "1048576"]},
      {"metric": {"persistentvolumeclaim": "uploads"},   "value": [1700000000, "5242880"]}
    ]
  }
}`

func TestGetAvailableSizeInPVC(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/query" {
			http.NotFound(w, r)
			return
		}
		hits.Add(1)
		_ = r.ParseForm()
		assert.True(t, strings.Contains(r.Form.Get("query"), `namespace="ns-1"`), r.Form.Get("query"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(pvcQueryResponse))
	}))
	defer srv.Close()

	got := GetAvailableSizeInPVC(&models.Cluster{PrometheusServerUrl: srv.URL}, "ns-1")

	assert.Equal(t, int32(1), hits.Load())
	assert.Equal(t, map[string]float64{"data-db-0": 1, "uploads": 5}, got)
}

func TestGetAvailableSizeInPVCServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"status":"error","errorType":"bad_data","error":"parse error"}`))
	}))
	defer srv.Close()

	got := GetAvailableSizeInPVC(&models.Cluster{PrometheusServerUrl: srv.URL}, "ns-1")
	assert.Empty(t, got)
}
