package handler

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"
)

// DisplaySettings تنظیمات نمایشگر تلویزیون برای هر IP؛ روی دیسک در cache ذخیره می‌شود.
type DisplaySettings struct {
	// TableStretch از ۰ تا ۱۰۰: هرچه بیشتر، ناحیه جدول بلندتر و بلوک بالا فشرده‌تر می‌شود.
	TableStretch int `json:"table_stretch"`
	// FontScale ضریب بزرگنمایی متن (حدود ۰٫۶۵ تا ۱٫۶)؛ با zoom در مرورگر اعمال می‌شود.
	FontScale float64 `json:"font_scale"`
	// HiddenSpecialties عنوان تخصص‌هایی که ستونشان مخفی است.
	HiddenSpecialties []string `json:"hidden_specialties"`
	// RefreshMinutes ۰ یعنی خاموش؛ در غیر این صورت یکی از ۳،۵،۱۰،۲۰،۶۰ دقیقه برای رفرش کامل صفحه.
	RefreshMinutes int `json:"refresh_minutes"`
	// HideReserveStats اگر true باشد، آمار «فعلی/کل/باقی‌مانده» در کارت پزشک مخفی می‌شود.
	HideReserveStats bool `json:"hide_reserve_stats"`
	// HideFinishedReserves اگر true باشد، نوبت های پایان یافته در جدول مخفی می‌شود.
	HideFinishedReserves bool `json:"hide_finished_reserves"`
	// WebsiteAddress آدرس وب‌سایت درمانگاه که در بنر نمایش داده می‌شود.
	WebsiteAddress string `json:"website_address"`
	// TickerMessages محتوای نوار تبلیغاتی چرخشی است.
	TickerMessages []string `json:"ticker_messages"`
	// TickerIntervalSeconds فاصله زمانی تعویض هر پیام نوار تبلیغاتی (ثانیه).
	TickerIntervalSeconds int `json:"ticker_interval_seconds"`
}

// مسیر فایل کش تنظیمات (کلید = IP)؛ در شروع برنامه نسبت به پوشه exe تنظیم می‌شود.
var displaySettingsFile = filepath.Join("cache", "display_settings.json")

// SetCacheDir پوشه کش را مشخص می‌کند تا فایل تنظیمات کنار فایل اجرایی باشد، نه cwd.
func SetCacheDir(cacheDir string) {
	displaySettingsMu.Lock()
	defer displaySettingsMu.Unlock()
	displaySettingsFile = filepath.Join(cacheDir, "display_settings.json")
	settingsLoaded = false
	displaySettingsDB = nil
}

var (
	displaySettingsMu sync.Mutex
	displaySettingsDB map[string]DisplaySettings
	settingsLoaded    bool
)

// DefaultDisplaySettings مقدار پیش‌فرض قبل از هر شخصی‌سازی را برمی‌گرداند.
func DefaultDisplaySettings() DisplaySettings {
	return DisplaySettings{
		TableStretch:          40,
		FontScale:             1.0,
		HiddenSpecialties:     []string{},
		RefreshMinutes:        0,
		HideReserveStats:      false,
		HideFinishedReserves:  false,
		WebsiteAddress:        "",
		TickerMessages:        []string{"به درمانگاه خوش آمدید.", "برای نوبت‌دهی آنلاین به سایت درمانگاه مراجعه کنید."},
		TickerIntervalSeconds: 6,
	}
}

