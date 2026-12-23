package handler

import (
	"encoding/json"
	"strings"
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
	// DisplayMode ستون‌های جدول را مشخص می‌کند: تخصص یا بخش.
	DisplayMode string `json:"display_mode"`
	// TodayColumnsOnly فقط ستون‌هایی را نشان می‌دهد که امروز پزشک دارند.
	TodayColumnsOnly bool `json:"today_columns_only"`
	// SecondGroup ستون‌هایی که در صفحه دوم چرخش نمایش داده می‌شوند؛ خالی یعنی بدون گروه دوم.
	SecondGroup []string `json:"second_group"`
	// RotateSeconds مدت نمایش هر صفحه چرخش (گروه اول، گروه دوم، تصویر برنامه).
	RotateSeconds int `json:"rotate_seconds"`
	// ShowScheduleImage تصویر آپلودشده برنامه را وارد چرخش می‌کند.
	ShowScheduleImage bool `json:"show_schedule_image"`
}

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
		DisplayMode:           DisplayModeSpecialty,
		SecondGroup:           []string{},
		RotateSeconds:         20,
	}
}

// MarshalDisplaySettingsJSON ساختار را پس از نرمال‌سازی به JSON تبدیل می‌کند (برای embed یا پاسخ API).
func MarshalDisplaySettingsJSON(s DisplaySettings) ([]byte, error) {
	tmp := s
	normalizeDisplaySettings(&tmp)
	return json.Marshal(tmp)
}

// normalizeDisplaySettings مقادیر را در محدوده امن برای UI و تایمر قرار می‌دهد.
func normalizeDisplaySettings(s *DisplaySettings) {
	if s.DisplayMode != DisplayModeDepartment {
		s.DisplayMode = DisplayModeSpecialty
	}
	if s.SecondGroup == nil {
		s.SecondGroup = []string{}
	}
	for i, item := range s.SecondGroup {
		s.SecondGroup[i] = strings.TrimSpace(normalizeUTF8String(item))
	}
	if rotate := map[int]bool{10: true, 20: true, 30: true, 60: true}; !rotate[s.RotateSeconds] {
		s.RotateSeconds = 20
	}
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
