package storage

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCopyFile(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "dst.txt")
	content := []byte("kubeconfig contents\n")
	require.NoError(t, os.WriteFile(src, content, 0o600))

	n, err := copyFile(src, dst)
	require.NoError(t, err)
	assert.Equal(t, int64(len(content)), n)
	got, err := os.ReadFile(dst)
	require.NoError(t, err)
	assert.Equal(t, content, got)
}

func TestCopyFileOverwritesExistingDestination(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "dst.txt")
	require.NoError(t, os.WriteFile(src, []byte("new"), 0o600))
	require.NoError(t, os.WriteFile(dst, []byte("old and longer"), 0o600))

	n, err := copyFile(src, dst)
	require.NoError(t, err)
	assert.Equal(t, int64(3), n)
	got, err := os.ReadFile(dst)
	require.NoError(t, err)
	assert.Equal(t, "new", string(got))
}

func TestCopyFileSamePathIsNoop(t *testing.T) {
	src := filepath.Join(t.TempDir(), "same.txt")
	require.NoError(t, os.WriteFile(src, []byte("keep"), 0o600))

	n, err := copyFile(src, src)
	require.NoError(t, err)
	assert.Equal(t, int64(0), n)
	got, err := os.ReadFile(src)
	require.NoError(t, err)
	assert.Equal(t, "keep", string(got))
}

func TestCopyFileMissingSource(t *testing.T) {
	dir := t.TempDir()
	dst := filepath.Join(dir, "dst.txt")
	_, err := copyFile(filepath.Join(dir, "missing.txt"), dst)
	require.Error(t, err)
	assert.True(t, os.IsNotExist(err))
	_, statErr := os.Stat(dst)
	assert.True(t, os.IsNotExist(statErr), "destination must not be created")
}
