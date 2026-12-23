package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

// تصویر برنامه (مثلاً خروجی اکسل) برای همه مانیتورهای مرکز مشترک است.
const (
	scheduleImageName = "schedule_image"
	maxImageBytes     = 8 << 20
)

// isAdminIP سیستم‌های مجاز برای تغییرات سراسری را مشخص می‌کند.
func isAdminIP(ip string) bool {
	return ip == "::1" || ip == "127.0.0.1" || ip == "192.168.5.5"
}

// scheduleImageURL آدرس تصویر را با نسخه برمی‌گرداند؛ اگر تصویری نباشد خالی است.
func scheduleImageURL(cacheDir string) string {
	info, err := os.Stat(filepath.Join(cacheDir, scheduleImageName))
	if err != nil {
		return ""
	}
	return fmt.Sprintf("/schedule-image?v=%d", info.ModTime().UnixNano())
}

// saveScheduleImage فقط PNG و JPEG را می‌پذیرد و فایل قبلی را یک‌جا جایگزین می‌کند.
func saveScheduleImage(cacheDir string, data []byte) error {
	if _, format, err := image.DecodeConfig(bytes.NewReader(data)); err != nil || (format != "png" && format != "jpeg") {
		return errors.New("فقط تصویر PNG یا JPG قابل قبول است")
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(cacheDir, scheduleImageName)
	if err := os.WriteFile(path+".tmp", data, 0o644); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

func registerScheduleImage(r *gin.Engine, cacheDir string) {
	// سرآیند اختصاصی جلوی ارسال فرم از سایت دیگر در مرورگر مدیر را می‌گیرد.
	adminOnly := func(c *gin.Context) {
		if !isAdminIP(c.ClientIP()) || c.GetHeader("X-Requested-With") == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		}
	}

	r.GET("/schedule-image", func(c *gin.Context) {
		data, err := os.ReadFile(filepath.Join(cacheDir, scheduleImageName))
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		c.Data(http.StatusOK, http.DetectContentType(data), data)
	})

	r.POST("/api/schedule-image", adminOnly, func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxImageBytes+1<<16)
		file, _, err := c.Request.FormFile("image")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "تصویر دریافت نشد یا بزرگ‌تر از ۸ مگابایت است"})
			return
		}
		defer file.Close()
		data, err := io.ReadAll(io.LimitReader(file, maxImageBytes+1))
		if err != nil || len(data) > maxImageBytes {
			c.JSON(http.StatusBadRequest, gin.H{"error": "تصویر بزرگ‌تر از ۸ مگابایت است"})
			return
		}
		if err := saveScheduleImage(cacheDir, data); err != nil {
			log.Printf("ذخیره تصویر برنامه ناموفق بود: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "فقط تصویر PNG یا JPG قابل قبول است"})
			return
		}
		c.Status(http.StatusNoContent)
	})

	r.DELETE("/api/schedule-image", adminOnly, func(c *gin.Context) {
		err := os.Remove(filepath.Join(cacheDir, scheduleImageName))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			log.Printf("حذف تصویر برنامه ناموفق بود: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "حذف تصویر انجام نشد"})
			return
		}
		c.Status(http.StatusNoContent)
	})
}
