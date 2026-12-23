package cfgdll

import (
	"encoding/json"
	"errors"
	"strings"
)

// redacted متنی است که به‌جای مقدار محرمانه در لاگ و خروجی دیده می‌شود.
const redacted = "[محرمانه]"

var (
	// ErrInvalidConfig یعنی DLL پاسخ داد ولی متن آن JSON تنظیمات نبود.
	ErrInvalidConfig = errors.New("متن تنظیمات مرکز قابل خواندن نیست")
	// ErrOldFormat یعنی cfg قالب قدیمی و تخت دارد و بخش clinic یا database در آن نیست.
	ErrOldFormat = errors.New("قالب cms.cfg قدیمی است؛ فایل تازه از TP_ORGAN لازم است")
)

// Secret مقدار محرمانه را نگه می‌دارد و در چاپ، لاگ و JSON خودش را نشان نمی‌دهد
// تا رمز با یک لاگ ساده لو نرود. مقدار واقعی فقط با Reveal خوانده می‌شود.
type Secret struct{ value string }

// Reveal مقدار واقعی را فقط برای مصرف مستقیم، مثل اتصال به SQL Server، می‌دهد.
func (s Secret) Reveal() string { return s.value }

// IsSet می‌گوید مقدار خالی است یا نه، بدون نشان دادن آن.
func (s Secret) IsSet() bool { return s.value != "" }

// String جلوی چاپ مقدار با fmt را می‌گیرد.
func (s Secret) String() string { return redacted }

// GoString جلوی چاپ مقدار با قالب %#v را می‌گیرد.
func (s Secret) GoString() string { return redacted }

// MarshalJSON جلوی خروج مقدار در JSON را می‌گیرد.
func (s Secret) MarshalJSON() ([]byte, error) { return json.Marshal(redacted) }

// SectionNumbers شماره بخش‌های ویژه همان مرکز است.
// این شماره‌ها در هر مرکز فرق دارند و نباید ثابت فرض شوند. صفر یعنی در TP_ORGAN تنظیم نشده است.
// Lab آزمایشگاه، Ted دندانپزشکی، Rad رادیولوژی، Fiz فیزیوتراپی و Drg دارو است.
type SectionNumbers struct {
	Lab int `json:"lab"`
	Ted int `json:"ted"`
	Rad int `json:"rad"`
	Fiz int `json:"fiz"`
	Drg int `json:"drg"`
}

// Database نشانی دیتابیس مرکز است. فقط داخل عامل مصرف می‌شود و به ستاد نمی‌رود.
type Database struct {
	Host         string
	InstanceName string
	Port         int
	Name         string
	Username     string
	Password     Secret
	// PasswordSuspect یعنی رمز نویسه‌ای دارد که DLL هنگام تبدیل به CP1256 ممکن است عوض کرده باشد.
	PasswordSuspect bool
}

// CenterInfo فقط فیلدهایی از cms.cfg است که عامل لازم دارد.
type CenterInfo struct {
	// ClinicCode کد مرکز در TP_ORGAN است.
	ClinicCode int
	// LegacyClinicID شناسه مرکز در برنامه CMS است و با ClinicCode یکی نیست.
	LegacyClinicID int
	Name           string
	Sections       SectionNumbers
	Database       Database
}

// wireInfo شکل انتقال از فرایند فرزند به عامل است و فقط روی pipe داخلی می‌رود.
// رمز SQL اینجا متن ساده است، پس این نوع نباید لاگ شود.
type wireInfo struct {
	ClinicCode     int            `json:"clinicCode"`
	LegacyClinicID int            `json:"legacyClinicId"`
	Name           string         `json:"name"`
	Sections       SectionNumbers `json:"sections"`
	DBHost         string         `json:"dbHost"`
	DBInstance     string         `json:"dbInstance"`
	DBPort         int            `json:"dbPort"`
	DBName         string         `json:"dbName"`
	DBUser         string         `json:"dbUser"`
	DBPassword     string         `json:"dbPassword"`
}

