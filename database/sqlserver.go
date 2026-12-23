// اتصال به SQL Server مرکز با اطلاعات خوانده‌شده از cms.cfg؛ نام دیتابیس دوره از cmsdoreh می‌آید.
package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"reservetimeWeek/internal/cfgdll"

	_ "github.com/denisenkom/go-mssqldb"
)

const (
	periodCatalog     = "cmsdoreh"
	defaultSQLPort    = 1433
	connectTimeoutSec = 8
)

// ErrUnavailable یعنی سرور SQL یا دیتابیس دوره در دسترس نیست. متن خطا رمز و رشته اتصال ندارد.
var ErrUnavailable = errors.New("پایگاه داده در دسترس نیست")

// ConnURL رشته اتصال sqlserver:// را با url.URL می‌سازد تا رمز درست encode شود.
// withPort فقط وقتی معنا دارد که نام نمونه (instance) هم باشد؛ بدون نمونه همیشه پورت گذاشته می‌شود.
// خروجی محرمانه است و نباید لاگ شود.
func ConnURL(db cfgdll.Database, databaseName string, withPort bool) string {
	port := db.Port
	if port <= 0 {
		port = defaultSQLPort
	}
	host := strings.TrimSpace(db.Host)
	u := &url.URL{
		Scheme: "sqlserver",
		User:   url.UserPassword(db.Username, db.Password.Reveal()),
	}
	instance := strings.TrimSpace(db.InstanceName)
	if instance != "" {
		u.Path = "/" + instance
		if withPort {
			u.Host = net.JoinHostPort(host, strconv.Itoa(port))
		} else {
			u.Host = hostForURL(host)
		}
	} else {
		u.Host = net.JoinHostPort(host, strconv.Itoa(port))
	}
	q := url.Values{}
	q.Set("database", databaseName)
	q.Set("encrypt", "disable")
	q.Set("connection timeout", strconv.Itoa(connectTimeoutSec))
	u.RawQuery = q.Encode()
	return u.String()
}

// hostForURL میزبان را برای بخش Host در URL آماده می‌کند؛ IPv6 باید داخل کروشه باشد.
func hostForURL(host string) string {
	if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		return "[" + host + "]"
	}
	return host
}

// Open به دیتابیس نام‌برده وصل می‌شود و با Ping صحت اتصال را بررسی می‌کند.
// اگر InstanceName باشد اول بدون پورت تلاش می‌کند و در صورت شکست با پورت؛ وگرنه فقط با پورت.
func Open(ctx context.Context, info cfgdll.Database, databaseName string) (*sql.DB, error) {
	if strings.TrimSpace(info.Host) == "" || strings.TrimSpace(databaseName) == "" {
		return nil, ErrUnavailable
	}
	instance := strings.TrimSpace(info.InstanceName)
	if instance != "" {
		db, err := openAndPing(ctx, ConnURL(info, databaseName, false))
		if err == nil {
			return db, nil
		}
		db, err = openAndPing(ctx, ConnURL(info, databaseName, true))
		if err != nil {
			return nil, ErrUnavailable
		}
		return db, nil
	}
	db, err := openAndPing(ctx, ConnURL(info, databaseName, true))
	if err != nil {
		return nil, ErrUnavailable
	}
	return db, nil
}

// openAndPing درایور را باز می‌کند و تا برقرار شدن اتصال یا اتمام مهلت صبر می‌کند.
// خطای درایور دور ریخته می‌شود چون ممکن است رشته اتصال را در خود داشته باشد.
func openAndPing(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("sqlserver", dsn)
	if err != nil {
		return nil, ErrUnavailable
	}
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(4)
	pingCtx, cancel := context.WithTimeout(ctx, time.Duration(connectTimeoutSec)*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, ErrUnavailable
	}
	return db, nil
}

// LastPeriod نام دیتابیس دوره فعال را از cmsdoreh می‌خواند (dactive=1)، نه از cms.cfg.
func LastPeriod(ctx context.Context, info cfgdll.Database) (string, error) {
	db, err := Open(ctx, info, periodCatalog)
	if err != nil {
		return "", err
	}
	defer db.Close()

	queryCtx, cancel := context.WithTimeout(ctx, time.Duration(connectTimeoutSec)*time.Second)
	defer cancel()

	var name string
	err = db.QueryRowContext(queryCtx, "select ddoreh from cmsdoreh where dactive = 1").Scan(&name)
	if err != nil {
		return "", fmt.Errorf("خواندن دوره فعال ناموفق بود")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("نام دیتابیس دوره فعال خالی است")
	}
	return name, nil
}

// ConnectPeriod دوره فعال را می‌خواند و به همان دیتابیس وصل می‌شود.
// خروجی: اتصال، نام دیتابیس دوره، خطا. در خطا اتصال برنمی‌گردد.
func ConnectPeriod(ctx context.Context, info cfgdll.Database) (*sql.DB, string, error) {
	period, err := LastPeriod(ctx, info)
	if err != nil {
		return nil, "", err
	}
	db, err := Open(ctx, info, period)
	if err != nil {
		return nil, "", err
	}
	return db, period, nil
}
