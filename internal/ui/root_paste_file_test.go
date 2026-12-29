package ui

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParsePastedPaths(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.txt")
	b := filepath.Join(dir, "b c.txt")
	require.NoError(t, os.WriteFile(a, []byte("x"), 0o600))
	require.NoError(t, os.WriteFile(b, []byte("x"), 0o600))

	assert.Equal(t, []string{a}, parsePastedPaths(a))
	assert.Equal(t, []string{b}, parsePastedPaths(b), "unquoted path with a space")
	assert.Equal(t, []string{b}, parsePastedPaths(`"`+b+`" `), "Explorer copy as path")
	assert.Equal(t, []string{a, b}, parsePastedPaths(a+` "`+b+`"`), "drag and drop of two files")
	assert.Equal(t, []string{a, b}, parsePastedPaths(a+"\r\n"+`"`+b+`"`))
	assert.Equal(t, []string{dir}, parsePastedPaths(dir))
	assert.Equal(t, []string{a}, parsePastedPaths("\x00"+a), "Windows console paste")
	assert.Nil(t, parsePastedPaths("xem "+a), "a sentence stays text")
	assert.Nil(t, parsePastedPaths(a+" nhé"))
	assert.Nil(t, parsePastedPaths("root_paste_file.go"), "relative names stay text")
	assert.Nil(t, parsePastedPaths(filepath.Join(dir, "missing")))
}

func TestZipFolder(t *testing.T) {
	src := filepath.Join(t.TempDir(), "báo cáo")
	require.NoError(t, os.MkdirAll(filepath.Join(src, "sub"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(src, "sub", "x.txt"), []byte("hello"), 0o600))

	out, err := zipFolder(src, t.TempDir())
	require.NoError(t, err)
	assert.Equal(t, "báo cáo.zip", filepath.Base(out))
	r, err := zip.OpenReader(out)
	require.NoError(t, err)
	defer r.Close()
	require.Len(t, r.File, 1)
	assert.Equal(t, "báo cáo/sub/x.txt", r.File[0].Name)

	_, err = zipFolder(t.TempDir(), t.TempDir())
	assert.Error(t, err, "empty folder")
}
