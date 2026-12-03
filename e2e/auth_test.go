//go:build e2e

package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// C3 + C4: the seeded admin logs in (token in data.token) and reads its own profile.
func TestC03_C04_LoginAndProfile(t *testing.T) {
	token := adminToken(t) // C3: asserts 200, non-empty data.token, data.user.email

	r := call(t, http.MethodGet, "/profile", nil, withToken(token))
	require.Equalf(t, http.StatusOK, r.Status, "body: %s", r.Body)
	var profile struct {
		ID      uint   `json:"id"`
		Email   string `json:"email"`
		IsAdmin bool   `json:"is_admin"`
	}
	r.data(t, &profile)
	assert.Equal(t, adminEmail, profile.Email)
	assert.True(t, profile.IsAdmin)
	assert.NotZero(t, profile.ID)
}

// C5: wrong password -> 422 error envelope, no token issued (message text not asserted).
func TestC05_LoginWrongPassword(t *testing.T) {
	r := call(t, http.MethodPost, "/user/login",
		map[string]string{"email": adminEmail, "password": "wrong-" + randomHex(t, 4)})
	require.Equalf(t, http.StatusUnprocessableEntity, r.Status, "body: %s", r.Body)
	requireErrorShape(t, r)
	assert.NotContains(t, string(r.Body), "token")
}

// C6: protected endpoint without a token -> 401 error envelope.
func TestC06_ProfileNoToken(t *testing.T) {
	r := call(t, http.MethodGet, "/profile", nil)
	require.Equalf(t, http.StatusUnauthorized, r.Status, "body: %s", r.Body)
	requireErrorShape(t, r)
}

// C7: protected endpoint with a malformed token -> 401 error envelope.
func TestC07_ProfileMalformedToken(t *testing.T) {
	r := call(t, http.MethodGet, "/profile", nil, withToken("not.a.jwt"))
	require.Equalf(t, http.StatusUnauthorized, r.Status, "body: %s", r.Body)
	requireErrorShape(t, r)
}
