package controllers

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSendWebhookSetsSingleTokenHeader(t *testing.T) {
	type received struct {
		tokens []string
		method string
		body   map[string]any
	}
	ch := make(chan received, 2)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		ch <- received{tokens: r.Header.Values("token"), method: r.Method, body: body}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	err := sendWebhook(srv.URL, "s3cr3t", map[string]string{"text": "01cloud CI Status Update"})
	require.NoError(t, err)

	require.Len(t, ch, 1)
	got := <-ch
	assert.Equal(t, http.MethodPost, got.method)
	assert.Equal(t, []string{"s3cr3t"}, got.tokens)
	assert.Equal(t, "01cloud CI Status Update", got.body["text"])
}

func TestSendWebhookRefusesRedirect(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("redirect must not be followed")
	}))
	defer target.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	}))
	defer srv.Close()

	err := sendWebhook(srv.URL, "s3cr3t", map[string]string{"text": "x"})
	assert.Error(t, err)
}

func TestSendWebhookUnreachable(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	assert.Error(t, sendWebhook(url, "t", map[string]string{}))
}
