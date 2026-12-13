package fsutil

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// isTempDirCaseSensitive reports whether the filesystem of dir is case sensitive.
// It does not use IsFsPathCaseSensitive, so that it can be used to check the
// preconditions of the tests below.
func isTempDirCaseSensitive(t *testing.T, dir string) bool {
	t.Helper()

	probe := filepath.Join(dir, "probe")
	require.NoError(t, os.Mkdir(probe, 0755))
	defer os.Remove(probe)

	err := os.Mkdir(filepath.Join(dir, "PROBE"), 0755)
	if errors.Is(err, fs.ErrExist) {
		return false
	}
	require.NoError(t, err)
	_ = os.Remove(filepath.Join(dir, "PROBE"))
	return true
}

func mkdirWithModTime(t *testing.T, path string, modTime time.Time) {
	t.Helper()
	require.NoError(t, os.MkdirAll(path, 0755))
	require.NoError(t, os.Chtimes(path, modTime, modTime))
}

// TestIsFsPathCaseSensitive_CaseSensitiveFs runs on a case sensitive filesystem only.
// On macOS, set TMPDIR to a case sensitive volume to run it.
func TestIsFsPathCaseSensitive_CaseSensitiveFs(t *testing.T) {
	if !isTempDirCaseSensitive(t, t.TempDir()) {
		t.Skip("temp dir is not on a case sensitive filesystem")
	}

	t1 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	t.Run("no case variant sibling", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "Album")
		mkdirWithModTime(t, path, t1)

		got, err := IsFsPathCaseSensitive(path)
		require.NoError(t, err)
		assert.True(t, got)
	})

	// two real folders whose names differ only in the case of the first letter
	t.Run("case variant siblings with different mod times", func(t *testing.T) {
		dir := t.TempDir()
		upper := filepath.Join(dir, "Album")
		lower := filepath.Join(dir, "album")
		mkdirWithModTime(t, upper, t1)
		mkdirWithModTime(t, lower, t2)

		for _, path := range []string{upper, lower} {
			got, err := IsFsPathCaseSensitive(path)
			require.NoError(t, err, path)
			assert.True(t, got, path)
		}
	})

	t.Run("case variant siblings with the same mod time", func(t *testing.T) {
		dir := t.TempDir()
		upper := filepath.Join(dir, "Album")
		lower := filepath.Join(dir, "album")
		mkdirWithModTime(t, upper, t1)
		mkdirWithModTime(t, lower, t1)

		for _, path := range []string{upper, lower} {
			got, err := IsFsPathCaseSensitive(path)
			require.NoError(t, err, path)
			assert.True(t, got, path)
		}
	})

	// the base name has no letter, so the case of the parent folder must be checked
	t.Run("base name without a letter in case variant siblings", func(t *testing.T) {
		dir := t.TempDir()
		upper := filepath.Join(dir, "Album", "2023")
		lower := filepath.Join(dir, "album", "2023")
		mkdirWithModTime(t, upper, t1)
		mkdirWithModTime(t, lower, t2)

		for _, path := range []string{upper, lower} {
			got, err := IsFsPathCaseSensitive(path)
			require.NoError(t, err, path)
			assert.True(t, got, path)
		}
	})
}

// TestIsFsPathCaseSensitive_CaseInsensitiveFs runs on a case insensitive filesystem only,
// for example the default temp dir on macOS or Windows.
func TestIsFsPathCaseSensitive_CaseInsensitiveFs(t *testing.T) {
	if isTempDirCaseSensitive(t, t.TempDir()) {
		t.Skip("temp dir is not on a case insensitive filesystem")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "Album")
	mkdirWithModTime(t, path, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))

	got, err := IsFsPathCaseSensitive(path)
	require.NoError(t, err)
	assert.False(t, got)

	// the base name has no letter, so the case of the parent folder must be checked
	sub := filepath.Join(path, "2023")
	require.NoError(t, os.Mkdir(sub, 0755))

	got, err = IsFsPathCaseSensitive(sub)
	require.NoError(t, err)
	assert.False(t, got)
}

func TestIsFsPathCaseSensitive_UnicodeByteLength(t *testing.T) {
	// Ⱥ (U+023A) is 2 bytes in UTF-8
	// Its lowercase ⱥ (U+2C65) is 3 bytes in UTF-8

	dir := t.TempDir()
	makeDir := func(path string) {
		// Create the directory so os.Stat succeeds
		if err := os.Mkdir(path, 0755); err != nil {
			t.Fatal(err)
		}
	}

	path := filepath.Join(dir, "Ⱥtest")
	makeDir(path)

	// ensure the test does not panic due to byte length differences in the case flipped path
	_, err := IsFsPathCaseSensitive(path)
	if err != nil {
		t.Fatal(err)
	}

	// no guarantee about case sensitivity of the fs running the tests,
	// so we just want to ensure the function works and does not panic
	// assert.True(t, r, "expected fs to be case sensitive")

	// test regular ASCII paths still work
	path2 := filepath.Join(dir, "Test")
	makeDir(path2)

	_, err = IsFsPathCaseSensitive(path2)
	if err != nil {
		t.Fatal(err)
	}

	// assert.True(t, r, "expected fs to be case sensitive")

	// Ensure that subfolders of a folder with multi-byte chars is not causing a panic
	path3 := filepath.Join(dir, "NoPanic ❤️")
	makeDir(path3)
	path4 := filepath.Join(path3, "Test")
	makeDir(path4)

	_, err = IsFsPathCaseSensitive(path4)
	if err != nil {
		t.Fatal(err)
	}
}
