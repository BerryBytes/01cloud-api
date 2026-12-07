package git

import (
	"testing"

	"01cloud-api/api/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// NewBitBucket must never return a nil client together with a nil error:
// callers (GetGitClient) dereference the client when err is nil.
func TestNewBitBucketReturnsClientOrError(t *testing.T) {
	for _, token := range []string{"some-access-token", ""} {
		client, err := NewBitBucket(models.GitUser{AccessToken: token})
		if err != nil {
			assert.Nil(t, client, "token=%q", token)
			continue
		}
		require.NotNil(t, client, "token=%q", token)
		bb, ok := client.(*BitBucket)
		require.True(t, ok, "token=%q", token)
		assert.NotNil(t, bb.gitUser, "token=%q", token)
	}
}