// info مقدار انتقالی را به نوعی تبدیل می‌کند که رمز را پنهان نگه می‌دارد.
func (w wireInfo) info() CenterInfo {
	return CenterInfo{
		ClinicCode:     w.ClinicCode,
		LegacyClinicID: w.LegacyClinicID,
		Name:           w.Name,
		Sections:       w.Sections,
		Database: Database{
			Host:            w.DBHost,
			InstanceName:    w.DBInstance,
			Port:            w.DBPort,
			Name:            w.DBName,
			Username:        w.DBUser,
			Password:        Secret{w.DBPassword},
			PasswordSuspect: lossyInCP1256(w.DBPassword),
		},
	}
}

// parseConfig فیلدهای لازم را از JSON تنظیمات برمی‌دارد و بقیه را دور می‌ریزد.
// نام فیلدها از internal/models/clinic_config.go در TP_ORGAN آمده است.
// متن خطا چیزی از محتوای تنظیمات ندارد، چون همان متن محرمانه است.
func parseConfig(text string) (wireInfo, error) {
	var cfg struct {
		Clinic *struct {
			Code int    `json:"code"`
			Name string `json:"name"`
		} `json:"clinic"`
		Database *struct {
			Host         string `json:"host"`
			InstanceName string `json:"instance_name"`
			Port         int    `json:"port"`
			Username     string `json:"username"`
			Password     string `json:"password"`
			DatabaseName string `json:"database_name"`
		} `json:"database"`
		CMS struct {
			LegacyClinicID int `json:"legacy_clinic_id"`
			LabBakhsh      int `json:"lab_bakhsh"`
			TedBakhsh      int `json:"ted_bakhsh"`
			RadBakhsh      int `json:"rad_bakhsh"`
			FizBakhsh      int `json:"fiz_bakhsh"`
			DrgBakhsh      int `json:"drg_bakhsh"`
		} `json:"cms"`
	}
	if err := json.Unmarshal([]byte(text), &cfg); err != nil {
		return wireInfo{}, ErrInvalidConfig
	}
	if cfg.Clinic == nil || cfg.Database == nil {
		return wireInfo{}, ErrOldFormat
	}
	return wireInfo{
		ClinicCode:     cfg.Clinic.Code,
		LegacyClinicID: cfg.CMS.LegacyClinicID,
		Name:           persianLetters(cfg.Clinic.Name),
		Sections: SectionNumbers{
			Lab: cfg.CMS.LabBakhsh,
			Ted: cfg.CMS.TedBakhsh,
			Rad: cfg.CMS.RadBakhsh,
			Fiz: cfg.CMS.FizBakhsh,
			Drg: cfg.CMS.DrgBakhsh,
		},
		DBHost:     cfg.Database.Host,
		DBInstance: cfg.Database.InstanceName,
		DBPort:     cfg.Database.Port,
		DBName:     cfg.Database.DatabaseName,
		DBUser:     cfg.Database.Username,
		DBPassword: cfg.Database.Password,
	}, nil
}

// persianLetters ی و ک عربی را به فارسی برمی‌گرداند، چون DLL آن‌ها را برای VFP عربی کرده است.
// فقط برای نام نمایشی است؛ روی رمز و نام دیتابیس اجرا نمی‌شود چون مقدار اصلی معلوم نیست.
func persianLetters(s string) string {
	return strings.NewReplacer("ي", "ی", "ك", "ک").Replace(s)
}

// lossyInCP1256 می‌گوید مقدار ممکن است در DLL عوض شده باشد: نویسه بی‌معادل «?» شده
// یا ی و ک فارسی عربی شده‌اند. علامت سؤال واقعی هم هشدار می‌گیرد چون قابل تشخیص نیست.
func lossyInCP1256(s string) bool {
	return strings.ContainsAny(s, "?يك")
}
