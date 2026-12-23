package cfgdll

import "golang.org/x/text/encoding/charmap"

// decodeCP1256 خروجی DLL را به UTF-8 برمی‌گرداند. این کار باید پیش از خواندن JSON باشد،
// وگرنه نویسه‌های فارسی خراب می‌شوند.
func decodeCP1256(raw []byte) (string, error) {
	out, err := charmap.Windows1256.NewDecoder().Bytes(raw)
	if err != nil {
		return "", ErrInvalidConfig
	}
	return string(out), nil
}
