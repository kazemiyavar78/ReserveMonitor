package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDotEnv(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	os.WriteFile(path, []byte("\ufeff# c\r\nUI_VERSION=2\r\nOTHER = \"x\"\r\n"), 0o644)
	t.Setenv("UI_VERSION", "")
	os.Unsetenv("UI_VERSION")
	loadDotEnv(path)
	if c := readUIConfig(); c.Version != 2 {
		t.Fatalf("%+v", c)
	}
}
