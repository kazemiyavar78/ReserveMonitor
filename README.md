# ReserveMonitor

برنامه وب «برنامه هفتگی حضور پزشکان». تنظیمات مرکز از `gohttp.dll` و `cms.cfg` خوانده می‌شود، نه از ثابت‌های داخل کد.

## پیش‌نیاز

- Go 1.21 یا جدیدتر
- ساخت نهایی باید **ویندوز ۳۲ بیتی** باشد، چون `gohttp.dll` سی‌ودو بیتی است
- کنار برنامه (یا در پوشه `-cms-dir`) این دو فایل لازم است:
  - `gohttp.dll`
  - `cms.cfg`

## ساخت

```bat
build.bat
```

معادل دستی:

```bat
set GOOS=windows
set GOARCH=386
set CGO_ENABLED=0
go build -trimpath -o ReserveMonitor.exe .
```

خروجی `ReserveMonitor.exe` است. `CGO_ENABLED=0` کافی است چون خود برنامه DLL را با syscall بار می‌کند.

## اجرا

فایل اجرایی را در پوشه‌ای بگذارید که `static` و در صورت نیاز `cache` هم آنجا باشد. مسیر این دو پوشه نسبت به محل exe است، نه پوشه جاری خط فرمان.

```bat
ReserveMonitor.exe
```

اگر `cms.cfg` و `gohttp.dll` جای دیگری هستند:

```bat
ReserveMonitor.exe -cms-dir D:\cms_client
```

پیش‌فرض `-cms-dir` همان پوشه exe است.

سپس در مرورگر: http://localhost:90

اگر DLL یا SQL Server در دسترس نباشد برنامه بسته نمی‌شود؛ صفحه پیام فارسی نشان می‌دهد و هر چند ثانیه دوباره تلاش می‌کند. نام دیتابیس دوره از `cmsdoreh` (ردیف `dactive=1`) خوانده می‌شود و هر چند دقیقه تازه می‌شود تا تعویض دوره بدون ری‌استارت اعمال شود.

رمز SQL و رشته اتصال در لاگ نوشته نمی‌شوند.

## توسعه قالب‌ها

پس از تغییر فایل‌های `.templ`:

```bash
templ generate
```

## ساختار

- `main.go` — نقطه ورود، خواندن تنظیمات مرکز، سرور
- `internal/cfgdll` — خواندن `cms.cfg` از طریق `gohttp.dll` در فرایند فرزند
- `database/` — اتصال SQL Server و نام دیتابیس دوره
- `components/` — قالب‌های templ
- `static/` — فایل‌های CSS/JS
- `cache/settings.db` — تنظیمات نمایش هر IP (SQLite). اگر `display_settings.json` قدیمی آنجا باشد، یک بار وارد می‌شود. هر مانیتور می‌تواند ستون‌ها را بر اساس «تخصص» یا «بخش» نشان دهد (از پنل تنظیمات).
