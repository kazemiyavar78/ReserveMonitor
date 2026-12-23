package main

import (
	"encoding/json"
	"log"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	ptime "github.com/yaa110/go-persian-calendar"

	"reservetimeWeek/handler"
	"reservetimeWeek/ui2"
)

// defaultSlideSeconds مدت هر صفحه تا وقتی در تنظیمات مانیتور عددی ذخیره نشده باشد.
const defaultSlideSeconds = 20

// renderV2 صفحه ظاهر جدید را می‌سازد.
func renderV2(c *gin.Context, ui uiConfig, settings handler.DisplaySettings, reserves []handler.ReserveModel, specialities []string, clinicName, imageURL string) {
	reserves, _ = handler.ArrangeColumns(reserves, settings)
	if settings.HideFinishedReserves {
		reserves = filterFinishedReserves(reserves)
	}
	data, err := json.Marshal(settings)
	if err != nil {
		log.Printf("تبدیل تنظیمات ناموفق بود: %v", err)
	}
	seconds := settings.RotateSeconds
	if seconds == 0 {
		seconds = defaultSlideSeconds
	}
	slices.SortFunc(specialities, strings.Compare)

	now := ptime.Now()
	today := now.Format("yyyy/MM/dd")
	page := ui2.PageData{
		ClinicName:   clinicName,
		Today:        now.Weekday().String() + " " + ui2.Digits(today),
		Slides:       ui2.BuildSlides(reserves, settings, today, now.Format("HH:mm")),
		Settings:     settings,
		SettingsJSON: string(data),
		Seconds:      seconds,
		Specialities: specialities,
		ImageURL:     imageURL,
		IsAdmin:      isAdminIP(c.ClientIP()),
		ClientIP:     c.ClientIP(),
	}
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Header("Cache-Control", "no-store")
	if err := ui2.Page(page).Render(c.Request.Context(), c.Writer); err != nil {
		log.Printf("ساخت صفحه ناموفق بود: %v", err)
	}
}
