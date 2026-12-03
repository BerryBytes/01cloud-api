//go:build e2e

package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// C8: non-admin user setup.
//
// POST /user/register validates the body first and only then calls Google reCAPTCHA (external
// SaaS, never called from tests per constitution Principle IV). So the route is exercised on
// its validation path (422 before any outbound call), and the non-admin user is provisioned
// in the test-owned database and must be able to log in through the API.
func TestC08_RegisterValidationAndNonAdminUser(t *testing.T) {
	t.Run("register rejects incomplete body with 422", func(t *testing.T) {
		r := call(t, http.MethodPost, "/user/register",
			map[string]string{"email": "e2e+invalid@example.test"})
		require.Equalf(t, http.StatusUnprocessableEntity, r.Status, "body: %s", r.Body)
		requireErrorShape(t, r)
	})

	t.Run("provisioned non-admin user can log in", func(t *testing.T) {
		u := newTestUser(t)
		r := call(t, http.MethodPost, "/user/login", map[string]string{"email": u.Email, "password": u.Password})
		require.Equalf(t, http.StatusOK, r.Status, "body: %s", r.Body)
		var d loginData
		r.data(t, &d)
		assert.NotEmpty(t, d.Token)
		assert.Equal(t, u.Email, d.User.Email)
		assert.False(t, d.User.IsAdmin)
	})
}

// C9: admin lists users -> 200, data is a list that contains the admin, plus count.
func TestC09_AdminListUsers(t *testing.T) {
	u := newTestUser(t)
	r := call(t, http.MethodGet, "/users", nil, withToken(adminToken(t)))
	require.Equalf(t, http.StatusOK, r.Status, "body: %s", r.Body)
	e := r.envelope(t)
	require.NotNil(t, e.Count, "count field")
	var users []struct {
		Email string `json:"email"`
	}
	r.data(t, &users)
	require.Equal(t, len(users), *e.Count)
	emails := make([]string, 0, len(users))
	for _, x := range users {
		emails = append(emails, x.Email)
	}
	assert.Empty(t, missing(emails, adminEmail, u.Email), "users list: %v", emails)
}

// C10: non-admin lists users -> 401 error envelope.
func TestC10_NonAdminListUsers(t *testing.T) {
	u := newTestUser(t)
	r := call(t, http.MethodGet, "/users", nil, withToken(login(t, u.Email, u.Password)))
	require.Equalf(t, http.StatusUnauthorized, r.Status, "body: %s", r.Body)
	requireErrorShape(t, r)
}
