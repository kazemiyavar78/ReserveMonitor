// برنامه وب «برنامه هفتگی حضور پزشکان»؛ سرور Gin و رابط کاربری templ.
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"reservetimeWeek/components"
	"reservetimeWeek/database"
	"reservetimeWeek/handler"
	"reservetimeWeek/internal/cfgdll"
	"reservetimeWeek/ui2"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/skip2/go-qrcode"
	ptime "github.com/yaa110/go-persian-calendar"
)

const (
	retryWait     = 15 * time.Second
	periodRefresh = 5 * time.Minute
	loadTimeout   = 45 * time.Second
)

// وضعیت اتصال مرکز؛ اگر DLL یا دیتابیس قطع باشد db خالی می‌ماند و صفحه پیام نشان داده می‌شود.
type clinicState struct {
	mu         sync.RWMutex
	db         *sql.DB
	clinicName string
	period     string
	info       cfgdll.CenterInfo
	haveInfo   bool
}

func (s *clinicState) snapshot() (*sql.DB, string) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.db, s.clinicName
}

func (s *clinicState) setReady(db *sql.DB, name, period string, info cfgdll.CenterInfo) {
	s.mu.Lock()
	old := s.db
	s.db = db
	s.clinicName = name
	s.period = period
	s.info = info
	s.haveInfo = true
	s.mu.Unlock()
	if old != nil && old != db {
		_ = old.Close()
	}
}

func (s *clinicState) setUnavailable() {
	s.invalidateIf(nil)
}

// invalidateIf اتصال را فقط وقتی می‌بندد که هنوز همان نمونه در حال استفاده باشد.
// اگر db خالی باشد هر اتصال فعلی بسته می‌شود.
func (s *clinicState) invalidateIf(db *sql.DB) {
	s.mu.Lock()
	if db != nil && s.db != db {
		s.mu.Unlock()
		return
	}
	old := s.db
	s.db = nil
	s.mu.Unlock()
	if old != nil {
		_ = old.Close()
	}
}

func (s *clinicState) currentPeriod() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.period
}

func (s *clinicState) cachedInfo() (cfgdll.CenterInfo, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.info, s.haveInfo
}

// settingsResponse پاسخ API تنظیمات نمایش.
type settingsResponse struct {
	handler.DisplaySettings
	ClientIP string `json:"client_ip"`
	TargetIP string `json:"target_ip,omitempty"`
}

// parseDisplaySettingsRequest ورودی درخواست c را می‌خواند و تنظیمات را به صورت DisplaySettings برمی‌گرداند.
// ورودی: context درخواست؛ خروجی: تنظیمات معتبر یا خطا.
func parseDisplaySettingsRequest(c *gin.Context) (handler.DisplaySettings, error) {
	var body handler.DisplaySettings

	if c.ContentType() == "application/json" {
		if err := c.ShouldBindJSON(&body); err != nil {
			return body, err
		}
		return body, nil
	}

	if err := c.Request.ParseForm(); err != nil {
		return body, err
	}

	body = handler.DefaultDisplaySettings()

	if v := c.PostForm("table_stretch"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			body.TableStretch = parsed
		}
	}
	if v := c.PostForm("font_scale"); v != "" {
		if parsed, err := strconv.ParseFloat(v, 64); err == nil {
			body.FontScale = parsed
		}
	}
	if v := c.PostForm("refresh_minutes"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			body.RefreshMinutes = parsed
		}
	}
	if v := c.PostForm("hide_reserve_stats"); v != "" {
		if parsed, err := strconv.ParseBool(v); err == nil {
			body.HideReserveStats = parsed
		}
	}
	if v := c.PostForm("hide_finished_reserves"); v != "" {
		if parsed, err := strconv.ParseBool(v); err == nil {
			body.HideFinishedReserves = parsed
		}
	}
	body.WebsiteAddress = c.PostForm("website_address")
	body.DisplayMode = c.PostForm("display_mode")
	if v := c.PostForm("ticker_interval_seconds"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			body.TickerIntervalSeconds = parsed
		}
	}
	body.TickerMessages = c.PostFormArray("ticker_messages")
	body.TodayColumnsOnly = c.PostForm("today_columns_only") == "true"
	body.ShowScheduleImage = c.PostForm("show_schedule_image") == "true"
	body.SecondGroup = c.PostFormArray("second_group")
	if v := c.PostForm("rotate_seconds"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			body.RotateSeconds = parsed
		}
	}
	body.HiddenSpecialties = c.PostFormArray("hidden_specialties")
	// اگر ورودی آرایه‌ای ارسال نشده باشد، از متن چندخطی/کاما جدا استفاده می‌کنیم.
	if len(body.HiddenSpecialties) == 0 {
		body.HiddenSpecialties = splitListInput(c.PostForm("hidden_specialties_text"))
	}
	if len(body.TickerMessages) == 0 {
		body.TickerMessages = splitListInput(c.PostForm("ticker_messages_text"))
	}
	return body, nil
}

