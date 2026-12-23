package main

import (
	"bufio"
	"os"
	"strings"
)

// uiConfig تنظیمات ظاهر از متغیرهای محیطی.
type uiConfig struct {
	Version int // ۱ ظاهر قبلی، ۲ ظاهر جدید
}

// loadDotEnv خط‌های KEY=VALUE فایل .env را می‌خواند؛ متغیر واقعی محیط اولویت دارد.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(sc.Text(), "\ufeff"))
		key, value, ok := strings.Cut(line, "=")
		if !ok || strings.HasPrefix(line, "#") {
			continue
		}
		key = strings.TrimSpace(key)
		if _, set := os.LookupEnv(key); !set {
			_ = os.Setenv(key, strings.Trim(strings.TrimSpace(value), `"'`))
		}
	}
}

func readUIConfig() uiConfig {
	c := uiConfig{Version: 1}
	if strings.TrimSpace(os.Getenv("UI_VERSION")) == "2" {
		c.Version = 2
	}
	return c
}
