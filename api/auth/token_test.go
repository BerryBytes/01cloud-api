package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testSecret = "unit-test-secret"

func sign(t *testing.T, method jwt.SigningMethod, key any, claims jwt.MapClaims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(method, claims).SignedString(key)
	require.NoError(t, err)
	return s
}

func TestCreateTokenRoundTrip(t *testing.T) {
	t.Setenv("API_SECRET", testSecret)

	tok, err := CreateToken(42, 7, 99)
	require.NoError(t, err)

	// Header and claim names must stay compatible with existing clients.
	parsed, _, err := jwt.NewParser().ParseUnverified(tok, jwt.MapClaims{})
	require.NoError(t, err)
	assert.Equal(t, "HS256", parsed.Header["alg"])
	claims := parsed.Claims.(jwt.MapClaims)
	for _, k := range []string{"authorized", "user_id", "session_id", "organization_id", "exp"} {
		assert.Contains(t, claims, k)
	}
	assert.Equal(t, true, claims["authorized"])
	exp := time.Unix(int64(claims["exp"].(float64)), 0)
	assert.WithinDuration(t, time.Now().Add(7*24*time.Hour), exp, time.Minute)

	uid, oid, err := ExtractIdFromToken(tok)
	require.NoError(t, err)
	assert.Equal(t, uint(42), uid)
	assert.Equal(t, uint(7), oid)

	sid, err := ExtractSessionIdFromToken(tok)
	require.NoError(t, err)
	assert.Equal(t, uint(99), sid)

	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Authorization", "Bearer "+tok)
	assert.NoError(t, TokenValid(r))
	uid, oid, err = ExtractTokenID(r)
	require.NoError(t, err)
	assert.Equal(t, [2]uint{42, 7}, [2]uint{uid, oid})

	r = httptest.NewRequest("GET", "/?token="+tok, nil)
	assert.NoError(t, TokenValid(r))
}

func TestTokenRejected(t *testing.T) {
	t.Setenv("API_SECRET", testSecret)
	valid := jwt.MapClaims{"authorized": true, "user_id": 1, "session_id": 1, "organization_id": 0,
		"exp": time.Now().Add(time.Hour).Unix()}
	expired := jwt.MapClaims{"authorized": true, "user_id": 1, "session_id": 1, "organization_id": 0,
		"exp": time.Now().Add(-time.Minute).Unix()}

	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	cases := map[string]string{
		"expired":            sign(t, jwt.SigningMethodHS256, []byte(testSecret), expired),
		"wrong secret":       sign(t, jwt.SigningMethodHS256, []byte("other-secret"), valid),
		"wrong method RS256": sign(t, jwt.SigningMethodRS256, rsaKey, valid),
		"alg none":           sign(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, valid),
		"malformed":          "not.a.jwt",
		"garbage":            "garbage",
		"empty":              "",
		"tampered payload":   tamper(sign(t, jwt.SigningMethodHS256, []byte(testSecret), valid)),
	}
	for name, tok := range cases {
		t.Run(name, func(t *testing.T) {
			_, _, err := ExtractIdFromToken(tok)
			assert.Error(t, err)
			_, err = ExtractSessionIdFromToken(tok)
			assert.Error(t, err)
			r := httptest.NewRequest("GET", "/", nil)
			r.Header.Set("Authorization", "Bearer "+tok)
			assert.Error(t, TokenValid(r))
		})
	}
}

// tamper swaps the payload segment for a different, validly encoded one so
// that only the signature check can catch it.
func tamper(tok string) string {
	parts := strings.Split(tok, ".")
	other, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": 2, "organization_id": 0, "session_id": 1, "exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte("x"))
	parts[1] = strings.Split(other, ".")[1]
	return strings.Join(parts, ".")
}

func TestTokenWithoutExpIsAccepted(t *testing.T) {
	// dgrijalva/jwt-go accepted tokens without exp; v5 keeps that default.
	t.Setenv("API_SECRET", testSecret)
	tok := sign(t, jwt.SigningMethodHS256, []byte(testSecret), jwt.MapClaims{"user_id": 3, "organization_id": 4})
	uid, oid, err := ExtractIdFromToken(tok)
	require.NoError(t, err)
	assert.Equal(t, [2]uint{3, 4}, [2]uint{uid, oid})
}

// Clients may string-match the 401 text, so the dgrijalva/jwt-go v3 wording
// must be preserved.
func TestTokenErrorsKeepV3Text(t *testing.T) {
	t.Setenv("API_SECRET", testSecret)
	future := time.Now().Add(time.Hour).Unix()
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	cases := []struct {
		name, token, want string
	}{
		{"expired", sign(t, jwt.SigningMethodHS256, []byte(testSecret),
			jwt.MapClaims{"user_id": 1, "organization_id": 0, "session_id": 1, "exp": time.Now().Add(-time.Minute).Unix()}),
			"Token is expired"},
		{"not valid yet", sign(t, jwt.SigningMethodHS256, []byte(testSecret),
			jwt.MapClaims{"user_id": 1, "organization_id": 0, "session_id": 1, "nbf": future}),
			"Token is not valid yet"},
		{"bad signature", sign(t, jwt.SigningMethodHS256, []byte("other-secret"),
			jwt.MapClaims{"user_id": 1, "organization_id": 0, "session_id": 1, "exp": future}),
			"signature is invalid"},
		{"bad signature and expired", sign(t, jwt.SigningMethodHS256, []byte("other-secret"),
			jwt.MapClaims{"user_id": 1, "exp": time.Now().Add(-time.Minute).Unix()}),
			"signature is invalid"},
		{"malformed segments", "garbage", "token contains an invalid number of segments"},
		{"malformed empty", "", "token contains an invalid number of segments"},
		{"wrong method", sign(t, jwt.SigningMethodRS256, rsaKey,
			jwt.MapClaims{"user_id": 1, "exp": future}),
			"Unexpected signing method: RS256"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/", nil)
			r.Header.Set("Authorization", "Bearer "+c.token)
			err := TokenValid(r)
			require.Error(t, err)
			assert.Equal(t, c.want, err.Error())

			_, _, err = ExtractIdFromToken(c.token)
			require.Error(t, err)
			want := c.want
			if c.name == "wrong method" {
				// this keyfunc has always used lowercase "unexpected"
				want = "unexpected signing method: RS256"
			}
			assert.Equal(t, want, err.Error())
		})
	}

	// Other malformed tokens surface the underlying decode error, as in v3.
	_, _, err = ExtractIdFromToken("not.a.jwt")
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "token is malformed")
}
