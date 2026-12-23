//go:build !(windows && 386)

package cfgdll

import "errors"

// callDLL در ساخت غیر ۳۲ بیتی ویندوز خطای روشن می‌دهد، چون gohttp.dll سی‌ودو بیتی است.
func callDLL(_, _ string) ([]byte, error) {
	return nil, errors.New("این برنامه باید برای ویندوز ۳۲ بیتی (windows/386) ساخته شود")
}
