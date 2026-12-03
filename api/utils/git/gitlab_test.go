package git

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"01cloud-api/api/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gitlab "gitlab.com/gitlab-org/api/client-go"
)

// A hook ID above MaxInt32 proves IDs travel as int64 end to end.
const bigHookID int64 = 5_000_000_001

type gitlabCall struct{ method, path, auth string }

func newFakeGitlab(t *testing.T) (*GitLab, *[]gitlabCall) {
	t.Helper()
	var mu sync.Mutex
	calls := &[]gitlabCall{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		*calls = append(*calls, gitlabCall{r.Method, r.URL.EscapedPath(), r.Header.Get("Authorization")})
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v4/user":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 1, "username": "e2e"})
		case r.Method == http.MethodPost && r.URL.Path == "/api/v4/projects/123/hooks":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": bigHookID, "url": "x"})
		case r.Method == http.MethodPut && r.URL.Path == "/api/v4/projects/123/hooks/5000000001":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": bigHookID, "url": "x"})
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v4/projects/123/hooks/5000000001":
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"404 Not Found"}`))
		}
	}))
	t.Cleanup(srv.Close)

	client, err := newGitlabOAuthClient("oauth-token-123", gitlab.WithBaseURL(srv.URL))
	require.NoError(t, err)
	return &GitLab{gitUser: client}, calls
}

func gitlabEnv() models.Environment {
	env := models.Environment{GitRepository: &models.GitRepo{ID: "123"}}
	env.ID = 9
	return env
}

func TestNewGitlabOAuthClientSendsBearerToken(t *testing.T) {
	g, calls := newFakeGitlab(t)
	_, _, err := g.gitUser.Users.CurrentUser()
	require.NoError(t, err)
	require.Len(t, *calls, 1)
	assert.Equal(t, "Bearer oauth-token-123", (*calls)[0].auth)
}

func TestGitlabWebhookInt64IDs(t *testing.T) {
	g, calls := newFakeGitlab(t)
	env := gitlabEnv()
	cfg := models.CiConfig{Events: "push,release"}

	hook, _, err := g.CreateWebhook(1, env, cfg)
	require.NoError(t, err)
	assert.Equal(t, "5000000001", hook.ID)

	hook, _, err = g.UpdateWebhook(1, env, cfg, hook.ID)
	require.NoError(t, err)
	assert.Equal(t, "5000000001", hook.ID)

	require.NoError(t, g.DeleteWebhook(&env, "5000000001"))

	var paths []string
	for _, c := range *calls {
		paths = append(paths, c.method+" "+c.path)
		assert.Equal(t, "Bearer oauth-token-123", c.auth)
	}
	assert.Equal(t, []string{
		"POST /api/v4/projects/123/hooks",
		"PUT /api/v4/projects/123/hooks/5000000001",
		"DELETE /api/v4/projects/123/hooks/5000000001",
	}, paths)
}

func TestGitlabNonNumericHookIDIsRejected(t *testing.T) {
	g, calls := newFakeGitlab(t)
	env := gitlabEnv()

	_, _, err := g.UpdateWebhook(1, env, models.CiConfig{Events: "push"}, "not-a-number")
	assert.Error(t, err)
	assert.Error(t, g.DeleteWebhook(&env, "12abc"))
	assert.Empty(t, *calls, "no request may be sent for an invalid hook ID")
}

func TestGitlabHookPayloadRepoID(t *testing.T) {
	payload := map[string]any{
		"project_id":   int64(5_000_000_001),
		"ref":          "refs/heads/main",
		"checkout_sha": "abc123",
	}

	tag, branch, err := GitlabHookPayload(payload, models.GitRepo{ID: "5000000001"})
	require.NoError(t, err)
	assert.Equal(t, "abc123", tag)
	assert.Equal(t, "main", branch)

	_, _, err = GitlabHookPayload(payload, models.GitRepo{ID: "42"})
	assert.EqualError(t, err, "invalid payload")

	_, _, err = GitlabHookPayload(payload, models.GitRepo{ID: "repo-x"})
	assert.Error(t, err)
}
