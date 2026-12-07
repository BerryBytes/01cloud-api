//go:build e2e

package e2e

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Queues the API subscribes to at boot (api/server.go, names from api/utils/constants).
var subscribedQueues = []string{
	"build-workflow-status",       // constants.BuildWorkflowSuccess
	"create-cluster-status",       // constants.CreateClusterStatus
	"created-template-storage",    // constants.CreatedTemplateStorage
	"post-create-environment",     // constants.PostCreateEnvironment
	"external-secret-status",      // constants.ExternalSecretStatus
	"external-secret-sync-status", // constants.ExternalSecretSyncStatus
	"error-queue",                 // constants.ErrorQueue
}

type rabbitQueue struct {
	Name      string `json:"name"`
	Consumers int    `json:"consumers"`
}

func rabbitQueues(t *testing.T) []rabbitQueue {
	t.Helper()
	mgmt := envOr("E2E_RABBIT_MGMT_URL", "http://127.0.0.1:25672")
	req, err := http.NewRequest(http.MethodGet, mgmt+"/api/queues", nil)
	require.NoError(t, err)
	req.SetBasicAuth(envOr("E2E_RABBIT_USER", "e2e"), envOr("E2E_RABBIT_PASS", "e2e"))
	resp, err := httpClient.Do(req)
	require.NoError(t, err, "RabbitMQ management API")
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var qs []rabbitQueue
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&qs))
	return qs
}

// C14: the API subscribed to every event queue without errors.
func TestC14_BrokerSubscriptions(t *testing.T) {
	t.Run("broker lists every queue with a consumer", func(t *testing.T) {
		// Management stats are refreshed every few seconds, so poll briefly.
		var lastMissing []string
		deadline := time.Now().Add(30 * time.Second)
		for {
			var withConsumer []string
			for _, q := range rabbitQueues(t) {
				if q.Consumers > 0 {
					withConsumer = append(withConsumer, q.Name)
				}
			}
			lastMissing = missing(withConsumer, subscribedQueues...)
			if len(lastMissing) == 0 || time.Now().After(deadline) {
				break
			}
			time.Sleep(time.Second)
		}
		assert.Empty(t, lastMissing, "queues without a consumer")
	})

	t.Run("api log has no subscription errors", func(t *testing.T) {
		path := os.Getenv("E2E_API_LOG")
		if path == "" {
			t.Skip("E2E_API_LOG not set (only available via e2e/run.sh)")
		}
		b, err := os.ReadFile(path)
		require.NoError(t, err)
		var bad []string
		for _, line := range strings.Split(string(b), "\n") {
			if strings.Contains(line, "Error subscribing to queue") ||
				strings.Contains(line, "Failed to re-subscribe to queue") {
				bad = append(bad, line)
			}
		}
		assert.Empty(t, bad, "subscription errors in %s", path)
	})
}
