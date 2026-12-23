// Package cfgdll اطلاعات مرکز را از gohttp.dll و cms.cfg همان مرکز می‌گیرد.
// منبع DLL: https://github.com/kazemiyavar78/makerequest
//
// رمز CFG داخل DLL است و عامل آن را نمی‌بیند: عامل از DLL می‌خواهد cms.cfg را باز کند
// (LoadCmsConfig) و متن تنظیمات را با GetResponseBody می‌گیرد.
//
// دلیل اجرای جدا: DLL خودش با Go ساخته شده و runtime جدا دارد. چنین DLL ای را نمی‌شود
// با اطمینان از حافظه بیرون کرد و خطای آن می‌تواند کل فرایند را ببندد. پس هر خواندن در یک
// فرایند فرزند کوتاه‌عمر از همین برنامه انجام می‌شود. فقط فیلدهای لازم از فرزند بیرون می‌آیند.
//
// خروجی کامل DLL رمز SQL و کلید پیامک دارد و هرگز نباید لاگ یا به ستاد ارسال شود.
package cfgdll

import "context"

// Loader اطلاعات مرکز را می‌دهد تا بقیه عامل به DLL و فرایند فرزند وابسته نباشد.
type Loader interface {
	// Load از پوشه برنامه CMS می‌خواند و به فایل‌های اصلی دست نمی‌زند.
	Load(ctx context.Context, cmsDir string) (CenterInfo, error)
}