// splitListInput متن ورودی را با جداکننده خط جدید یا کاما به آرایه تبدیل می‌کند.
// ورودی: رشته خام از فرم. خروجی: آرایه تمیزشده بدون مقادیر خالی.
func splitListInput(value string) []string {
	normalized := strings.ReplaceAll(value, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, ",", "\n")
	lines := strings.Split(normalized, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		out = append(out, trimmed)
	}
	return out
}

// resolveTargetIPForUpdate آی‌پی هدف برای ذخیره تنظیمات را مشخص می‌کند.
// ورودی: context درخواست شامل IP کاربر و پارامتر target_ip. خروجی: IP هدف یا خطای عدم دسترسی.
func resolveTargetIPForUpdate(c *gin.Context) (string, error) {
	requesterIP := c.ClientIP()
	targetIP := strings.TrimSpace(c.Query("target_ip"))
	if targetIP == "" {
		return requesterIP, nil
	}
	// فقط لوکال اجازه تغییر تنظیمات IPهای دیگر را دارد.
	if !isAdminIP(requesterIP) {
		return "", fmt.Errorf("unauthorized target_ip update")
	}
	return targetIP, nil
}

// filterFinishedReserves لیست رزروها را فیلتر می‌کند و فقط رزروهای فعال را نگه می‌دارد.
// ورودی: آرایه رزروها؛ خروجی: آرایه‌ای جدید بدون رزروهای پایان‌یافته.
func filterFinishedReserves(reserves []handler.ReserveModel) []handler.ReserveModel {
	filtered := make([]handler.ReserveModel, 0, len(reserves))
	for _, reserve := range reserves {
		if reserve.ReserveMaxCount < reserve.ReserveCount {
			continue
		}
		filtered = append(filtered, reserve)
	}
	return filtered
}

// buildWebsiteQRCodePNG آدرس سایت را می‌گیرد و تصویر PNG کد QR را با اندازه مشخص برمی‌گرداند.
// ورودی: رشته آدرس سایت و اندازه QR به پیکسل. خروجی: بایت‌های PNG یا خطا.
func buildWebsiteQRCodePNG(rawWebsite string, size int) ([]byte, error) {
	normalized := rawWebsite
	if normalized == "" {
		return nil, fmt.Errorf("website address is empty")
	}
	if !strings.HasPrefix(normalized, "http://") && !strings.HasPrefix(normalized, "https://") {
		normalized = "https://" + normalized
	}
	if _, err := url.ParseRequestURI(normalized); err != nil {
		return nil, err
	}
	return qrcode.Encode(normalized, qrcode.Medium, size)
}

