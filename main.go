// برنامه وب «برنامه هفتگی حضور پزشکان»؛ سرور Gin و رابط کاربری templ.
package main

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"database/sql"
	"reservetimeWeek/components"
	"reservetimeWeek/database"
	"reservetimeWeek/handler"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/skip2/go-qrcode"
	ptime "github.com/yaa110/go-persian-calendar"
)

// اتصال پایگاه داده سراسری؛ در init مقداردهی می‌شود.
var (
	db         *sql.DB
	clinicName string
)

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
	if v := c.PostForm("ticker_interval_seconds"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			body.TickerIntervalSeconds = parsed
		}
	}
	body.TickerMessages = c.PostFormArray("ticker_messages")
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
	if requesterIP != "::1" && requesterIP != "127.0.0.1" && requesterIP != "192.168.5.5" {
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

// init پایگاه داده را باز می‌کند؛ در صورت خطا برنامه متوقف می‌شود.
func init() {
	var err error
	db, err = database.Connect(37, &clinicName)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
}

// setupRouter موتور Gin، فایل‌های استاتیک، API تنظیمات نمایشگر (بر اساس IP) و صفحه اصلی را ثبت می‌کند.
func setupRouter() *gin.Engine {
	r := gin.Default()

	// پوشه استاتیک برای CSS/JS
	r.Static("/static", "./static")

	// خواندن تنظیمات ذخیره‌شده برای IP درخواست‌کننده (برای اسکریپت تلویزیون)
	r.GET("/api/display-settings", func(c *gin.Context) {
		ip := c.ClientIP()
		s := handler.GetDisplaySettingsForIP(ip)

		c.JSON(http.StatusOK, gin.H{
			"table_stretch":           s.TableStretch,
			"font_scale":              s.FontScale,
			"hidden_specialties":      s.HiddenSpecialties,
			"refresh_minutes":         s.RefreshMinutes,
			"hide_reserve_stats":      s.HideReserveStats,
			"hide_finished_reserves":  s.HideFinishedReserves,
			"website_address":         s.WebsiteAddress,
			"ticker_messages":         s.TickerMessages,
			"ticker_interval_seconds": s.TickerIntervalSeconds,
			"client_ip":               ip,
		})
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
		c.JSON(http.StatusOK, gin.H{
			"table_stretch":           saved.TableStretch,
			"font_scale":              saved.FontScale,
			"hidden_specialties":      saved.HiddenSpecialties,
			"refresh_minutes":         saved.RefreshMinutes,
			"hide_reserve_stats":      saved.HideReserveStats,
			"hide_finished_reserves":  saved.HideFinishedReserves,
			"website_address":         saved.WebsiteAddress,
			"ticker_messages":         saved.TickerMessages,
			"ticker_interval_seconds": saved.TickerIntervalSeconds,
			"client_ip":               c.ClientIP(),
			"target_ip":               targetIP,
		})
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
		reserveMap, shiftsNames, err := handler.GetReserve(db)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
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
		settingsB64 := components.EncodeSettingsB64(displaySettings)
		if displaySettings.HideFinishedReserves {
			reserveMap = filterFinishedReserves(reserveMap)
		}
		fmt.Println(clinicName)

		component := components.Index(reserveMap, shiftsNames, takhsisList, Now, displaySettings, settingsB64, ip, clinicName)
		component.Render(c.Request.Context(), c.Writer)
	})

	//تنظیم آی پی های مختلف
	r.GET("/api/display-settings/ip-settings", func(c *gin.Context) {
		ip := c.ClientIP()
		fmt.Println(ip)
		if ip != "::1" && ip != "127.0.0.1" && ip != "192.168.5.5" {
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

// main سرور را روی پورت ۹۰ اجرا می‌کند.
func main() {
	r := setupRouter()

	if err := r.Run(":90"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
