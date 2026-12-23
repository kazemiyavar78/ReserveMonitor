// ذخیره تنظیمات نمایش هر IP در SQLite کنار برنامه.
package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sync"

	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
)

const (
	settingsDBName = "settings.db"
	// legacySettingsName فایل JSON نسخه‌های قبل است که یک بار وارد می‌شود.
	legacySettingsName = "display_settings.json"
)

var (
	storeMu  sync.Mutex
	storeDir = "cache"
	store    *sql.DB
)

// SetCacheDir پوشه پایگاه تنظیمات را مشخص می‌کند تا کنار فایل اجرایی باشد، نه cwd.
func SetCacheDir(cacheDir string) {
	storeMu.Lock()
	defer storeMu.Unlock()
	if store != nil {
		_ = store.Close()
		store = nil
	}
	storeDir = cacheDir
}

// openStore پایگاه را در اولین استفاده باز می‌کند (فرایند خواندن DLL هرگز آن را باز نمی‌کند).
func openStore() (*sql.DB, error) {
	storeMu.Lock()
	defer storeMu.Unlock()
	if store != nil {
		return store, nil
	}
	if err := os.MkdirAll(storeDir, 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite3", filepath.Join(storeDir, settingsDBName))
	if err != nil {
		return nil, err
	}
	// یک اتصال تا نوشتن‌های هم‌زمان پشت سر هم انجام شوند.
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS display_settings (
		ip   TEXT PRIMARY KEY,
		data TEXT NOT NULL
	)`)
	if err == nil {
		err = importLegacy(db, filepath.Join(storeDir, legacySettingsName))
	}
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	store = db
	return store, nil
}

// importLegacy تنظیمات فایل JSON قدیمی را فقط وقتی جدول خالی است وارد می‌کند.
func importLegacy(db *sql.DB, path string) error {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM display_settings").Scan(&count); err != nil || count > 0 {
		return err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var old map[string]DisplaySettings
	if err := json.Unmarshal(bytesTrimUTF8BOM(data), &old); err != nil {
		log.Printf("فایل تنظیمات قدیمی خراب است و وارد نشد: %v", err)
		return nil
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for ip, s := range old {
		normalizeDisplaySettings(&s)
		if err := upsert(tx, ip, s); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// bytesTrimUTF8BOM علامت BOM ابتدای فایل را حذف می‌کند.
func bytesTrimUTF8BOM(data []byte) []byte {
	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		return data[3:]
	}
	return data
}

type execer interface {
	Exec(query string, args ...any) (sql.Result, error)
}

func upsert(db execer, ip string, s DisplaySettings) error {
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	_, err = db.Exec(`INSERT INTO display_settings (ip, data) VALUES (?, ?)
		ON CONFLICT(ip) DO UPDATE SET data = excluded.data`, ip, string(data))
	return err
}

func decodeSettings(data string) (DisplaySettings, error) {
	var s DisplaySettings
	if err := json.Unmarshal([]byte(data), &s); err != nil {
		return s, err
	}
	normalizeDisplaySettings(&s)
	return s, nil
}

// GetDisplaySettingsForIP تنظیمات ذخیره‌شده ip را برمی‌گرداند؛ اگر نبود یا خوانده نشد، پیش‌فرض.
func GetDisplaySettingsForIP(ip string) DisplaySettings {
	db, err := openStore()
	if err != nil {
		log.Printf("باز کردن تنظیمات ناموفق بود: %v", err)
		return DefaultDisplaySettings()
	}
	var data string
	err = db.QueryRow("SELECT data FROM display_settings WHERE ip = ?", ip).Scan(&data)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			log.Printf("خواندن تنظیمات ناموفق بود: %v", err)
		}
		return DefaultDisplaySettings()
	}
	s, err := decodeSettings(data)
	if err != nil {
		log.Printf("تنظیمات %s خراب است: %v", ip, err)
		return DefaultDisplaySettings()
	}
	return s
}

// GetIPSettings همه تنظیمات ذخیره‌شده را برمی‌گرداند.
func GetIPSettings() map[string]DisplaySettings {
	all := map[string]DisplaySettings{}
	db, err := openStore()
	if err != nil {
		log.Printf("باز کردن تنظیمات ناموفق بود: %v", err)
		return all
	}
	rows, err := db.Query("SELECT ip, data FROM display_settings")
	if err != nil {
		log.Printf("خواندن تنظیمات ناموفق بود: %v", err)
		return all
	}
	defer rows.Close()
	for rows.Next() {
		var ip, data string
		if err := rows.Scan(&ip, &data); err != nil {
			log.Printf("خواندن تنظیمات ناموفق بود: %v", err)
			continue
		}
		if s, err := decodeSettings(data); err == nil {
			all[ip] = s
		}
	}
	if err := rows.Err(); err != nil {
		log.Printf("خواندن تنظیمات کامل نشد: %v", err)
	}
	return all
}

// SaveDisplaySettingsForIP تنظیمات را اعتبارسنجی و برای ip ذخیره می‌کند.
func SaveDisplaySettingsForIP(ip string, s DisplaySettings) (DisplaySettings, error) {
	normalizeDisplaySettings(&s)
	db, err := openStore()
	if err != nil {
		return s, err
	}
	return s, upsert(db, ip, s)
}
