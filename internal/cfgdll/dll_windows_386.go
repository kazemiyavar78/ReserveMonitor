package cfgdll

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"
)

// maxBody سقف متن تنظیمات است تا پاسخ خراب DLL باعث خواندن بی‌پایان حافظه نشود.
const maxBody = 4 << 20

// callDLL تنظیمات را از DLL می‌گیرد و بایت‌های CP1256 را برمی‌گرداند.
// DLL آخرین پاسخ را در یک متغیر سراسری نگه می‌دارد، پس فراخوانی‌ها پشت سر هم‌اند.
// DLL از حافظه بیرون نمی‌رود، چون runtime زبان Go این را پشتیبانی نمی‌کند؛ بستن فرایند فرزند کافی است.
func callDLL(dllPath, cfgPath string) ([]byte, error) {
	dll, err := syscall.LoadDLL(dllPath)
	if err != nil {
		return nil, fmt.Errorf("بار کردن gohttp.dll ناموفق بود: %w", err)
	}
	load, err := dll.FindProc("LoadCmsConfig")
	if err != nil {
		return nil, errors.New("این gohttp.dll تابع LoadCmsConfig ندارد؛ نسخه تازه DLL لازم است")
	}
	body, err := dll.FindProc("GetResponseBody")
	if err != nil {
		return nil, errors.New("این gohttp.dll تابع GetResponseBody ندارد")
	}
	free, err := dll.FindProc("FreeResponse")
	if err != nil {
		return nil, errors.New("این gohttp.dll تابع FreeResponse ندارد")
	}

	// DLL مسیر را مستقیم به Go می‌دهد، پس UTF-8 لازم است نه CP1256.
	path, err := syscall.BytePtrFromString(cfgPath)
	if err != nil {
		return nil, errors.New("مسیر cms.cfg نامعتبر است")
	}
	ok, _, _ := load.Call(uintptr(unsafe.Pointer(path)))
	ptr, _, _ := body.Call()
	if ptr == 0 {
		return nil, errors.New("DLL پاسخی برنگرداند")
	}
	raw, err := copyCString(ptr)
	_, _, _ = free.Call(ptr)
	if err != nil {
		return nil, err
	}
	if int32(ok) != 1 {
		// در حالت خطا متن پاسخ پیام فارسی DLL است، نه تنظیمات.
		msg, decodeErr := decodeCP1256(raw)
		if decodeErr != nil {
			msg = "دلیل نامشخص"
		}
		return nil, fmt.Errorf("DLL نتوانست cms.cfg را باز کند: %s", persianLetters(msg))
	}
	return raw, nil
}

// copyCString رشته C را پیش از آزاد شدن حافظه آن در DLL کپی می‌کند.
func copyCString(ptr uintptr) ([]byte, error) {
	// حافظه مال DLL است و GC این فرایند آن را جابه‌جا نمی‌کند؛ این شکل تبدیل فقط هشدار vet را رفع می‌کند.
	base := *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	for n := 0; n < maxBody; n++ {
		if *(*byte)(unsafe.Add(base, n)) == 0 {
			return append([]byte(nil), unsafe.Slice((*byte)(base), n)...), nil
		}
	}
	return nil, errors.New("پاسخ DLL بیش از اندازه بزرگ است")
}