// setupRouter موتور Gin، فایل‌های استاتیک، API تنظیمات نمایشگر (بر اساس IP) و صفحه اصلی را ثبت می‌کند.
func setupRouter(state *clinicState, staticDir, cacheDir string, ui uiConfig) *gin.Engine {
	r := gin.Default()

	// پوشه استاتیک کنار فایل اجرایی
	r.Static("/static", staticDir)

	// بدون پروکسی مورد اعتماد، تا X-Forwarded-For نتواند آی‌پی مدیر را جعل کند.
	if err := r.SetTrustedProxies(nil); err != nil {
		log.Printf("تنظیم پروکسی‌ها ناموفق بود: %v", err)
	}
	registerScheduleImage(r, cacheDir)
	r.StaticFS("/ui2", http.FS(ui2.Assets()))

	// خواندن تنظیمات ذخیره‌شده برای IP درخواست‌کننده (برای اسکریپت تلویزیون)
	r.GET("/api/display-settings", func(c *gin.Context) {
		ip := c.ClientIP()
		c.JSON(http.StatusOK, settingsResponse{DisplaySettings: handler.GetDisplaySettingsForIP(ip), ClientIP: ip})
	})

	// ذخیره تنظیمات نمایش در فایل کش با کلید IP
	r.PUT("/api/display-settings", func(c *gin.Context) {
		body, err := parseDisplaySettingsRequest(c)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		targetIP, err := resolveTargetIPForUpdate(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		saved, err := handler.SaveDisplaySettingsForIP(targetIP, body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, settingsResponse{DisplaySettings: saved, ClientIP: c.ClientIP(), TargetIP: targetIP})
	})

	// getWebsiteQRCode تنظیمات IP را می‌خواند و در صورت داشتن آدرس سایت، تصویر QR آن را برمی‌گرداند.
	// ورودی: context درخواست HTTP. خروجی: PNG کد QR یا پیام خطای مناسب.
	r.GET("/api/display-settings/website-qrcode", func(c *gin.Context) {
		ip := c.ClientIP()
		s := handler.GetDisplaySettingsForIP(ip)
		rawWebsite := c.Query("value")
		if strings.TrimSpace(rawWebsite) == "" {
			rawWebsite = s.WebsiteAddress
		}
		png, err := buildWebsiteQRCodePNG(rawWebsite, 170)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "website address is missing or invalid"})
			return
		}
		c.Data(http.StatusOK, "image/png", png)
	})

	// صفحه اصلی برنامه هفتگی
	r.GET("/", func(c *gin.Context) {
		db, clinicName := state.snapshot()
		if db == nil {
			writeUnavailablePage(c)
			return
		}
		reserveMap, shiftsNames, err := handler.GetReserve(db)
		if err != nil {
			log.Printf("خواندن برنامه پزشکان ناموفق بود: %v", err)
			state.invalidateIf(db)
			writeUnavailablePage(c)
			return
		}
		// فهرست یکتای تخصص‌ها از روی رزروها
		takhsisList := []string{}
		for _, reserve := range reserveMap {
			if !slices.Contains(takhsisList, reserve.Speciality) {
				takhsisList = append(takhsisList, reserve.Speciality)
			}
		}
		// var Now = "1401/01/03"
		var Now = ptime.Now().Format("yyyy/MM/dd")
		// c.JSON(200, gin.H{"reserveMap": reserveMap, "shiftsNames": shiftsNames, "takhsisList": takhsisList, "now": Now})
		// return

		ip := c.ClientIP()
		displaySettings := handler.GetDisplaySettingsForIP(ip)

		// ?ui=1 یا ?ui=2 برای دیدن نسخه دیگر بدون تغییر ENV.
		version := ui.Version
		if v := c.Query("ui"); v == "1" || v == "2" {
			version, _ = strconv.Atoi(v)
		}
		if version == 2 {
			renderV2(c, ui, displaySettings, reserveMap, takhsisList, clinicName, scheduleImageURL(cacheDir))
			return
		}
		settingsB64 := components.EncodeSettingsB64(displaySettings)
		reserveMap, columns := handler.ArrangeColumns(reserveMap, displaySettings)
		if displaySettings.HideFinishedReserves {
			reserveMap = filterFinishedReserves(reserveMap)
		}
		page := components.PageExtras{AllColumns: columns, IsAdmin: isAdminIP(ip), ImageURL: scheduleImageURL(cacheDir)}
		if displaySettings.TodayColumnsOnly {
			reserveMap, columns = handler.TodayColumns(reserveMap, columns, Now)
		}

		component := components.Index(reserveMap, shiftsNames, takhsisList, columns, Now, displaySettings, settingsB64, ip, clinicName, page)
		component.Render(c.Request.Context(), c.Writer)
	})

	//تنظیم آی پی های مختلف
	r.GET("/api/display-settings/ip-settings", func(c *gin.Context) {
		ip := c.ClientIP()
		fmt.Println(ip)
		if !isAdminIP(ip) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		ips := handler.GetIPSettings()

		component := components.ListSettings(ips)
		component.Render(c.Request.Context(), c.Writer)
	})

	// هر مسیر ناشناخته به خانه هدایت می‌شود
	r.NoRoute(func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/")
	})

	return r
}

// exeDir پوشه فایل اجرایی را برمی‌گرداند تا static و cache به cwd وابسته نباشند.
func exeDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return filepath.Dir(exe), nil
}

// writeUnavailablePage پیام فارسی با رفرش خودکار نشان می‌دهد تا تلویزیون پس از وصل شدن دوباره بار شود.
func writeUnavailablePage(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(`<!DOCTYPE html>
<html lang="fa" dir="rtl">
<head>
<meta charset="UTF-8"/>
<meta name="viewport" content="width=device-width, initial-scale=1.0"/>
<meta http-equiv="refresh" content="10"/>
<title>برنامه هفتگی پزشکان</title>
<style>
body{margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;font-family:Tahoma,sans-serif;background:#f8fafc;color:#0f172a}
.box{max-width:36rem;padding:2rem;border:1px solid #bae6fd;border-radius:1rem;background:#fff;text-align:center;box-shadow:0 8px 24px rgba(15,23,42,.08)}
h1{font-size:1.35rem;margin:0 0 .75rem}
p{margin:0;line-height:1.9;color:#334155}
</style>
</head>
<body>
<div class="box">
<h1>ارتباط با اطلاعات مرکز برقرار نیست</h1>
<p>تنظیمات مرکز یا پایگاه داده در دسترس نیست. این صفحه هر چند ثانیه به‌صورت خودکار تازه می‌شود و پس از وصل شدن، برنامه نمایش داده خواهد شد.</p>
</div>
</body>
</html>`))
}

