package components

import (
	"encoding/base64"
	"fmt"
	"reservetimeWeek/handler"
	"slices"
)

// SpecHidden اگر speciality در فهرست مخفی‌ها باشد true است (ستون نمایش داده نشود).
func SpecHidden(hidden []string, speciality string) bool {
	return slices.Contains(hidden, speciality)
}

// DisplayRootStyle استایل inline برای ریشه صفحه TV: متغیر کشش جدول و zoom برای اندازه فونت.
func DisplayRootStyle(s handler.DisplaySettings) string {
	return fmt.Sprintf("--tv-table-stretch:%d; zoom:%g", s.TableStretch, s.FontScale)
}

// EncodeSettingsB64 JSON تنظیمات را base64 می‌کند تا در data-attribute بدون مشکل escape قرار گیرد.
func EncodeSettingsB64(s handler.DisplaySettings) string {
	b, err := handler.MarshalDisplaySettingsJSON(s)
	if err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(b)
}