// loadDisplaySettingsFromDisk یک‌بار فایل JSON را به حافظه می‌خواند.
func loadDisplaySettingsFromDisk() {
	displaySettingsMu.Lock()
	defer displaySettingsMu.Unlock()
	if settingsLoaded {
		return
	}
	displaySettingsDB = make(map[string]DisplaySettings)
	data, err := os.ReadFile(displaySettingsFile)
	if err != nil {
		settingsLoaded = true
		return
	}
	// حذف BOM در ابتدای فایل تا پارس JSON روی ویندوز/ویرایشگرهای مختلف پایدار بماند.
	data = bytesTrimUTF8BOM(data)
	_ = json.Unmarshal(data, &displaySettingsDB)
	// اگر داده خراب‌کدگذاری شده باشد، همان ابتدا ترمیم می‌کنیم و نسخه سالم را دوباره ذخیره می‌کنیم.
	if sanitizeDisplaySettingsMapLocked() {
		_ = saveDisplaySettingsToDiskLocked()
	}
	settingsLoaded = true
}

// bytesTrimUTF8BOM ورودی بایت فایل را می‌گیرد و اگر BOM ابتدای UTF-8 داشت حذف می‌کند.
// ورودی: data به صورت []byte. خروجی: همان داده بدون BOM.
func bytesTrimUTF8BOM(data []byte) []byte {
	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		return data[3:]
	}
	return data
}

