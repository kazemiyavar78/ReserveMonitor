// برنامه fakedll یک DLL آزمایشی با همان سه تابع gohttp.dll است.
// مخزن makerequest خصوصی است و CI این مخزن به آن دسترسی ندارد؛ این DLL همان شرایط را می‌سازد:
// Go 1.20، ۳۲ بیتی، c-shared، خروجی CP1256. رمزگشایی ندارد و فایل ورودی از قبل CP1256 است.
package main

/*
#include <stdlib.h>
*/
import "C"

import (
	"os"
	"sync"
	"unsafe"
)

var (
	mu   sync.Mutex
	last string
)

// LoadCmsConfig فایل را می‌خواند و مثل DLL اصلی، ۱ یا ۰ برمی‌گرداند.
//
//export LoadCmsConfig
func LoadCmsConfig(path *C.char) C.int {
	mu.Lock()
	defer mu.Unlock()
	raw, err := os.ReadFile(C.GoString(path))
	if err != nil || len(raw) == 0 || raw[0] != '{' {
		// «خطا» با کدگذاری CP1256 است.
		last = "\xce\xd8\xc7"
		return 0
	}
	last = string(raw)
	return 1
}

// GetResponseBody آخرین پاسخ را می‌دهد.
//
//export GetResponseBody
func GetResponseBody() *C.char {
	mu.Lock()
	defer mu.Unlock()
	return C.CString(last)
}

// FreeResponse حافظه پاسخ را آزاد می‌کند.
//
//export FreeResponse
func FreeResponse(p *C.char) { C.free(unsafe.Pointer(p)) }

func main() {}
