package helper

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/moby/go-archive"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCreateTarFileRoundTrip covers both moby/go-archive call sites: the
// gzip tar written by CreateTarFile and the archive.Untar used by the plugin
// upload handler.
func TestCreateTarFileRoundTrip(t *testing.T) {
	src := t.TempDir()
	files := map[string]string{
		"main.tf":            "resource \"x\" \"y\" {}\n",
		"nested/values.yaml": "replicas: 2\n",
		"nested/deep/a.txt":  "a",
	}
	for name, content := range files {
		p := filepath.Join(src, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(content), 0o644))
	}

	tarPath := filepath.Join(t.TempDir(), "out.tgz")
	require.NoError(t, CreateTarFile(src, tarPath))

	// gzip magic bytes: CreateTarFile must still compress.
	raw, err := os.ReadFile(tarPath)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(raw), 2)
	assert.Equal(t, []byte{0x1f, 0x8b}, raw[:2])

	f, err := os.Open(tarPath)
	require.NoError(t, err)
	defer func() { _ = f.Close() }()
	dst := t.TempDir()
	require.NoError(t, archive.Untar(f, dst, &archive.TarOptions{}))

	for name, content := range files {
		got, err := os.ReadFile(filepath.Join(dst, name))
		require.NoError(t, err, name)
		assert.Equal(t, content, string(got), name)
	}
}
