package cfgdll

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"
)

// sampleConfig نمونه ساختگی با همان ساختار TP_ORGAN است. ی و ک عربی‌اند چون DLL چنین می‌دهد.
const sampleConfig = `{"schema_version":2,
"clinic":{"code":1234,"name":"كلينيك پارسيان"},
"database":{"host":"10.0.0.5","instance_name":"SQL2019","port":1433,"username":"cms","password":"TOPSECRET-1","database_name":"clinic"},
"cms":{"legacy_clinic_id":77,"lab_bakhsh":9,"rad_bakhsh":3,"super_pass":"TOPSECRET-2"},
"messaging":{"sms":{"auth_aes_key_b64":"TOPSECRET-3"}}}`

// TestMain اجازه می‌دهد خود فایل آزمون، مثل عامل واقعی، نقش فرایند فرزند را بگیرد.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == ChildCommand {
		os.Exit(RunChild(os.Args[2:], os.Stdout))
	}
	os.Exit(m.Run())
}

// encoded نمونه را به همان بایت‌های CP1256 که DLL می‌دهد تبدیل می‌کند.
func encoded(t *testing.T, s string) []byte {
	t.Helper()
	raw, err := charmap.Windows1256.NewEncoder().Bytes([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// checkSample مقدارهای نمونه را بررسی می‌کند تا آزمون پارسر و آزمون DLL یک معیار داشته باشند.
func checkSample(t *testing.T, info CenterInfo) {
	t.Helper()
	if info.ClinicCode != 1234 || info.LegacyClinicID != 77 || info.Name != "کلینیک پارسیان" {
		t.Fatalf("هویت مرکز اشتباه است: %+v", info)
	}
	if info.Sections != (SectionNumbers{Lab: 9, Rad: 3}) {
		t.Fatalf("شماره بخش‌ها اشتباه است: %+v", info.Sections)
	}
	db := info.Database
	if db.Host != "10.0.0.5" || db.InstanceName != "SQL2019" || db.Port != 1433 || db.Name != "clinic" || db.Username != "cms" {
		t.Fatalf("نشانی دیتابیس اشتباه است: %+v", db)
	}
	if db.Password.Reveal() != "TOPSECRET-1" || db.PasswordSuspect {
		t.Fatal("رمز دیتابیس درست منتقل نشد")
	}
}

// TestDecodeAndParse مسیر CP1256 تا فیلدهای لازم را می‌سنجد.
func TestDecodeAndParse(t *testing.T) {
	text, err := decodeCP1256(encoded(t, sampleConfig))
	if err != nil {
		t.Fatal(err)
	}
	wire, err := parseConfig(text)
	if err != nil {
		t.Fatal(err)
	}
	checkSample(t, wire.info())
	raw, err := json.Marshal(wire)
	if err != nil {
		t.Fatal(err)
	}
	// رمز مدیر CMS و کلید پیامک لازم نیستند، پس نباید از فرایند فرزند بیرون بیایند.
	if strings.Contains(string(raw), "TOPSECRET-2") || strings.Contains(string(raw), "TOPSECRET-3") {
		t.Fatal("مقدار محرمانه اضافی منتقل شده است")
	}
}

// TestSecretNeverPrinted همه راه‌های معمول چاپ را می‌سنجد تا رمز SQL در لاگ نیاید.
func TestSecretNeverPrinted(t *testing.T) {
	info := wireInfo{DBPassword: "TOPSECRET-1"}.info()
	raw, err := json.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	for _, out := range []string{
		string(raw), fmt.Sprint(info), fmt.Sprintf("%+v", info), fmt.Sprintf("%#v", info),
		fmt.Sprintf("%s %q", info.Database.Password, info.Database.Password),
	} {
		if strings.Contains(out, "TOPSECRET") {
			t.Fatalf("رمز چاپ شد: %s", out)
		}
	}
}

// TestParseErrors قالب قدیمی و متن خراب را جدا می‌کند و نشان می‌دهد خطا محتوای محرمانه ندارد.
func TestParseErrors(t *testing.T) {
	if _, err := parseConfig(`{"server_name":"x","sql_pass":"TOPSECRET"}`); !errors.Is(err, ErrOldFormat) {
		t.Fatalf("قالب قدیمی تشخیص داده نشد: %v", err)
	}
	for _, bad := range []string{"", "TOPSECRET", `{"clinic":{"code":"TOPSECRET"},"database":{}}`} {
		_, err := parseConfig(bad)
		if !errors.Is(err, ErrInvalidConfig) || strings.Contains(err.Error(), "TOPSECRET") {
			t.Fatalf("خطای نامناسب: %v", err)
		}
	}
}

// TestPasswordSuspect رمزهایی را که DLL ممکن است عوض کرده باشد علامت می‌زند.
func TestPasswordSuspect(t *testing.T) {
	for pass, want := range map[string]bool{"Abc@123": false, "a?b": true, "علي": true} {
		if got := (wireInfo{DBPassword: pass}).info().Database.PasswordSuspect; got != want {
			t.Errorf("%q: %v", pass, got)
		}
	}
}

// writePair یک پوشه CMS ساختگی می‌سازد.
func writePair(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// TestLoadRetriesAndCleansUp تکرار هنگام بروزرسانی CMS، کار روی کپی و پاک شدن کپی را می‌سنجد.
func TestLoadRetriesAndCleansUp(t *testing.T) {
	dir := writePair(t, map[string]string{DLLName: "dll", CFGName: "cfg"})
	calls := 0
	var copies []string
	l := &ProcessLoader{run: func(_ context.Context, dll, cfg string) (CenterInfo, error) {
		calls++
		copies = append(copies, dll, cfg)
		if filepath.Dir(dll) == dir || filepath.Dir(cfg) == dir {
			t.Error("به‌جای کپی، فایل اصلی مرکز خوانده شد")
		}
		if calls < 2 {
			return CenterInfo{}, errors.New("جفت ناهماهنگ")
		}
		return CenterInfo{ClinicCode: 5}, nil
	}}
	info, err := l.Load(context.Background(), dir)
	if err != nil || info.ClinicCode != 5 || calls != 2 {
		t.Fatalf("info=%+v err=%v calls=%d", info, err, calls)
	}
	for _, p := range copies {
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("کپی موقت پاک نشد: %s", p)
		}
	}
}

// TestLoadFallsBackToBackup مثل خود CMS، در نبود cfg سالم از cms.cfg.bak می‌خواند.
func TestLoadFallsBackToBackup(t *testing.T) {
	dir := writePair(t, map[string]string{DLLName: "dll", CFGName: "bad", cfgBackupName: "good"})
	l := &ProcessLoader{run: func(_ context.Context, _, cfg string) (CenterInfo, error) {
		raw, err := os.ReadFile(cfg)
		if err != nil {
			return CenterInfo{}, err
		}
		if string(raw) != "good" {
			return CenterInfo{}, errors.New("خراب")
		}
		return CenterInfo{ClinicCode: 6}, nil
	}}
	if info, err := l.Load(context.Background(), dir); err != nil || info.ClinicCode != 6 {
		t.Fatalf("info=%+v err=%v", info, err)
	}
}

// TestLoadMissingFile نبود فایل را فوراً و با نام همان فایل گزارش می‌دهد.
func TestLoadMissingFile(t *testing.T) {
	_, err := NewProcessLoader().Load(context.Background(), t.TempDir())
	if !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), DLLName) {
		t.Fatalf("خطای نامناسب: %v", err)
	}
}

// TestRealDLL یک DLL واقعی ساخته‌شده با Go را از همین برنامه Go بار می‌کند.
// CFGDLL_TEST_DLL مسیر DLL آزمایشی (testdata/fakedll) است؛ بدون آن آزمون رد می‌شود.
func TestRealDLL(t *testing.T) {
	dllPath := os.Getenv("CFGDLL_TEST_DLL")
	if dllPath == "" {
		t.Skip("CFGDLL_TEST_DLL تنظیم نشده است")
	}
	// نام فارسی پوشه نشان می‌دهد مسیر غیرانگلیسی هم به DLL درست می‌رسد.
	temp := filepath.Join(t.TempDir(), "پوشه مرکز")
	if err := os.Mkdir(temp, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMP", temp)
	t.Setenv("TEMP", temp)

	raw, err := os.ReadFile(dllPath)
	if err != nil {
		t.Fatal(err)
	}
	dir := writePair(t, map[string]string{DLLName: string(raw), CFGName: string(encoded(t, sampleConfig))})
	l := NewProcessLoader()
	for i := 0; i < 10; i++ {
		info, err := l.Load(context.Background(), dir)
		if err != nil {
			t.Fatalf("خواندن %d: %v", i+1, err)
		}
		checkSample(t, info)
	}

	l.wait = 0
	bad := writePair(t, map[string]string{DLLName: string(raw), CFGName: "broken"})
	if _, err := l.Load(context.Background(), bad); err == nil || !strings.Contains(err.Error(), "خطا") {
		t.Fatalf("پیام خطای DLL نرسید: %v", err)
	}
}
