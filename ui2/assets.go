package ui2

import (
	"embed"
	"io/fs"
)

// فونت وزیرمتن (مجوز OFL در assets/OFL.txt) و فایل‌های ظاهر داخل exe قرار می‌گیرند.
//
//go:embed assets
var files embed.FS

// Assets فایل‌های استاتیک نسخه ۲.
func Assets() fs.FS {
	sub, err := fs.Sub(files, "assets")
	if err != nil {
		panic(err)
	}
	return sub
}
