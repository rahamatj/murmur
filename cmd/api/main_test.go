package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDotEnvFindsParentFile(t *testing.T) {
	root := t.TempDir()
	workingDir := filepath.Join(root, "cmd", "api")
	if err := os.MkdirAll(workingDir, 0o755); err != nil {
		t.Fatal(err)
	}

	key := "MURMUR_DOTENV_TEST_VALUE"
	envPath := filepath.Join(root, ".env")
	if err := os.WriteFile(envPath, []byte(key+"=loaded\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	value, wasSet := os.LookupEnv(key)
	if err := os.Unsetenv(key); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if wasSet {
			_ = os.Setenv(key, value)
		} else {
			_ = os.Unsetenv(key)
		}
	})

	if err := loadDotEnvFrom(workingDir); err != nil {
		t.Fatal(err)
	}
	if got := os.Getenv(key); got != "loaded" {
		t.Fatalf("%s = %q, want %q", key, got, "loaded")
	}
}
