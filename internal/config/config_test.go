package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGetEnv(t *testing.T) {
	dir := t.TempDir()
	secret := filepath.Join(dir, "secret")
	if err := os.WriteFile(secret, []byte("s3cr3t\n"), 0600); err != nil {
		t.Fatal(err)
	}

	t.Run("fallback", func(t *testing.T) {
		if got := getEnv("NEXA_TEST_UNSET", "def"); got != "def" {
			t.Errorf("got %q, want %q", got, "def")
		}
	})

	t.Run("plain variable", func(t *testing.T) {
		t.Setenv("NEXA_TEST_PLAIN", "plain")
		if got := getEnv("NEXA_TEST_PLAIN", "def"); got != "plain" {
			t.Errorf("got %q, want %q", got, "plain")
		}
	})

	t.Run("file", func(t *testing.T) {
		t.Setenv("NEXA_TEST_SECRET_FILE", secret)
		if got := getEnv("NEXA_TEST_SECRET", "def"); got != "s3cr3t" {
			t.Errorf("got %q, want %q", got, "s3cr3t")
		}
	})

	t.Run("plain variable takes precedence", func(t *testing.T) {
		t.Setenv("NEXA_TEST_BOTH", "plain")
		t.Setenv("NEXA_TEST_BOTH_FILE", secret)
		if got := getEnv("NEXA_TEST_BOTH", "def"); got != "plain" {
			t.Errorf("got %q, want %q", got, "plain")
		}
	})

	t.Run("missing file", func(t *testing.T) {
		_fileErrors = nil
		t.Cleanup(func() { _fileErrors = nil })
		t.Setenv("NEXA_TEST_MISSING_FILE", filepath.Join(dir, "does-not-exist"))
		if got := getEnv("NEXA_TEST_MISSING", "def"); got != "def" {
			t.Errorf("got %q, want %q", got, "def")
		}
		if len(_fileErrors) != 1 || !strings.Contains(_fileErrors[0].Error(), "NEXA_TEST_MISSING_FILE") {
			t.Errorf("expected one error mentioning NEXA_TEST_MISSING_FILE, got %v", _fileErrors)
		}
	})
}
