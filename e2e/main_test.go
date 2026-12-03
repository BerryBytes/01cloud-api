//go:build e2e

// Package e2e is the black-box end-to-end suite for 01cloud-api. It talks to a running
// binary over HTTP and to the backing services started by e2e/docker-compose.yml.
// Run it with e2e/run.sh (or `make e2e`); see specs/001-go-upgrade-e2e/contracts/e2e-api.md.
package e2e

import (
	"bytes"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	// Registers the "postgres" database/sql driver (lib/pq) through a module that is
	// already a direct dependency, so the e2e package adds nothing to go.mod.
	_ "github.com/jinzhu/gorm/dialects/postgres"
)

// Seeded by api/seed/seeder.go. Valid only inside the throwaway e2e database.
const (
	adminEmail    = "admin@admin.com"
	adminPassword = "01cl0ud@2o2o"
)

var (
	baseURL    = envOr("E2E_BASE_URL", "http://127.0.0.1:8081")
	httpClient = &http.Client{Timeout: 15 * time.Second}

	dbOnce sync.Once
	db     *sql.DB
	dbErr  error
)

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func TestMain(m *testing.M) {
	resp, err := httpClient.Get(baseURL + "/healthz")
	if err != nil || resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "e2e: API not healthy at %s (err=%v). Run the suite via e2e/run.sh.\n", baseURL, err)
		os.Exit(2)
	}
	_ = resp.Body.Close()
	code := m.Run()
	if db != nil {
		_ = db.Close()
	}
	os.Exit(code)
}

// apiResponse is the raw outcome of one HTTP call.
type apiResponse struct {
	Status int
	Body   []byte
	Header http.Header
}

// envelope is the default (X-API-VERSION unset or "v2") response wrapper.
type envelope struct {
	Success int             `json:"success"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
	Count   *int            `json:"count"`
}

func (r apiResponse) envelope(t *testing.T) envelope {
	t.Helper()
	var e envelope
	require.NoErrorf(t, json.Unmarshal(r.Body, &e), "body is not a JSON envelope: %s", r.Body)
	return e
}

// data decodes the envelope's "data" field into out.
func (r apiResponse) data(t *testing.T, out interface{}) {
	t.Helper()
	e := r.envelope(t)
	require.NotEmptyf(t, e.Data, "response has no data: %s", r.Body)
	require.NoErrorf(t, json.Unmarshal(e.Data, out), "cannot decode data: %s", e.Data)
}

type reqOpt func(*http.Request)

func withToken(token string) reqOpt {
	return func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+token) }
}

func withHeader(k, v string) reqOpt {
	return func(r *http.Request) { r.Header.Set(k, v) }
}

// call sends method+path with an optional JSON body and returns the raw response.
func call(t *testing.T, method, path string, body interface{}, opts ...reqOpt) apiResponse {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, baseURL+path, rdr)
	require.NoError(t, err)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("User-Agent", "01cloud-api-e2e")
	for _, o := range opts {
		o(req)
	}
	resp, err := httpClient.Do(req)
	require.NoErrorf(t, err, "%s %s", method, path)
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return apiResponse{Status: resp.StatusCode, Body: b, Header: resp.Header}
}

type loginData struct {
	Token string `json:"token"`
	User  struct {
		ID      uint   `json:"id"`
		Email   string `json:"email"`
		IsAdmin bool   `json:"is_admin"`
	} `json:"user"`
}

// login performs POST /user/login and requires success; it returns the JWT.
func login(t *testing.T, email, password string) string {
	t.Helper()
	r := call(t, http.MethodPost, "/user/login", map[string]string{"email": email, "password": password})
	require.Equalf(t, http.StatusOK, r.Status, "login %s: %s", email, r.Body)
	var d loginData
	r.data(t, &d)
	require.NotEmpty(t, d.Token, "login returned no token")
	require.Equal(t, email, d.User.Email)
	return d.Token
}

func adminToken(t *testing.T) string {
	t.Helper()
	return login(t, adminEmail, adminPassword)
}

func randomHex(t *testing.T, n int) string {
	t.Helper()
	b := make([]byte, n)
	_, err := rand.Read(b)
	require.NoError(t, err)
	return hex.EncodeToString(b)
}

// testUser is an E2ETestUser (data-model.md): unique per call, non-admin, verified, active.
type testUser struct {
	ID       int64
	Email    string
	Password string
}

func database(t *testing.T) *sql.DB {
	t.Helper()
	dbOnce.Do(func() {
		dsn := os.Getenv("E2E_PG_DSN")
		if dsn == "" {
			dbErr = fmt.Errorf("E2E_PG_DSN is not set (run via e2e/run.sh)")
			return
		}
		db, dbErr = sql.Open("postgres", dsn)
		if dbErr == nil {
			dbErr = db.Ping()
		}
	})
	require.NoError(t, dbErr)
	return db
}

// newTestUser provisions a non-admin user directly in the e2e database.
//
// Public sign-up (POST /user/register) cannot be used hermetically on the baseline: it calls
// Google reCAPTCHA before creating the user and then reads /data/admin/setting.json for quotas
// (contracts/e2e-api.md, C8). So the test owns the database and inserts the row the sign-up
// flow would have produced (verified, active, non-admin, with quotas), then logs in through
// the real API, which exercises bcrypt verification against a hash made here.
func newTestUser(t *testing.T) testUser {
	t.Helper()
	u := testUser{
		Email:    fmt.Sprintf("e2e+%d@example.test", time.Now().UnixNano()),
		Password: "E2e-" + randomHex(t, 12),
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	require.NoError(t, err)
	err = database(t).QueryRow(`
		INSERT INTO users (created_at, updated_at, first_name, last_name, email, password,
		                   email_verified, active, is_admin, quotas)
		VALUES (now(), now(), 'E2E', 'User', $1, $2, true, true, false,
		        '{"user_project": 1, "user_organization": 1}')
		RETURNING id`, u.Email, string(hash)).Scan(&u.ID)
	require.NoError(t, err, "insert e2e user")
	return u
}

// missing returns the entries of want that are not in have.
func missing(have []string, want ...string) []string {
	set := make(map[string]bool, len(have))
	for _, h := range have {
		set[h] = true
	}
	var out []string
	for _, w := range want {
		if !set[w] {
			out = append(out, w)
		}
	}
	return out
}

func trimBody(b []byte) string { return strings.TrimSpace(string(b)) }

// requireErrorShape asserts the error envelope written by responses.ERROR:
// {"success":0,"message":"<non-empty>"} with no "data". The message wording is deliberately
// not asserted: it can come from libraries (e.g. the JWT parser) whose text may change.
func requireErrorShape(t *testing.T, r apiResponse) {
	t.Helper()
	var raw map[string]json.RawMessage
	require.NoErrorf(t, json.Unmarshal(r.Body, &raw), "error body is not a JSON object: %s", r.Body)
	require.Containsf(t, raw, "success", "error body: %s", r.Body)
	require.Containsf(t, raw, "message", "error body: %s", r.Body)
	require.NotContainsf(t, raw, "data", "error body must not carry data: %s", r.Body)
	e := r.envelope(t)
	require.Equal(t, 0, e.Success)
	require.NotEmpty(t, e.Message)
}