// saveDisplaySettingsToDiskLocked نقشه IP→تنظیمات را روی دیسک می‌نویسد؛ باید mutex گرفته شده باشد.
func saveDisplaySettingsToDiskLocked() error {
	dir := filepath.Dir(displaySettingsFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(displaySettingsDB, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(displaySettingsFile, data, 0644)
}

// GetDisplaySettingsForIP تنظیمات ذخیره‌شده برای ip را بعد از نرمال‌سازی برمی‌گرداند؛ اگر نبود، پیش‌فرض.
func GetDisplaySettingsForIP(ip string) DisplaySettings {
	loadDisplaySettingsFromDisk()
	displaySettingsMu.Lock()
	defer displaySettingsMu.Unlock()
	stored, ok := displaySettingsDB[ip]
	if !ok {
		return DefaultDisplaySettings()
	}
	out := stored
	normalizeDisplaySettings(&out)
	return out
}

// GetIPSettings همه تنظیمات ذخیره‌شده را برمی‌گرداند.
func GetIPSettings() map[string]DisplaySettings {
	loadDisplaySettingsFromDisk()
	return displaySettingsDB
}

// SaveDisplaySettingsForIP تنظیمات را اعتبارسنجی می‌کند، برای ip ذخیره و روی دیسک می‌نویسد.
func SaveDisplaySettingsForIP(ip string, s DisplaySettings) (DisplaySettings, error) {
	normalizeDisplaySettings(&s)
	loadDisplaySettingsFromDisk()
	displaySettingsMu.Lock()
	defer displaySettingsMu.Unlock()
	if displaySettingsDB == nil {
		displaySettingsDB = make(map[string]DisplaySettings)
	}
	displaySettingsDB[ip] = s
	if err := saveDisplaySettingsToDiskLocked(); err != nil {
		return s, err
	}
	return s, nil
}

// MarshalDisplaySettingsJSON ساختار را پس از نرمال‌سازی به JSON تبدیل می‌کند (برای embed یا پاسخ API).
func MarshalDisplaySettingsJSON(s DisplaySettings) ([]byte, error) {
	tmp := s
	normalizeDisplaySettings(&tmp)
	return json.Marshal(tmp)
}

// normalizeDisplaySettings مقادیر را در محدوده امن برای UI و تایمر قرار می‌دهد.
func normalizeDisplaySettings(s *DisplaySettings) {
	if s.TableStretch < 0 {
		s.TableStretch = 0
	}
	if s.TableStretch > 100 {
		s.TableStretch = 100
	}
	if s.FontScale < 0.65 {
		s.FontScale = 0.65
	}
	if s.FontScale > 1.6 {
		s.FontScale = 1.6
	}
	if s.RefreshMinutes < 0 {
		s.RefreshMinutes = 0
	}
	allowed := map[int]bool{0: true, 3: true, 5: true, 10: true, 20: true, 60: true}
	if !allowed[s.RefreshMinutes] {
		s.RefreshMinutes = 0
	}
	if s.HiddenSpecialties == nil {
		s.HiddenSpecialties = []string{}
	}
	if s.TickerMessages == nil {
		s.TickerMessages = []string{}
	}
	cleanMessages := make([]string, 0, len(s.TickerMessages))
	for _, message := range s.TickerMessages {
		trimmed := strings.TrimSpace(normalizeUTF8String(message))
		if trimmed == "" {
			continue
		}
		cleanMessages = append(cleanMessages, trimmed)
	}
	s.TickerMessages = cleanMessages
	s.WebsiteAddress = strings.TrimSpace(normalizeUTF8String(s.WebsiteAddress))
	for i, item := range s.HiddenSpecialties {
		s.HiddenSpecialties[i] = strings.TrimSpace(normalizeUTF8String(item))
	}
	if s.TickerIntervalSeconds < 2 {
		s.TickerIntervalSeconds = 2
	}
	if s.TickerIntervalSeconds > 30 {
		s.TickerIntervalSeconds = 30
	}
}

// sanitizeDisplaySettingsMapLocked همه تنظیمات موجود در map را نرمال و ترمیم می‌کند.
// ورودی: داده سراسری displaySettingsDB (با mutex گرفته‌شده). خروجی: true اگر تغییری اعمال شده باشد.
func sanitizeDisplaySettingsMapLocked() bool {
	changed := false
	for ip, entry := range displaySettingsDB {
		before, _ := json.Marshal(entry)
		normalizeDisplaySettings(&entry)
		after, _ := json.Marshal(entry)
		if string(before) != string(after) {
			displaySettingsDB[ip] = entry
			changed = true
		}
	}
	return changed
}

// repairCommonMojibake رشته خراب‌شده رایج (مثل Ã, Ø, Ù) را به متن فارسی/عربی درست تبدیل می‌کند.
// ورودی: رشته‌ای که شاید با Latin-1 اشتباه تفسیر شده باشد. خروجی: متن ترمیم‌شده یا همان ورودی.
func repairCommonMojibake(value string) string {
	out := value
	for i := 0; i < 3; i++ {
		if !looksLikeMojibake(out) {
			break
		}
		next, ok := decodeLatin1Mojibake(out)
		if !ok || next == out {
			break
		}
		out = next
	}
	return out
}

// looksLikeMojibake بررسی می‌کند آیا الگوی متن خراب‌کدگذاری‌شده در رشته دیده می‌شود یا نه.
// ورودی: رشته متنی. خروجی: true اگر نشانه‌های رایج خرابی وجود داشته باشد.
func looksLikeMojibake(value string) bool {
	return strings.Contains(value, "Ã") || strings.Contains(value, "Ø") || strings.Contains(value, "Ù") || strings.Contains(value, "Â")
}

// decodeLatin1Mojibake تلاش می‌کند رشته‌ای که با Latin-1 تفسیر اشتباه شده را به UTF-8 درست برگرداند.
// ورودی: رشته خراب احتمالی. خروجی: متن درست‌شده و وضعیت موفقیت.
func decodeLatin1Mojibake(value string) (string, bool) {
	buf := make([]byte, 0, len(value))
	for _, r := range value {
		if r > 255 {
			return value, false
		}
		buf = append(buf, byte(r))
	}
	if !utf8.Valid(buf) {
		return value, false
	}
	return string(buf), true
}

// normalizeUTF8String رشته را بررسی می‌کند و در صورت وجود خرابی کدگذاری یا بایت نامعتبر، نسخه امن برمی‌گرداند.
// ورودی: متن خام. خروجی: متن معتبر UTF-8 برای ذخیره روی دیسک.
func normalizeUTF8String(value string) string {
	if utf8.ValidString(value) {
		return repairCommonMojibake(value)
	}
	return strings.ToValidUTF8(repairCommonMojibake(value), "")
}