// maintainClinic تنظیمات را می‌خواند، به دوره فعال وصل می‌شود و در پس‌زمینه دوباره تلاش می‌کند.
// تغییر دوره بدون ری‌استارت اعمال می‌شود. هیچ رمزی لاگ نمی‌شود.
func maintainClinic(ctx context.Context, cmsDir string, state *clinicState) {
	loader := cfgdll.NewProcessLoader()
	var lastPeriodCheck time.Time
	for {
		if ctx.Err() != nil {
			return
		}
		db, _ := state.snapshot()
		switch {
		case db == nil:
			if err := connectClinic(ctx, loader, cmsDir, state); err != nil {
				log.Print("اتصال به مرکز برقرار نشد؛ تلاش دوباره")
			} else {
				lastPeriodCheck = time.Now()
			}
		case time.Since(lastPeriodCheck) >= periodRefresh:
			if err := refreshPeriod(ctx, loader, cmsDir, state); err != nil {
				log.Print("تازه‌سازی دوره یا اتصال ناموفق بود؛ تلاش دوباره")
				state.setUnavailable()
			} else {
				lastPeriodCheck = time.Now()
			}
		default:
			pingCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
			err := db.PingContext(pingCtx)
			cancel()
			if err != nil {
				state.invalidateIf(db)
			}
		}
		if !sleepOrDone(ctx, retryWait) {
			return
		}
	}
}

func sleepOrDone(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// connectClinic تنظیمات را از DLL می‌خواند و به دیتابیس دوره فعال وصل می‌شود.
func connectClinic(ctx context.Context, loader cfgdll.Loader, cmsDir string, state *clinicState) error {
	loadCtx, cancel := context.WithTimeout(ctx, loadTimeout)
	defer cancel()
	info, err := loader.Load(loadCtx, cmsDir)
	if err != nil {
		return err
	}
	db, period, err := database.ConnectPeriod(ctx, info.Database)
	if err != nil {
		return err
	}
	state.setReady(db, info.Name, period, info)
	log.Printf("مرکز «%s» آماده نمایش است", info.Name)
	return nil
}

// refreshPeriod نام دوره را دوباره از cmsdoreh می‌خواند؛ اگر عوض شده باشد اتصال جدید جایگزین می‌شود.
func refreshPeriod(ctx context.Context, loader cfgdll.Loader, cmsDir string, state *clinicState) error {
	info, ok := state.cachedInfo()
	if !ok {
		return connectClinic(ctx, loader, cmsDir, state)
	}
	db, _ := state.snapshot()
	if db != nil {
		pingCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		err := db.PingContext(pingCtx)
		cancel()
		if err != nil {
			return err
		}
	}
	period, err := database.LastPeriod(ctx, info.Database)
	if err != nil {
		// اگر خواندن دوره شکست خورد، یک‌بار تنظیمات را تازه می‌کنیم؛ شاید سرور یا رمز عوض شده باشد.
		return connectClinic(ctx, loader, cmsDir, state)
	}
	if period == state.currentPeriod() && db != nil {
		return nil
	}
	newDB, err := database.Open(ctx, info.Database, period)
	if err != nil {
		return err
	}
	state.setReady(newDB, info.Name, period, info)
	log.Printf("دوره فعال مرکز «%s» به‌روز شد", info.Name)
	return nil
}

// main سرور را روی پورت ۹۰ اجرا می‌کند.
func main() {
	// فرایند فرزند خواندن DLL باید قبل از هر خروجی stdout و قبل از flag اجرا شود.
	if len(os.Args) > 1 && os.Args[1] == cfgdll.ChildCommand {
		os.Exit(cfgdll.RunChild(os.Args[2:], os.Stdout))
	}

	baseDir, err := exeDir()
	if err != nil {
		log.Fatal("پوشه برنامه پیدا نشد")
	}

	cmsDir := flag.String("cms-dir", baseDir, "پوشه cms.cfg و gohttp.dll")
	flag.Parse()

	handler.SetCacheDir(filepath.Join(baseDir, "cache"))
	loadDotEnv(filepath.Join(baseDir, ".env"))
	ui := readUIConfig()
	log.Printf("ظاهر نسخه %d", ui.Version)

	state := &clinicState{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go maintainClinic(ctx, *cmsDir, state)

	r := setupRouter(state, filepath.Join(baseDir, "static"), filepath.Join(baseDir, "cache"), ui)
	if err := r.Run(":90"); err != nil {
		log.Fatal("راه‌اندازی سرور ناموفق بود")
	}
}
