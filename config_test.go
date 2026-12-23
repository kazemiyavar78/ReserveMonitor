package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDotEnv(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	os.WriteFile(path, []byte("\ufeff# c\r\nUI_VERSION=2\r\nSLIDE_SECONDS = \"15\"\r\n"), 0o644)
	t.Setenv("UI_VERSION", "")
	t.Setenv("SLIDE_SECONDS", "")
	os.Unsetenv("UI_VERSION")
	os.Unsetenv("SLIDE_SECONDS")
	loadDotEnv(path)
	if c := readUIConfig(); c.Version != 2 || c.SlideSeconds != 15 {
		t.Fatalf("%+v", c)
	}
}
